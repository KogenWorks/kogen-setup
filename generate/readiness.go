package generate

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/KogenAI/kogen-loop/sys"
)

type runReady struct{ url, body, address string }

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

func runUntilReady(s *sys.Session, command, cwd string, ready *runReady) error {
	conn, err := (&net.Dialer{}).DialContext(s.Context(), "tcp", ready.address)
	if err == nil {
		conn.Close()
		return fmt.Errorf("address %s already accepts connections", ready.address)
	}
	if err := s.Err(); err != nil {
		return err
	}
	s.Progress(command)
	ctx, cancel := context.WithCancel(s.Context())
	child := s.StartCaptured(ctx, command, cwd)
	defer func() { child.Stop(cancel); result, _, _ := child.Snapshot(); fmt.Fprint(s.Stderr, result.Output) }()
	client := &http.Client{Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	answered := make(chan struct{})
	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		for {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, ready.url, nil)
			if err == nil {
				response, err := client.Do(req)
				if err == nil {
					var body []byte
					var readErr error
					if response.StatusCode == http.StatusOK {
						body, readErr = io.ReadAll(io.LimitReader(response.Body, int64(len(ready.body))+1))
					}
					response.Body.Close()
					if readErr == nil && response.StatusCode == http.StatusOK && string(body) == ready.body {
						close(answered)
						return
					}
				}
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
	return fmt.Errorf("%s exited before readiness", command)
}
