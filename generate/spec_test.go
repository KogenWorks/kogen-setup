package generate

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestSpecGeneratedForSupportedStacks(t *testing.T) {
	cases := []struct {
		name         string
		stack        string
		app          string
		named        bool
		setupCmd     string
		wantTestPath string
		wantCheckCmd string
		wantTestPart string
	}{
		{
			name:         "elixir html",
			stack:        "elixir-phoenix-liveview",
			app:          "my_app",
			named:        true,
			setupCmd:     "mkdir -p {{app}}/lib/{{app}}_web/controllers && printf 'defmodule MyApp.MixProject do\\nend\\n' > {{app}}/mix.exs && touch {{app}}/lib/{{app}}_web/controllers/page_controller.ex",
			wantTestPath: "spec/app_spec_test.exs",
			wantCheckCmd: "mix test spec/app_spec_test.exs",
			wantTestPart: "defmodule MyAppWeb.AppSpecTest do",
		},
		{
			name:         "elixir api",
			stack:        "elixir-phoenix-liveview",
			app:          "my_api",
			named:        true,
			setupCmd:     "mkdir -p {{app}}/lib/{{app}}_web/controllers && printf 'defmodule MyApi.MixProject do\\nend\\n' > {{app}}/mix.exs && touch {{app}}/lib/{{app}}_web/controllers/error_json.ex",
			wantTestPath: "spec/app_spec_test.exs",
			wantCheckCmd: "mix test spec/app_spec_test.exs",
			wantTestPart: "MyApiWeb.ErrorJSON.render",
		},
		{
			name:         "elixir mix",
			stack:        "elixir-phoenix-liveview",
			app:          "my_lib",
			named:        true,
			setupCmd:     "mkdir -p {{app}}/lib && printf 'defmodule MyLib.MixProject do\\nend\\n' > {{app}}/mix.exs && touch {{app}}/lib/{{app}}.ex",
			wantTestPath: "spec/app_spec_test.exs",
			wantCheckCmd: "mix test spec/app_spec_test.exs",
			wantTestPart: "assert MyLib.hello() == :world",
		},
		{
			name:         "go service",
			stack:        "go-service",
			app:          "demo_svc",
			named:        false,
			setupCmd:     "mkdir -p {{app}}",
			wantTestPath: "spec/spec_test.go",
			wantCheckCmd: "go test -count=1 -tags spec ./spec",
			wantTestPart: "TestRootRespondsOK",
		},
		{
			name:         "go cli",
			stack:        "go-cli",
			app:          "demo_cli",
			named:        true,
			setupCmd:     "mkdir -p {{app}}",
			wantTestPath: "spec/spec_test.go",
			wantCheckCmd: "go test -count=1 -tags spec ./spec",
			wantTestPart: "TestCLIRuns",
		},
		{
			name:         "rust cli",
			stack:        "rust-cli",
			app:          "demo_rs",
			named:        false,
			setupCmd:     "mkdir -p {{app}}",
			wantTestPath: "tests/spec.rs",
			wantCheckCmd: "cargo test --test spec",
			wantTestPart: `CARGO_BIN_EXE_demo_rs`,
		},
		{
			name:         "rust service",
			stack:        "rust-service",
			app:          "demo-svc",
			named:        true,
			setupCmd:     "mkdir -p {{app}}",
			wantTestPath: "tests/spec.rs",
			wantCheckCmd: "cargo test --test spec",
			wantTestPart: `CARGO_BIN_EXE_demo-svc`,
		},
		{
			name:         "python fastapi",
			stack:        "python-fastapi",
			app:          "demo_api",
			named:        false,
			setupCmd:     "mkdir -p {{app}}",
			wantTestPath: "spec/test_spec.py",
			wantCheckCmd: "uv run --locked python -m unittest spec/test_spec.py",
			wantTestPart: "TestClient(app)",
		},
		{
			name:         "python django",
			stack:        "python-django",
			app:          "demo_web",
			named:        false,
			setupCmd:     "mkdir -p {{app}}",
			wantTestPath: "spec/test_spec.py",
			wantCheckCmd: "uv run --locked python -m unittest spec/test_spec.py",
			wantTestPart: "from config.wsgi import application",
		},
		{
			name:         "python scripts workers",
			stack:        "python-scripts-workers",
			app:          "demo_worker",
			named:        false,
			setupCmd:     "mkdir -p {{app}}",
			wantTestPath: "spec/test_spec.py",
			wantCheckCmd: "uv run --locked python -m unittest spec/test_spec.py",
			wantTestPart: "pyproject.toml",
		},
		{
			name:         "vite react",
			stack:        "typescript-react-vite-browser",
			app:          "demo_ui",
			named:        false,
			setupCmd:     "mkdir -p {{app}}",
			wantTestPath: "spec/app.spec.test.mjs",
			wantCheckCmd: "node --test spec/app.spec.test.mjs",
			wantTestPart: `id="root"`,
		},
		{
			name:         "next node",
			stack:        "typescript-next-node",
			app:          "demo_next",
			named:        true,
			setupCmd:     "mkdir -p {{app}}",
			wantTestPath: "spec/app.spec.test.mjs",
			wantCheckCmd: "node --test spec/app.spec.test.mjs",
			wantTestPart: "To get started",
		},
		{
			name:         "astro content",
			stack:        "astro-content",
			app:          "demo_site",
			named:        false,
			setupCmd:     "mkdir -p {{app}}",
			wantTestPath: "spec/app.spec.test.mjs",
			wantCheckCmd: "node --test spec/app.spec.test.mjs",
			wantTestPart: "astro",
		},
		{
			name:         "expo react native",
			stack:        "expo-react-native",
			app:          "demo_mobile",
			named:        false,
			setupCmd:     "mkdir -p {{app}}",
			wantTestPath: "spec/app.spec.test.mjs",
			wantCheckCmd: "node --test spec/app.spec.test.mjs",
			wantTestPart: "expo', 'config', '--json'",
		},
		{
			name:         "swift ios",
			stack:        "swift-swiftui-ios",
			app:          "supercoding.org",
			named:        false,
			setupCmd:     "mkdir -p {{app}}",
			wantTestPath: "",
			wantCheckCmd: "xcodebuild test -project SupercodingOrg.xcodeproj -scheme SupercodingOrg",
			wantTestPart: "",
		},
		{
			name:         "kotlin android",
			stack:        "kotlin-compose-android",
			app:          "demo_android",
			named:        false,
			setupCmd:     "mkdir -p {{app}} && printf '#!/bin/sh\\nexit 0\\n' > {{app}}/gradlew && chmod +x {{app}}/gradlew",
			wantTestPath: "",
			wantCheckCmd: "./gradlew testDebugUnitTest --console=plain",
			wantTestPart: "",
		},
		{
			name:         "laravel livewire",
			stack:        "laravel-livewire-postgresql",
			app:          "demo_php",
			named:        false,
			setupCmd:     "mkdir -p {{app}}",
			wantTestPath: "",
			wantCheckCmd: "php artisan test",
			wantTestPart: "",
		},
		{
			name:         "rails hotwire",
			stack:        "rails-hotwire-postgresql",
			app:          "demo_rails",
			named:        false,
			setupCmd:     "mkdir -p {{app}}/bin && printf '#!/bin/sh\\nexit 0\\n' > {{app}}/bin/rails && chmod +x {{app}}/bin/rails",
			wantTestPath: "test/integration/spec_test.rb",
			wantCheckCmd: "bin/rails test test/integration/spec_test.rb",
			wantTestPart: "GET /up returns success",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := fixture(t)
			addStubSpecTools(t, s)
			var commands any
			if tc.named {
				commands = map[string]string{
					"create": tc.setupCmd,
					"build":  "true",
					"test":   "true",
					"run":    "true",
				}
			} else {
				commands = []string{tc.setupCmd, "cd {{app}}", "true"}
			}
			prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
				json.NewEncoder(w).Encode(map[string]any{"starting_points": []any{map[string]any{"commands": commands}}})
			})
			exit, appDir, err := Generate(s, tc.stack, tc.app, "target", prefix)
			if exit != 0 || err != nil {
				t.Fatalf("Generate: got exit=%d err=%v; want 0 nil", exit, err)
			}
			readmeBytes, err := os.ReadFile(filepath.Join(appDir, "spec", "README.md"))
			if err != nil {
				t.Fatalf("spec/README.md missing: %v", err)
			}
			readme := string(readmeBytes)
			for _, part := range []string{"Gherkin", "sh spec/check.sh", "Quint", "replace them on the first real change"} {
				if !strings.Contains(readme, part) {
					t.Errorf("spec/README.md missing %q: %s", part, readme)
				}
			}
			featureBytes, err := os.ReadFile(filepath.Join(appDir, "spec", "app.feature"))
			if err != nil {
				t.Fatalf("spec/app.feature missing: %v", err)
			}
			feature := string(featureBytes)
			if !strings.Contains(feature, "Feature:") || !strings.Contains(feature, "  Scenario:") {
				t.Errorf("spec/app.feature invalid: %s", feature)
			}
			checkPath := filepath.Join(appDir, "spec", "check.sh")
			info, err := os.Stat(checkPath)
			if err != nil || info.Mode()&0o111 == 0 {
				t.Fatalf("spec/check.sh: info=%v err=%v; want executable file", info, err)
			}
			checkBytes, err := os.ReadFile(checkPath)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(checkBytes), tc.wantCheckCmd) {
				t.Errorf("spec/check.sh got %q; want %q", string(checkBytes), tc.wantCheckCmd)
			}
			if strings.Contains(string(checkBytes), "{{") {
				t.Errorf("spec/check.sh has unsubstituted placeholder: %s", checkBytes)
			}
			if tc.wantTestPath != "" {
				testBytes, err := os.ReadFile(filepath.Join(appDir, filepath.FromSlash(tc.wantTestPath)))
				if err != nil {
					t.Fatalf("%s missing: %v", tc.wantTestPath, err)
				}
				if !strings.Contains(string(testBytes), tc.wantTestPart) {
					t.Errorf("%s got %q; want %q", tc.wantTestPath, string(testBytes), tc.wantTestPart)
				}
				if strings.Contains(string(testBytes), "{{") {
					t.Errorf("%s has unsubstituted placeholder: %s", tc.wantTestPath, testBytes)
				}
			}
			if _, err := os.Stat(filepath.Join(appDir, ".gitignore")); err != nil {
				t.Errorf(".gitignore missing: %v", err)
			}
			commitCount, err := exec.Command("git", "-C", appDir, "rev-list", "--count", "HEAD").CombinedOutput()
			if err != nil || strings.TrimSpace(string(commitCount)) != "1" {
				t.Errorf("git commit count: got %q (%v); want 1", string(commitCount), err)
			}
			err = filepath.WalkDir(filepath.Join(appDir, "spec"), func(p string, d os.DirEntry, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if filepath.Ext(p) == ".qnt" {
					t.Errorf("unexpected Quint file in skeleton: %s", p)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSpecOmittedForUnsupportedStacks(t *testing.T) {
	for _, stack := range []string{
		"demo",
		"custom-stack",
	} {
		t.Run(stack, func(t *testing.T) {
			s, _ := fixture(t)
			prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
				json.NewEncoder(w).Encode(map[string]any{"starting_points": []any{map[string]any{
					"commands": []string{"mkdir -p {{app}}", "cd {{app}}", "true"},
				}}})
			})
			exit, appDir, err := Generate(s, stack, "probe", "target", prefix)
			if exit != 0 || err != nil {
				t.Fatalf("Generate: got exit=%d err=%v; want 0 nil", exit, err)
			}
			if _, err := os.Stat(filepath.Join(appDir, "spec")); !os.IsNotExist(err) {
				t.Fatalf("spec directory exists for unsupported stack %s: err=%v", stack, err)
			}
		})
	}
}

func TestPhoenixUnnamedCommitsSpec(t *testing.T) {
	s, log := fixture(t)
	exit, appDir, err := Generate(s, "elixir-phoenix-liveview", "my_app", "target", phoenixMenu(t))
	if exit != 0 || err != nil {
		t.Fatalf("Generate: got exit=%d err=%v; want 0 nil", exit, err)
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	assertCheckTrace(t, data, "archive.install hex phx_new --force\nphx.new my_app --database postgres --install\nphx.gen.auth Accounts User users\nanswer=y\ndeps.get\n", false)
	cmd := exec.Command("git", "ls-tree", "--name-only", "-r", "HEAD")
	cmd.Dir = appDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git ls-tree: %s %v", out, err)
	}
	files := string(out)
	for _, want := range []string{"spec/README.md\n", "spec/app.feature\n", "spec/app_spec_test.exs\n", "spec/check.sh\n"} {
		if !strings.Contains(files, want) {
			t.Errorf("initial commit files %q missing %q", files, want)
		}
	}
	testData, err := os.ReadFile(filepath.Join(appDir, "spec", "app_spec_test.exs"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"defmodule MyAppWeb.AppSpecTest do", "html_response(conn, 200)"} {
		if !strings.Contains(string(testData), want) {
			t.Errorf("spec/app_spec_test.exs = %q; want %q", string(testData), want)
		}
	}
}

func runSpecCheck(t *testing.T, dir string, timeout time.Duration) (string, error, bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "spec/check.sh")
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	return string(out), err, ctx.Err() == context.DeadlineExceeded
}

func generateWithDir(t *testing.T, stack, app string) string {
	t.Helper()
	s, _ := fixture(t)
	addStubSpecTools(t, s)
	prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"starting_points": []any{map[string]any{
			"commands": []string{"mkdir -p {{app}}", "cd {{app}}", "true"},
		}}})
	})
	exit, appDir, err := Generate(s, stack, app, "target", prefix)
	if exit != 0 || err != nil {
		t.Fatalf("Generate %s: exit=%d err=%v", stack, exit, err)
	}
	return appDir
}

func TestGoCLISpecRejectsStderrOnly(t *testing.T) {
	appDir := generateWithDir(t, "go-cli", "demo_cli")
	if err := os.WriteFile(filepath.Join(appDir, "go.mod"), []byte("module example.com/demo_cli\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "main.go"), []byte("package main\nimport \"os\"\nfunc main() { os.Stderr.WriteString(\"usage\\n\") }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err, _ := runSpecCheck(t, appDir, 20*time.Second); err == nil {
		t.Fatalf("go-cli spec check passed with stderr-only output:\n%s", out)
	}
	if err := os.WriteFile(filepath.Join(appDir, "main.go"), []byte("package main\nimport \"os\"\nfunc main() { os.Stdout.WriteString(\"usage\\n\") }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err, _ := runSpecCheck(t, appDir, 20*time.Second); err != nil {
		t.Fatalf("go-cli spec check failed with stdout output: %v\n%s", err, out)
	}
}

func TestGoServiceSpecRejectsOccupiedPort(t *testing.T) {
	appDir := generateWithDir(t, "go-service", "demo_svc")
	if err := os.WriteFile(filepath.Join(appDir, "go.mod"), []byte("module example.com/demo_svc\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "main.go"), []byte("package main\nimport \"os\"\nfunc main() { os.Exit(1) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	checkPath := filepath.Join(appDir, "spec", "spec_test.go")
	check, err := os.ReadFile(checkPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(check), "127.0.0.1:8080") {
		t.Fatalf("go-service spec test does not name the starter address:\n%s", check)
	}
	if err := os.WriteFile(checkPath, []byte(strings.ReplaceAll(string(check), "127.0.0.1:8080", addr)), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})}
	go srv.Serve(ln)
	t.Cleanup(func() { _ = srv.Close() })
	out, runErr, _ := runSpecCheck(t, appDir, 20*time.Second)
	if runErr == nil {
		t.Fatalf("go-service spec check passed against bystander:\n%s", out)
	}
	if !strings.Contains(out, addr+" already listening") {
		t.Fatalf("go-service spec failure did not report occupied port:\n%s", out)
	}
	_ = srv.Close()
	goodMain := "package main\nimport (\"log\"; \"net/http\")\nfunc main() {\n\thttp.HandleFunc(\"/\", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(\"ok\")) })\n\tlog.Fatal(http.ListenAndServe(\"" + addr + "\", nil))\n}\n"
	if err := os.WriteFile(filepath.Join(appDir, "main.go"), []byte(goodMain), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err, _ := runSpecCheck(t, appDir, 20*time.Second); err != nil {
		t.Fatalf("go-service spec check failed on starter handler: %v\n%s", err, out)
	}
	badMain := strings.ReplaceAll(goodMain, "\"ok\"", "\"nope\"")
	if err := os.WriteFile(filepath.Join(appDir, "main.go"), []byte(badMain), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err, _ := runSpecCheck(t, appDir, 20*time.Second); err == nil {
		t.Fatalf("go-service spec check passed on wrong body:\n%s", out)
	}
}

func TestAstroSpecChecksBodyOnly(t *testing.T) {
	appDir := generateWithDir(t, "astro-content", "demo_site")
	binDir := filepath.Join(appDir, "node_modules", ".bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	astroBin := filepath.Join(binDir, "astro")
	writeFakeAstro := func(html string, requireNoTelemetry bool) {
		var checkTelemetry string
		if requireNoTelemetry {
			checkTelemetry = "if [ \"$ASTRO_TELEMETRY_DISABLED\" != \"1\" ]; then exit 2; fi\n"
		}
		script := "#!/bin/sh\nset -eu\n" + checkTelemetry + "out=\nwhile [ $# -gt 0 ]; do\n  if [ \"$1\" = \"--outDir\" ]; then out=\"$2\"; shift 2; else shift; fi\ndone\ncase \"$out\" in */.astro/spec-*) ;; *) exit 3 ;; esac\nmkdir -p \"$out\"\ncat >\"$out/index.html\" <<'EOF'\n" + html + "\nEOF\n"
		if err := os.WriteFile(astroBin, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeFakeAstro("<!DOCTYPE html><html><head><title>Astro Basics</title></head><body><p>Empty</p></body></html>", false)
	if out, err, _ := runSpecCheck(t, appDir, 15*time.Second); err == nil {
		t.Fatalf("astro spec check passed with Astro only in head:\n%s", out)
	}
	writeFakeAstro("<!DOCTYPE html><html><head><title>Home</title></head><body><h1>Astro</h1></body></html>", true)
	if out, err, _ := runSpecCheck(t, appDir, 15*time.Second); err != nil {
		t.Fatalf("astro spec check failed with Astro in body and telemetry disabled: %v\n%s", err, out)
	}
}

func TestNextSpecHandlesEarlyExitWithoutHanging(t *testing.T) {
	appDir := generateWithDir(t, "typescript-next-node", "demo_next")
	binDir := filepath.Join(appDir, "node_modules", ".bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	nextBin := filepath.Join(binDir, "next")
	script := "#!/bin/sh\nif [ \"$1\" = \"build\" ]; then exit 0; fi\nexit 1\n"
	if err := os.WriteFile(nextBin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err, timedOut := runSpecCheck(t, appDir, 5*time.Second)
	if timedOut {
		t.Fatalf("next spec check hung on early server exit:\n%s", out)
	}
	if err == nil {
		t.Fatalf("next spec check passed when server exited 1:\n%s", out)
	}
}

func TestNextSpecRunsOfflineWithMockedFontsAndNoTelemetry(t *testing.T) {
	appDir := generateWithDir(t, "typescript-next-node", "demo_next")
	binDir := filepath.Join(appDir, "node_modules", ".bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	nextBin := filepath.Join(binDir, "next")
	script := `#!/usr/bin/env node
const http = require("node:http");
const cmd = process.argv[2];
if (process.env.NEXT_TELEMETRY_DISABLED !== "1") process.exit(2);
if (cmd === "build") {
  const mockPath = process.env.NEXT_FONT_GOOGLE_MOCKED_RESPONSES;
  if (!mockPath) process.exit(3);
  const mocks = require(mockPath);
  const urls = [
    "https://fonts.googleapis.com/css2?family=Geist:wght@100..900&display=swap",
    "https://fonts.googleapis.com/css2?family=Geist+Mono:wght@100..900&display=swap",
  ];
  for (const u of urls) {
    if (typeof mocks[u] !== "string" || mocks[u].length === 0) process.exit(4);
  }
  process.exit(0);
}
if (cmd === "start") {
  const port = Number(process.argv[process.argv.indexOf("-p") + 1]);
  const srv = http.createServer((_, res) => {
    res.writeHead(200, { "content-type": "text/html" });
    res.end("<html><body><h1>To get started</h1></body></html>");
  });
  srv.listen(port, "127.0.0.1");
  process.on("SIGTERM", () => srv.close(() => process.exit(0)));
}
`
	if err := os.WriteFile(nextBin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err, timedOut := runSpecCheck(t, appDir, 10*time.Second); timedOut || err != nil {
		t.Fatalf("next spec check failed (timedOut=%v err=%v):\n%s", timedOut, err, out)
	}
}

func TestSpecCheckAllowsReplacedFeatureFile(t *testing.T) {
	appDir := generateWithDir(t, "astro-content", "demo_site")
	binDir := filepath.Join(appDir, "node_modules", ".bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	astroBin := filepath.Join(binDir, "astro")
	script := "#!/bin/sh\nset -eu\nout=\nwhile [ $# -gt 0 ]; do\n  if [ \"$1\" = \"--outDir\" ]; then out=\"$2\"; shift 2; else shift; fi\ndone\nmkdir -p \"$out\"\nprintf '<html><body>Astro</body></html>' >\"$out/index.html\"\n"
	if err := os.WriteFile(astroBin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(appDir, "spec", "app.feature")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "spec", "orders.feature"), []byte("Feature: Orders\n    Scenario: Creates an order\n      Then it succeeds\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err, _ := runSpecCheck(t, appDir, 15*time.Second); err != nil {
		t.Fatalf("spec/check.sh rejected replaced feature file: %v\n%s", err, out)
	}
	if err := os.Remove(filepath.Join(appDir, "spec", "orders.feature")); err != nil {
		t.Fatal(err)
	}
	if out, err, _ := runSpecCheck(t, appDir, 15*time.Second); err == nil {
		t.Fatalf("spec/check.sh passed with no feature files:\n%s", out)
	}
}
