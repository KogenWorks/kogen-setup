package generate

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunReadyValidation(t *testing.T) {
	for _, tc := range []struct {
		name, declaration string
		valid             bool
	}{
		{"ipv4", `{"url":"http://127.0.0.1:1/","body":"ok"}`, true},
		{"fragment", `{"url":"http://127.0.0.1:80/#section","body":"ok"}`, true},
		{"ipv6", `{"url":"http://[::1]:65535/","body":""}`, true},
		{"no port", `{"url":"http://127.0.0.1/","body":"ok"}`, false},
		{"zero port", `{"url":"http://127.0.0.1:0/","body":"ok"}`, false},
		{"large port", `{"url":"http://127.0.0.1:65536/","body":"ok"}`, false},
		{"name", `{"url":"http://localhost:80/","body":"ok"}`, false},
		{"remote", `{"url":"http://192.0.2.1:80/","body":"ok"}`, false},
		{"https", `{"url":"https://127.0.0.1:80/","body":"ok"}`, false},
		{"missing body", `{"url":"http://127.0.0.1:80/"}`, false},
		{"null body", `{"url":"http://127.0.0.1:80/","body":null}`, false},
		{"nonobject", `null`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := parseRunReady(json.RawMessage(tc.declaration))
			if (err == nil) != tc.valid {
				t.Errorf("got error %v, want valid %v", err, tc.valid)
			}
		})
	}
}

func TestGenerateRunReadyDeclarations(t *testing.T) {
	for _, form := range []struct {
		name     string
		commands any
	}{
		{"named", map[string]string{"create": "mkdir {{app}}", "build": "echo build > order", "test": "echo test >> order", "run": "echo run >> order"}},
		{"four-string", []string{"mkdir {{app}}", "echo build > {{app}}/order", "echo test >> {{app}}/order", "echo run >> {{app}}/order"}},
	} {
		for _, tc := range []struct {
			name, declaration, wantError string
		}{
			{"null", `null`, ""},
			{"omitted", "", ""},
			{"string", `"ready"`, "invalid run_ready"},
			{"number", `5`, "invalid run_ready"},
			{"object", `{}`, "invalid run_ready"},
			{"remote", `{"url":"http://192.0.2.1:80/","body":"ok"}`, "invalid run_ready url"},
		} {
			t.Run(form.name+"/"+tc.name, func(t *testing.T) {
				s, _ := fixture(t)
				point := map[string]any{"commands": form.commands}
				if tc.declaration != "" {
					point["run_ready"] = json.RawMessage(tc.declaration)
				}
				prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
					json.NewEncoder(w).Encode(map[string]any{"starting_points": []any{point}})
				})
				exit, path, err := Generate(s, "demo", "app", "target", prefix)
				target := filepath.Join(s.Cwd, "target")
				if tc.wantError != "" {
					if exit != 1 || path != "" || err == nil || err.Error() != tc.wantError {
						t.Fatalf("got %d %q %v, want exit 1, empty path and %q", exit, path, err, tc.wantError)
					}
					if _, err := os.Stat(target); !os.IsNotExist(err) {
						t.Fatalf("got target stat %v, want absent", err)
					}
					return
				}
				root := filepath.Join(target, "app")
				if exit != 0 || path != root || err != nil {
					t.Fatalf("got %d %q %v, want exit 0, path %q and nil error", exit, path, err, root)
				}
				data, err := os.ReadFile(filepath.Join(root, "order"))
				if err != nil || string(data) != "build\ntest\nrun\n" {
					t.Fatalf("got order %q %v, want build, test, run", data, err)
				}
			})
		}
	}
}

func TestReadinessRetriesIncompleteWrongResponses(t *testing.T) {
	for _, tc := range []struct{ name, mode, body string }{
		{"non-200", "status", "ok"},
		{"extra body", "extra", "ok"},
		{"empty body", "empty", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			address := listener.Addr().String()
			listener.Close()
			s, _ := fixture(t)
			s.Env = append(s.Env, "READY_HELPER="+tc.mode, "READY_ADDRESS="+address)
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			command := "'" + strings.ReplaceAll(exe, "'", "'\\''") + "' -test.run=^TestReadinessServerHelper$"
			ready := &runReady{url: "http://" + address + "/", address: address, body: tc.body}
			if err := runUntilReady(s, command, s.Cwd, ready); err != nil {
				t.Fatalf("readiness: %v", err)
			}
		})
	}
}

func TestReadinessServerHelper(t *testing.T) {
	mode := os.Getenv("READY_HELPER")
	if mode == "" {
		return
	}
	listener, err := net.Listen("tcp", os.Getenv("READY_ADDRESS"))
	if err != nil {
		os.Exit(2)
	}
	time.AfterFunc(2*time.Second, func() { os.Exit(0) })
	var requests atomic.Int32
	http.Serve(listener, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if mode != "empty" && requests.Add(1) == 1 {
			if mode == "status" {
				w.WriteHeader(http.StatusServiceUnavailable)
			} else {
				fmt.Fprint(w, "wrong")
			}
			w.(http.Flusher).Flush()
			<-r.Context().Done()
			return
		}
		if mode != "empty" {
			fmt.Fprint(w, "ok")
		}
	}))
	os.Exit(0)
}

func TestPhoenixIgnoresRunReady(t *testing.T) {
	s, _ := fixture(t)
	prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"starting_points": []any{map[string]any{
			"commands":  []string{"mix archive.install hex phx_new --force", "mix phx.new {{app}} --database postgres --install", "cd {{app}}", "yes y | mix phx.gen.auth Accounts User users", "mix deps.get"},
			"run_ready": nil,
		}}})
	})
	exit, path, err := Generate(s, "elixir-phoenix-liveview", "app", "target", prefix)
	if exit != 0 || path != filepath.Join(s.Cwd, "target", "app") || err != nil {
		t.Fatalf("Phoenix generation: %d %q %v", exit, path, err)
	}
}
