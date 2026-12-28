package generate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/KogenAI/kogen-loop/sys"
)

type runReady struct {
	url     string
	body    string
	address string
	anyBody bool
	builtin bool
}

func parseRunReady(raw json.RawMessage) (*runReady, error) {
	var object map[string]json.RawMessage
	var u, body string
	if json.Unmarshal(raw, &object) != nil || object == nil || object["url"] == nil || object["body"] == nil || string(object["url"]) == "null" || string(object["body"]) == "null" || json.Unmarshal(object["url"], &u) != nil || json.Unmarshal(object["body"], &body) != nil {
		return nil, fmt.Errorf("invalid run_ready")
	}
	parsed, err := url.Parse(u)
	if err != nil || parsed.Scheme != "http" || parsed.User != nil || parsed.Opaque != "" {
		return nil, fmt.Errorf("invalid run_ready url")
	}
	ip := net.ParseIP(parsed.Hostname())
	port, err := strconv.Atoi(parsed.Port())
	if ip == nil || !ip.IsLoopback() || err != nil || port < 1 || port > 65535 {
		return nil, fmt.Errorf("invalid run_ready url")
	}
	return &runReady{url: u, body: body, address: parsed.Host}, nil
}

func defaultRunReady(stack, command string) *runReady {
	switch stack {
	case "astro-content":
		if strings.Contains(command, "npm run dev") || strings.Contains(command, "astro dev") {
			return &runReady{url: "http://127.0.0.1:4321/", address: "127.0.0.1:4321", anyBody: true, builtin: true}
		}
	case "typescript-next-node":
		if strings.Contains(command, "npm run dev") || strings.Contains(command, "next dev") {
			return &runReady{url: "http://127.0.0.1:3000/", address: "127.0.0.1:3000", anyBody: true, builtin: true}
		}
	case "rails-hotwire-postgresql":
		if strings.Contains(command, "rails server") || strings.Contains(command, "rails s") {
			return &runReady{url: "http://127.0.0.1:3000/up", address: "127.0.0.1:3000", anyBody: true, builtin: true}
		}
	case "laravel-livewire-postgresql":
		if strings.Contains(command, "composer run dev") || strings.Contains(command, "artisan serve") {
			return &runReady{url: "http://127.0.0.1:8000/", address: "127.0.0.1:8000", anyBody: true, builtin: true}
		}
	case "expo-react-native":
		if strings.Contains(command, "expo start") {
			return &runReady{url: "http://127.0.0.1:8081/status", address: "127.0.0.1:8081", anyBody: true, builtin: true}
		}
	case "go-service":
		if strings.Contains(command, "go run .") {
			return &runReady{url: "http://127.0.0.1:8080/", address: "127.0.0.1:8080", body: "ok", builtin: true}
		}
	case "python-fastapi":
		if strings.Contains(command, "fastapi dev") {
			return &runReady{url: "http://127.0.0.1:8000/", address: "127.0.0.1:8000", anyBody: true, builtin: true}
		}
	}
	return nil
}

type procID struct {
	pid   int
	start string
}

type procRow struct {
	procID
	ppid int
	pgid int
}

var listProcesses = func() ([]procRow, bool) {
	out, err := exec.Command("ps", "-A", "-o", "pid=,ppid=,pgid=,lstart=").Output()
	if err != nil {
		return nil, false
	}
	var rows []procRow
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 4 {
			continue
		}
		pid, err1 := strconv.Atoi(f[0])
		ppid, err2 := strconv.Atoi(f[1])
		pgid, err3 := strconv.Atoi(f[2])
		if err1 != nil || err2 != nil || err3 != nil {
			continue
		}
		rows = append(rows, procRow{
			procID: procID{pid: pid, start: strings.Join(f[3:], " ")},
			ppid:   ppid,
			pgid:   pgid,
		})
	}
	return rows, true
}

type descendantTracker struct {
	mu        sync.Mutex
	root      int
	rootStart string
	seen      map[procID]bool
	order     []procID
	stopCh    chan struct{}
	doneCh    chan struct{}
	once      sync.Once
}

func startDescendantTracker(findRoot func() int) *descendantTracker {
	t := &descendantTracker{
		seen:   map[procID]bool{},
		stopCh: make(chan struct{}),
		doneCh: make(chan struct{}),
	}
	go func() {
		defer close(t.doneCh)
		for {
			t.mu.Lock()
			haveRoot := t.root > 0
			t.mu.Unlock()
			if !haveRoot {
				if pgid := findRoot(); pgid > 0 {
					t.mu.Lock()
					t.root = pgid
					t.mu.Unlock()
					haveRoot = true
				}
			}
			wait := 10 * time.Millisecond
			if haveRoot {
				t.refresh()
				wait = 50 * time.Millisecond
			}
			timer := time.NewTimer(wait)
			select {
			case <-t.stopCh:
				timer.Stop()
				return
			case <-timer.C:
			}
		}
	}()
	return t
}

func (t *descendantTracker) refresh() {
	t.mu.Lock()
	root := t.root
	t.mu.Unlock()
	if root <= 0 {
		return
	}
	rows, ok := listProcesses()
	if !ok {
		return
	}
	children := map[int][]procRow{}
	byGroup := map[int][]procRow{}
	var rootRow *procRow
	for i, r := range rows {
		children[r.ppid] = append(children[r.ppid], r)
		byGroup[r.pgid] = append(byGroup[r.pgid], r)
		if r.pid == root {
			rootRow = &rows[i]
		}
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if rootRow != nil {
		if t.rootStart == "" {
			t.rootStart = rootRow.start
		} else if t.rootStart != rootRow.start {
			return
		}
	}
	visited := map[int]bool{}
	queue := []int{}
	add := func(r procRow) {
		if visited[r.pid] || r.pid == os.Getpid() {
			return
		}
		visited[r.pid] = true
		if !t.seen[r.procID] {
			t.seen[r.procID] = true
			t.order = append(t.order, r.procID)
		}
		queue = append(queue, r.pid)
	}
	if rootRow != nil {
		visited[root] = true
		queue = append(queue, root)
	}
	for _, r := range byGroup[root] {
		add(r)
	}
	for _, id := range t.order {
		if !visited[id.pid] {
			visited[id.pid] = true
			queue = append(queue, id.pid)
		}
	}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, c := range children[p] {
			add(c)
		}
		for _, g := range byGroup[p] {
			add(g)
		}
	}
}

func procRunning(id procID, rows []procRow) bool {
	for _, r := range rows {
		if r.procID != id {
			continue
		}
		if err := syscall.Kill(id.pid, 0); err != nil && err != syscall.EPERM {
			return false
		}
		out, _ := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(id.pid)).Output()
		stat := strings.TrimSpace(string(out))
		return stat == "" || !strings.HasPrefix(stat, "Z")
	}
	return false
}

func (t *descendantTracker) stopAndReap(findRoot func() int) error {
	t.mu.Lock()
	haveRoot := t.root > 0
	t.mu.Unlock()
	if !haveRoot {
		if pgid := findRoot(); pgid > 0 {
			t.mu.Lock()
			t.root = pgid
			t.mu.Unlock()
		}
	}
	t.refresh()
	t.once.Do(func() {
		close(t.stopCh)
		<-t.doneCh
	})
	t.refresh()
	t.mu.Lock()
	list := append([]procID(nil), t.order...)
	t.mu.Unlock()
	if len(list) == 0 {
		return nil
	}
	selfPID := os.Getpid()
	selfPGID := syscall.Getpgrp()
	signalList := func(sig syscall.Signal, rows []procRow) bool {
		anyAlive := false
		for _, id := range list {
			if id.pid == selfPID || !procRunning(id, rows) {
				continue
			}
			anyAlive = true
			for _, r := range rows {
				if r.procID == id && r.pgid == id.pid && r.pgid != selfPGID {
					_ = syscall.Kill(-id.pid, sig)
					break
				}
			}
			_ = syscall.Kill(id.pid, sig)
		}
		return anyAlive
	}
	rows, ok := listProcesses()
	if !ok {
		return errors.New("cannot list processes to stop those the command started")
	}
	if !signalList(syscall.SIGTERM, rows) {
		return nil
	}
	termDeadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(termDeadline) {
		time.Sleep(25 * time.Millisecond)
		t.refresh()
		t.mu.Lock()
		list = append([]procID(nil), t.order...)
		t.mu.Unlock()
		rows, ok = listProcesses()
		if !ok {
			return errors.New("cannot list processes to stop those the command started")
		}
		alive := false
		for _, id := range list {
			if procRunning(id, rows) {
				alive = true
				break
			}
		}
		if !alive {
			return nil
		}
	}
	t.refresh()
	t.mu.Lock()
	list = append([]procID(nil), t.order...)
	t.mu.Unlock()
	rows, ok = listProcesses()
	if !ok {
		return errors.New("cannot list processes to stop those the command started")
	}
	if !signalList(syscall.SIGKILL, rows) {
		return nil
	}
	killDeadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(killDeadline) {
		time.Sleep(25 * time.Millisecond)
		rows, ok = listProcesses()
		if !ok {
			return errors.New("cannot list processes to stop those the command started")
		}
		alive := false
		for _, id := range list {
			if procRunning(id, rows) {
				alive = true
				break
			}
		}
		if !alive {
			return nil
		}
	}
	return errors.New("processes started by the command survived SIGKILL")
}

func probeReadyURL(ctx context.Context, client *http.Client, targetURL string, ready *runReady) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return false
	}
	response, err := client.Do(req)
	if err != nil {
		return false
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return false
	}
	if ready.anyBody {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
		return true
	}
	body, readErr := io.ReadAll(io.LimitReader(response.Body, int64(len(ready.body))+1))
	return readErr == nil && string(body) == ready.body
}

func runUntilReady(s *sys.Session, command, cwd string, ready *runReady) (err error) {
	conn, err := (&net.Dialer{}).DialContext(s.Context(), "tcp", ready.address)
	if err == nil {
		conn.Close()
		return fmt.Errorf("address %s already accepts connections", ready.address)
	}
	if err := s.Err(); err != nil {
		return err
	}
	s.Progress(command)
	beforeGroups := s.Groups()
	findRoot := func() int {
		for _, g := range s.Groups() {
			if !slices.Contains(beforeGroups, g) {
				return g
			}
		}
		return 0
	}
	ctx, cancel := context.WithCancel(s.Context())
	child := s.StartCaptured(ctx, command, cwd)
	tracker := startDescendantTracker(findRoot)
	defer func() {
		tracker.refresh()
		child.Stop(cancel)
		if reapErr := tracker.stopAndReap(findRoot); err == nil {
			err = reapErr
		}
		result, _, _ := child.Snapshot()
		fmt.Fprint(s.Stderr, result.Output)
	}()
	client := &http.Client{Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	answered := make(chan struct{})
	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		for {
			if probeReadyURL(ctx, client, ready.url, ready) {
				close(answered)
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	select {
	case <-answered:
		if err := s.Err(); err != nil {
			return err
		}
		if _, done, _ := child.Snapshot(); !done {
			return nil
		}
	case <-child.Done():
	case <-s.Context().Done():
		if err := s.Err(); err != nil {
			return err
		}
		return s.Context().Err()
	}
	result, _, err := child.Snapshot()
	if err != nil {
		return fmt.Errorf("%s: %w", command, err)
	}
	if result.Status != 0 {
		return fmt.Errorf("%s exited %d", command, result.Status)
	}
	if ready.builtin {
		return nil
	}
	return fmt.Errorf("%s exited before readiness", command)
}
