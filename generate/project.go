package generate

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/KogenAI/kogen-coordinator/git"
)

var (
	elixirOTPRe   = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	cargoPkgRe    = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)
	pythonPkgRe   = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
	swiftIdentRe  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)
	expoSlugRe    = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	cargoTomlName = regexp.MustCompile(`(?m)^name\s*=\s*"([^"]+)"`)
)

func goModuleName(app string) string {
	lower := strings.ToLower(app)
	if strings.Contains(lower, ".") {
		return strings.ReplaceAll(lower, "_", "-")
	}
	return lower
}

func cargoPackageName(app string) string {
	if cargoPkgRe.MatchString(app) {
		return app
	}
	mapped := strings.ReplaceAll(app, ".", "-")
	if len(mapped) == 0 || !((mapped[0] >= 'A' && mapped[0] <= 'Z') || (mapped[0] >= 'a' && mapped[0] <= 'z')) {
		mapped = "app-" + mapped
	}
	return mapped
}

func elixirAppName(app string) string {
	if elixirOTPRe.MatchString(app) {
		return app
	}
	var b strings.Builder
	prevUnderscore := false
	for _, r := range strings.ToLower(app) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevUnderscore = false
		} else if !prevUnderscore && b.Len() > 0 {
			b.WriteByte('_')
			prevUnderscore = true
		}
	}
	out := strings.Trim(b.String(), "_")
	if out == "" || out[0] < 'a' || out[0] > 'z' {
		out = "app_" + out
	}
	return out
}

func npmPackageName(app string) string {
	return strings.ToLower(app)
}

func expoSlug(app string) string {
	if expoSlugRe.MatchString(app) {
		return app
	}
	return strings.ReplaceAll(app, ".", "-")
}

func pythonPackageName(app string) string {
	if pythonPkgRe.MatchString(app) {
		return app
	}
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(app) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" || out[0] < 'a' || out[0] > 'z' {
		out = "app-" + out
	}
	return out
}

func swiftIdentifier(app string) string {
	if swiftIdentRe.MatchString(app) {
		return app
	}
	var b strings.Builder
	upper := true
	for _, r := range app {
		if r == '.' || r == '-' || r == '_' {
			upper = true
			continue
		}
		if upper {
			b.WriteRune(unicode.ToUpper(r))
			upper = false
		} else {
			b.WriteRune(r)
		}
	}
	out := b.String()
	if out == "" || !((out[0] >= 'A' && out[0] <= 'Z') || (out[0] >= 'a' && out[0] <= 'z')) {
		out = "App" + out
	}
	return out
}

func swiftBundleSegment(app string) string {
	return strings.ReplaceAll(strings.ToLower(app), "_", "-")
}

func stackTargetName(stack, app string) string {
	if stack == "swift-swiftui-ios" {
		return swiftIdentifier(app)
	}
	return app
}

func cargoPackageFromRoot(app, root string) string {
	if data, err := os.ReadFile(filepath.Join(root, "Cargo.toml")); err == nil {
		if m := cargoTomlName.FindSubmatch(data); len(m) == 2 && len(m[1]) > 0 {
			return string(m[1])
		}
	}
	return cargoPackageName(app)
}

func prepareStackCommand(stack, app, command string) string {
	switch stack {
	case "go-service", "go-cli":
		mod := goModuleName(app)
		command = strings.ReplaceAll(command, "go mod init example.com/project", "go mod init "+mod)
		command = strings.ReplaceAll(command, "go mod init {{app}}", "go mod init "+mod)
	case "rust-cli", "rust-service":
		if pkg := cargoPackageName(app); pkg != app && !strings.Contains(command, "--name") {
			command = strings.ReplaceAll(command, "cargo new {{app}}", "cargo new {{app}} --name "+pkg)
		}
	case "elixir-phoenix-liveview":
		if otp := elixirAppName(app); otp != app && !strings.Contains(command, "--app") {
			command = strings.ReplaceAll(command, "mix phx.new {{app}}", "mix phx.new {{app}} --app "+otp)
			command = strings.ReplaceAll(command, "mix new {{app}}", "mix new {{app}} --app "+otp)
		}
	case "rails-hotwire-postgresql":
		if name := elixirAppName(app); name != app && !strings.Contains(command, "--name") {
			command = strings.ReplaceAll(command, "rails new {{app}}", "rails new {{app}} --name="+name)
		}
	case "python-django":
		if pkg := pythonPackageName(app); pkg != app && !strings.Contains(command, "--name") {
			command = strings.ReplaceAll(command, "uv init --no-package {{app}}", "uv init --no-package --name "+pkg+" {{app}}")
		}
	case "python-scripts-workers":
		if pkg := pythonPackageName(app); pkg != app {
			if !strings.Contains(command, "--name") {
				command = strings.ReplaceAll(command, "uv init --app --package {{app}}", "uv init --app --package --name "+pkg+" {{app}}")
			}
			command = strings.ReplaceAll(command, "uv run --locked {{app}}", "uv run --locked "+pkg)
			command = strings.ReplaceAll(command, "uv run {{app}}", "uv run "+pkg)
		}
	case "kotlin-compose-android":
		if name := swiftIdentifier(app); name != app {
			command = strings.ReplaceAll(command, `--name="{{app}}"`, `--name="`+name+`"`)
		}
	case "swift-swiftui-ios":
		if id := swiftIdentifier(app); id != app {
			command = strings.ReplaceAll(command, "com.example.{{app}}", "com.example."+swiftBundleSegment(app))
			for _, pair := range [][2]string{
				{"name: {{app}}", "name: " + id},
				{"  {{app}}:", "  " + id + ":"},
				{"  {{app}}Tests:", "  " + id + "Tests:"},
				{"target: {{app}}", "target: " + id},
				{"{{app}}: all", id + ": all"},
				{"{{app}}Tests: [test]", id + "Tests: [test]"},
				{"[{{app}}Tests]", "[" + id + "Tests]"},
				{"struct {{app}}App", "struct " + id + "App"},
				{"Sources/{{app}}App.swift", "Sources/" + id + "App.swift"},
				{"Tests/{{app}}Tests.swift", "Tests/" + id + "Tests.swift"},
				{"{{app}}.xcodeproj", id + ".xcodeproj"},
				{"-scheme {{app}}", "-scheme " + id},
				{"/{{app}}.app", "/" + id + ".app"},
			} {
				command = strings.ReplaceAll(command, pair[0], pair[1])
			}
			return strings.ReplaceAll(command, "{{app}}", app)
		}
	}
	return strings.ReplaceAll(command, "{{app}}", app)
}

func goServiceRefactoredMain() string {
	return "package main\n\nimport (\n\t\"log\"\n\t\"net/http\"\n)\n\nfunc newHandler() http.Handler {\n\tmux := http.NewServeMux()\n\tmux.HandleFunc(\"/\", func(w http.ResponseWriter, r *http.Request) {\n\t\tw.Write([]byte(\"ok\"))\n\t})\n\treturn mux\n}\n\nfunc main() {\n\tlog.Fatal(http.ListenAndServe(\"127.0.0.1:8080\", newHandler()))\n}\n"
}

func goServiceStarterTest() string {
	return "package main\n\nimport (\n\t\"net/http\"\n\t\"net/http/httptest\"\n\t\"testing\"\n)\n\nfunc TestRootHandler(t *testing.T) {\n\treq := httptest.NewRequest(http.MethodGet, \"/\", nil)\n\trec := httptest.NewRecorder()\n\tnewHandler().ServeHTTP(rec, req)\n\tif rec.Code != http.StatusOK || rec.Body.String() != \"ok\" {\n\t\tt.Fatalf(\"GET /: status=%d body=%q\", rec.Code, rec.Body.String())\n\t}\n}\n"
}

func goBuildStarterTest() string {
	return "package main\n\nimport (\n\t\"os/exec\"\n\t\"path/filepath\"\n\t\"testing\"\n)\n\nfunc TestBuildsCleanly(t *testing.T) {\n\tbin := filepath.Join(t.TempDir(), \"app\")\n\tif out, err := exec.Command(\"go\", \"build\", \"-o\", bin, \".\").CombinedOutput(); err != nil {\n\t\tt.Fatalf(\"go build: %v\\n%s\", err, out)\n\t}\n}\n"
}

func goCLIStarterTest() string {
	return "package main\n\nimport (\n\t\"os/exec\"\n\t\"path/filepath\"\n\t\"strings\"\n\t\"testing\"\n)\n\nfunc TestMainHelp(t *testing.T) {\n\tbin := filepath.Join(t.TempDir(), \"cli\")\n\tif out, err := exec.Command(\"go\", \"build\", \"-o\", bin, \".\").CombinedOutput(); err != nil {\n\t\tt.Fatalf(\"go build: %v\\n%s\", err, out)\n\t}\n\tout, err := exec.Command(bin, \"--help\").Output()\n\tif err != nil || strings.TrimSpace(string(out)) == \"\" {\n\t\tt.Fatalf(\"cli --help: err=%v out=%q\", err, out)\n\t}\n}\n"
}

func hasGoRootTests(root string) bool {
	matches, _ := filepath.Glob(filepath.Join(root, "*_test.go"))
	return len(matches) > 0
}

func fixupGoProject(stack, app, root string) error {
	modPath := filepath.Join(root, "go.mod")
	modBytes, err := os.ReadFile(modPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	targetMod := goModuleName(app)
	modText := string(modBytes)
	if strings.Contains(modText, "module example.com/project\n") || strings.TrimSpace(modText) == "module example.com/project" {
		updated := strings.Replace(modText, "module example.com/project", "module "+targetMod, 1)
		if err := os.WriteFile(modPath, []byte(updated), 0o644); err != nil {
			return err
		}
		if err := filepath.WalkDir(root, func(p string, d os.DirEntry, walkErr error) error {
			if walkErr != nil || d.IsDir() || filepath.Ext(p) != ".go" {
				return walkErr
			}
			raw, readErr := os.ReadFile(p)
			if readErr != nil {
				return readErr
			}
			src := string(raw)
			if strings.Contains(src, `"example.com/project/`) {
				return os.WriteFile(p, []byte(strings.ReplaceAll(src, `"example.com/project/`, `"`+targetMod+`/`)), 0o644)
			}
			return nil
		}); err != nil {
			return err
		}
	}
	mainPath := filepath.Join(root, "main.go")
	mainBytes, err := os.ReadFile(mainPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	mainSrc := string(mainBytes)
	if !strings.Contains(mainSrc, "package main") || hasGoRootTests(root) {
		return nil
	}
	if stack == "go-service" {
		if strings.Contains(mainSrc, `http.HandleFunc("/",`) && strings.Contains(mainSrc, `http.ListenAndServe("127.0.0.1:8080", nil)`) && !strings.Contains(mainSrc, "newHandler") {
			if err := os.WriteFile(mainPath, []byte(goServiceRefactoredMain()), 0o644); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(root, "main_test.go"), []byte(goServiceStarterTest()), 0o644)
		}
		return os.WriteFile(filepath.Join(root, "main_test.go"), []byte(goBuildStarterTest()), 0o644)
	}
	return os.WriteFile(filepath.Join(root, "main_test.go"), []byte(goCLIStarterTest()), 0o644)
}

func fixupPackageJSONName(root, want string) error {
	pkgPath := filepath.Join(root, "package.json")
	raw, err := os.ReadFile(pkgPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("decode generated manifest: %w", err)
	}
	cur, _ := doc["name"].(string)
	if cur == want {
		return nil
	}
	if cur == "" || cur == "project" || strings.EqualFold(cur, want) {
		nameLine := regexp.MustCompile(`"name"\s*:\s*"[^"]*"`)
		if at := nameLine.FindIndex(raw); at != nil {
			quoted, _ := json.Marshal(want)
			updated := slices.Concat(raw[:at[0]], []byte(`"name": `+string(quoted)), raw[at[1]:])
			return os.WriteFile(pkgPath, updated, 0o644)
		}
	}
	return nil
}

func fixupLaravelComposer(root, app string) error {
	p := filepath.Join(root, "composer.json")
	raw, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	text := string(raw)
	if !strings.Contains(text, `"laravel/laravel"`) {
		return nil
	}
	pkg := "app/" + strings.ReplaceAll(strings.ToLower(app), "_", "-")
	updated := strings.Replace(text, `"laravel/laravel"`, `"`+pkg+`"`, 1)
	return os.WriteFile(p, []byte(updated), 0o644)
}

func fixupPyprojectName(root, app string) error {
	p := filepath.Join(root, "pyproject.toml")
	raw, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	text := string(raw)
	pkg := pythonPackageName(app)
	for _, placeholderName := range []string{`name = "project"`, `name = "example"`} {
		if strings.Contains(text, placeholderName) {
			return os.WriteFile(p, []byte(strings.Replace(text, placeholderName, `name = "`+pkg+`"`, 1)), 0o644)
		}
	}
	return nil
}

func fixupExpoAppJSON(root, app string) error {
	p := filepath.Join(root, "app.json")
	raw, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("decode generated manifest: %w", err)
	}
	expoObj, _ := doc["expo"].(map[string]any)
	if expoObj == nil {
		return nil
	}
	cur, _ := expoObj["slug"].(string)
	if cur == "" || expoSlugRe.MatchString(cur) {
		return nil
	}
	slugLine := regexp.MustCompile(`"slug"\s*:\s*"[^"]*"`)
	if slugLine.Match(raw) {
		quoted, _ := json.Marshal(expoSlug(app))
		updated := slugLine.ReplaceAll(raw, []byte(`"slug": `+string(quoted)))
		return os.WriteFile(p, updated, 0o644)
	}
	return nil
}

func iosAppEntrySource(target string) string {
	return fmt.Sprintf(`import Darwin
import Foundation
import SwiftUI

@main
struct %sApp: App {
    private let screen: String

    init() {
        let requested = UserDefaults.standard.string(forKey: "screen")
        switch requested {
        case nil, "", "home":
            screen = "home"
        case let unknown?:
            print("unknown screen: \(unknown)")
            exit(1)
        }
    }

    var body: some Scene {
        WindowGroup {
            switch screen {
            case "home":
                Text("Hello, world!")
            default:
                EmptyView()
            }
        }
    }
}
`, target)
}

func fixupIOSApp(stack, app, root string) error {
	target := stackTargetName(stack, app)
	appPath := filepath.Join(root, "Sources", target+"App.swift")
	if _, err := os.Stat(appPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	return os.WriteFile(appPath, []byte(iosAppEntrySource(target)), 0o644)
}

func fixupGeneratedProject(stack, app, root string) error {
	switch stack {
	case "go-service", "go-cli":
		return fixupGoProject(stack, app, root)
	case "astro-content", "typescript-next-node", "typescript-react-vite-browser":
		return fixupPackageJSONName(root, npmPackageName(app))
	case "expo-react-native":
		if err := fixupPackageJSONName(root, npmPackageName(app)); err != nil {
			return err
		}
		return fixupExpoAppJSON(root, app)
	case "laravel-livewire-postgresql":
		return fixupLaravelComposer(root, app)
	case "python-fastapi", "python-django", "python-scripts-workers":
		return fixupPyprojectName(root, app)
	case "swift-swiftui-ios":
		return fixupIOSApp(stack, app, root)
	}
	return nil
}

func gitignorePatterns(stack, app string) []string {
	switch stack {
	case "go-service", "go-cli":
		modBase := filepath.Base(goModuleName(app))
		lines := []string{"/" + modBase, "/project", "*.exe", "*.test", "*.out", ".DS_Store"}
		if app != modBase {
			lines = append([]string{"/" + app}, lines...)
		}
		return lines
	case "astro-content":
		return []string{"node_modules/", "dist/", ".astro/", ".env", ".DS_Store"}
	case "typescript-next-node":
		return []string{"node_modules/", ".next/", "out/", "build/", "*.tsbuildinfo", ".DS_Store"}
	case "typescript-react-vite-browser":
		return []string{"node_modules/", "dist/", ".DS_Store"}
	case "expo-react-native":
		return []string{"node_modules/", ".expo/", "dist/", ".DS_Store"}
	case "elixir-phoenix-liveview":
		return []string{"/_build/", "/deps/", ".DS_Store"}
	case "rust-cli", "rust-service":
		return []string{"/target", ".DS_Store"}
	case "python-fastapi", "python-django", "python-scripts-workers":
		return []string{".venv/", "__pycache__/", "*.pyc", "dist/", "build/", "*.egg-info/", ".DS_Store"}
	case "rails-hotwire-postgresql":
		return []string{"/log/*", "/tmp/*", "/storage/*", "/node_modules/", ".DS_Store"}
	case "laravel-livewire-postgresql":
		return []string{"/vendor/", "/node_modules/", "/public/build/", ".env", ".DS_Store"}
	case "swift-swiftui-ios":
		return []string{"build/", ".build/", "DerivedData/", "*.xcuserdata/", ".DS_Store"}
	case "kotlin-compose-android":
		return []string{".gradle/", "build/", "app/build/", "local.properties", ".DS_Store"}
	default:
		return []string{".DS_Store"}
	}
}

func ensureGitignore(stack, app, root string) error {
	p := filepath.Join(root, ".gitignore")
	existingBytes, err := os.ReadFile(p)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	existing := string(existingBytes)
	have := map[string]bool{}
	for _, line := range strings.Split(existing, "\n") {
		have[strings.TrimSpace(line)] = true
	}
	var add []string
	for _, pat := range gitignorePatterns(stack, app) {
		if !have[pat] {
			have[pat] = true
			add = append(add, pat)
		}
	}
	if len(add) == 0 && err == nil {
		return nil
	}
	var b strings.Builder
	b.WriteString(existing)
	if len(existing) > 0 && !strings.HasSuffix(existing, "\n") {
		b.WriteByte('\n')
	}
	for _, pat := range add {
		b.WriteString(pat)
		b.WriteByte('\n')
	}
	return os.WriteFile(p, []byte(b.String()), 0o644)
}

func goModBaseName(root string) string {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "module "); ok {
			mod := strings.TrimSpace(rest)
			if mod != "" {
				return filepath.Base(mod)
			}
		}
	}
	return ""
}

func removeIfGoBinary(root, name string) {
	if name == "" {
		return
	}
	p := filepath.Join(root, name)
	st, err := os.Lstat(p)
	if err != nil || !st.Mode().IsRegular() {
		return
	}
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".go", ".mod", ".sum", ".md", ".sh", ".json", ".yaml", ".yml", ".txt", ".toml":
		return
	}
	if st.Mode().Perm()&0o111 != 0 || name == "project" {
		_ = os.Remove(p)
	}
}

func cleanBuildOutputs(stack, app, root string) error {
	var paths []string
	switch stack {
	case "go-service", "go-cli":
		removeIfGoBinary(root, "project")
		removeIfGoBinary(root, app)
		removeIfGoBinary(root, goModuleName(app))
		removeIfGoBinary(root, goModBaseName(root))
	case "astro-content":
		paths = []string{"dist", ".astro"}
	case "typescript-next-node":
		paths = []string{".next", "out", "tsconfig.tsbuildinfo"}
	case "typescript-react-vite-browser":
		paths = []string{"dist"}
	case "expo-react-native":
		paths = []string{"dist", ".expo"}
	case "rust-cli", "rust-service":
		paths = []string{"target"}
	case "python-fastapi", "python-django", "python-scripts-workers":
		paths = []string{"dist", "build", "__pycache__"}
	case "swift-swiftui-ios":
		paths = []string{"build"}
	case "kotlin-compose-android":
		paths = []string{"build", "app/build"}
	case "laravel-livewire-postgresql":
		paths = []string{"public/build"}
	case "rails-hotwire-postgresql":
		paths = []string{"tmp/cache"}
	case "elixir-phoenix-liveview":
		paths = []string{"_build"}
	}
	for _, rel := range paths {
		if err := os.RemoveAll(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			return err
		}
	}
	return nil
}

func runStackChecks(run func(string, string) error, stack, root string, named bool) error {
	if stack == "elixir-phoenix-liveview" && !named {
		return run("make check", root)
	}
	if stack == "go-service" || stack == "go-cli" {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			for _, cmd := range []string{`test -z "$(gofmt -l .)"`, "go vet ./...", "go test ./..."} {
				if err := run(cmd, root); err != nil {
					return err
				}
			}
		}
	}
	if _, err := os.Stat(filepath.Join(root, "spec", "check.sh")); err == nil {
		return run("sh spec/check.sh", root)
	}
	return nil
}

func initGitRepo(run func(string, string) error, stack, root string) error {
	prefix := git.UnsetPrefix()
	if _, err := os.Stat(filepath.Join(root, ".git")); os.IsNotExist(err) {
		if err := run(prefix+"git init", root); err != nil {
			return err
		}
	}
	if err := run(prefix+"git add -A", root); err != nil {
		return err
	}
	label := stack
	if stack == "elixir-phoenix-liveview" {
		label = "Phoenix"
	}
	commitCmd := prefix + "if git rev-parse --verify HEAD >/dev/null 2>&1; then if [ -n \"$(git status --porcelain)\" ]; then git commit --amend --no-edit; fi; else git commit -m " + shellQuote("Initial "+label+" application") + "; fi"
	return run(commitCmd, root)
}
