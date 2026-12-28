package generate

import (
	"embed"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

//go:embed templates/spec
var specTemplates embed.FS

type specLayout struct {
	feature       string
	featureInline string
	testTemplate  string
	testInline    string
	testPath      string
	checkCommand  string
}

func elixirVariant(root string) string {
	if matches, _ := filepath.Glob(filepath.Join(root, "lib", "*_web", "controllers", "page_controller.ex")); len(matches) > 0 {
		return "html"
	}
	if matches, _ := filepath.Glob(filepath.Join(root, "lib", "*_web", "controllers", "error_json.ex")); len(matches) > 0 {
		return "api"
	}
	if matches, _ := filepath.Glob(filepath.Join(root, "lib", "*.ex")); len(matches) > 0 {
		return "mix"
	}
	return "html"
}

func elixirModuleName(app, root string) string {
	if data, err := os.ReadFile(filepath.Join(root, "mix.exs")); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "defmodule ") && strings.Contains(line, ".MixProject") {
				rest := strings.TrimPrefix(line, "defmodule ")
				if mod, _, ok := strings.Cut(rest, ".MixProject"); ok && mod != "" {
					return mod
				}
			}
		}
	}
	var b strings.Builder
	upper := true
	for _, r := range app {
		if r == '_' || r == '-' || r == '.' {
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
	return b.String()
}

const (
	expoSpecFeature    = "Feature: Application configuration\n  Scenario: Expo project manifest and config are valid\n    When the Expo project configuration is verified\n    Then the package manifest and app configuration are valid\n"
	expoSpecTest       = "import assert from 'node:assert/strict';\nimport { execFileSync } from 'node:child_process';\nimport fs from 'node:fs';\nimport test from 'node:test';\n\ntest('Expo project configuration resolves cleanly', () => {\n  const pkg = JSON.parse(fs.readFileSync('package.json', 'utf8'));\n  assert.ok(typeof pkg.name === 'string' && pkg.name.length > 0);\n  const raw = execFileSync('npx', ['--no-install', 'expo', 'config', '--json'], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] });\n  const cfg = JSON.parse(raw);\n  assert.ok(typeof cfg.name === 'string' && cfg.name.length > 0);\n  assert.match(cfg.slug ?? '', /^[A-Za-z0-9_-]+$/);\n});\n"
	iosSpecFeature     = "Feature: Application unit tests\n  Scenario: Starter SwiftUI tests pass\n    When the iOS test suite runs\n    Then all starter tests pass\n"
	androidSpecFeature = "Feature: Application unit tests\n  Scenario: Starter Android unit tests pass\n    When the Gradle debug unit test suite runs\n    Then all starter tests pass\n"
	laravelSpecFeature = "Feature: Application test suite\n  Scenario: Starter Laravel Pest tests pass\n    When the Laravel test suite runs\n    Then all starter tests pass\n"
	railsSpecFeature   = "Feature: Application health endpoint\n  Scenario: Starter Rails health check passes\n    When GET /up is requested\n    Then the response succeeds\n"
	railsSpecTest      = "require \"test_helper\"\n\nclass SpecHealthTest < ActionDispatch::IntegrationTest\n  test \"GET /up returns success\" do\n    get \"/up\"\n    assert_response :success\n  end\nend\n"
)

func specForStack(stack, app, root string) (specLayout, bool) {
	switch stack {
	case "elixir-phoenix-liveview":
		switch elixirVariant(root) {
		case "api":
			return specLayout{
				feature:      "elixir-api.feature",
				testTemplate: "elixir-api.exs",
				testPath:     filepath.Join("spec", "app_spec_test.exs"),
				checkCommand: "mix test spec/app_spec_test.exs",
			}, true
		case "mix":
			return specLayout{
				feature:      "elixir-mix.feature",
				testTemplate: "elixir-mix.exs",
				testPath:     filepath.Join("spec", "app_spec_test.exs"),
				checkCommand: "mix test spec/app_spec_test.exs",
			}, true
		default:
			return specLayout{
				feature:      "elixir-html.feature",
				testTemplate: "elixir-html.exs",
				testPath:     filepath.Join("spec", "app_spec_test.exs"),
				checkCommand: "mix test spec/app_spec_test.exs",
			}, true
		}
	case "go-service":
		return specLayout{
			feature:      "go-service.feature",
			testTemplate: "go-service.go.tmpl",
			testPath:     filepath.Join("spec", "spec_test.go"),
			checkCommand: "go test -count=1 -tags spec ./spec",
		}, true
	case "go-cli":
		return specLayout{
			feature:      "go-cli.feature",
			testTemplate: "go-cli.go.tmpl",
			testPath:     filepath.Join("spec", "spec_test.go"),
			checkCommand: "go test -count=1 -tags spec ./spec",
		}, true
	case "rust-cli", "rust-service":
		return specLayout{
			feature:      "rust.feature",
			testTemplate: "rust.rs",
			testPath:     filepath.Join("tests", "spec.rs"),
			checkCommand: "cargo test --test spec",
		}, true
	case "python-fastapi":
		return specLayout{
			feature:      "python-fastapi.feature",
			testTemplate: "python-fastapi.py",
			testPath:     filepath.Join("spec", "test_spec.py"),
			checkCommand: "uv run --locked python -m unittest spec/test_spec.py",
		}, true
	case "python-django":
		return specLayout{
			feature:      "python-django.feature",
			testTemplate: "python-django.py",
			testPath:     filepath.Join("spec", "test_spec.py"),
			checkCommand: "uv run --locked python -m unittest spec/test_spec.py",
		}, true
	case "python-scripts-workers":
		return specLayout{
			feature:      "python-scripts-workers.feature",
			testTemplate: "python-scripts-workers.py",
			testPath:     filepath.Join("spec", "test_spec.py"),
			checkCommand: "uv run --locked python -m unittest spec/test_spec.py",
		}, true
	case "typescript-react-vite-browser":
		return specLayout{
			feature:      "vite.feature",
			testTemplate: "vite.mjs",
			testPath:     filepath.Join("spec", "app.spec.test.mjs"),
			checkCommand: "node --test spec/app.spec.test.mjs",
		}, true
	case "typescript-next-node":
		return specLayout{
			feature:      "next.feature",
			testTemplate: "next.mjs",
			testPath:     filepath.Join("spec", "app.spec.test.mjs"),
			checkCommand: "node --test spec/app.spec.test.mjs",
		}, true
	case "astro-content":
		return specLayout{
			feature:      "astro.feature",
			testTemplate: "astro.mjs",
			testPath:     filepath.Join("spec", "app.spec.test.mjs"),
			checkCommand: "node --test spec/app.spec.test.mjs",
		}, true
	case "expo-react-native":
		return specLayout{
			featureInline: expoSpecFeature,
			testInline:    expoSpecTest,
			testPath:      filepath.Join("spec", "app.spec.test.mjs"),
			checkCommand:  "node --test spec/app.spec.test.mjs",
		}, true
	case "swift-swiftui-ios":
		target := swiftIdentifier(app)
		return specLayout{
			featureInline: iosSpecFeature,
			checkCommand:  "xcodebuild test -project " + target + ".xcodeproj -scheme " + target + " -destination 'platform=iOS Simulator,name=iPhone 17' -derivedDataPath \"${TMPDIR:-/tmp}/" + target + "-spec-build\"",
		}, true
	case "kotlin-compose-android":
		return specLayout{
			featureInline: androidSpecFeature,
			checkCommand:  "./gradlew testDebugUnitTest --console=plain",
		}, true
	case "laravel-livewire-postgresql":
		return specLayout{
			featureInline: laravelSpecFeature,
			checkCommand:  "php artisan test",
		}, true
	case "rails-hotwire-postgresql":
		return specLayout{
			featureInline: railsSpecFeature,
			testInline:    railsSpecTest,
			testPath:      filepath.Join("test", "integration", "spec_test.rb"),
			checkCommand:  "bin/rails test test/integration/spec_test.rb",
		}, true
	default:
		return specLayout{}, false
	}
}

func readSpecTemplate(name string) (string, error) {
	data, err := specTemplates.ReadFile("templates/spec/" + name)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func writeSpec(stack, app, root string) error {
	layout, ok := specForStack(stack, app, root)
	if !ok {
		return nil
	}
	readme, err := readSpecTemplate("README.md")
	if err != nil {
		return err
	}
	feature := layout.featureInline
	if layout.feature != "" {
		feature, err = readSpecTemplate(layout.feature)
		if err != nil {
			return err
		}
	}
	check, err := readSpecTemplate("check.sh")
	if err != nil {
		return err
	}
	check = strings.ReplaceAll(check, "{{run}}", layout.checkCommand)
	specDir := filepath.Join(root, "spec")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(specDir, "README.md"), []byte(readme), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(specDir, "app.feature"), []byte(feature), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(specDir, "check.sh"), []byte(check), 0o755); err != nil {
		return err
	}
	if layout.testPath == "" {
		return nil
	}
	testBody := layout.testInline
	if layout.testTemplate != "" {
		testBody, err = readSpecTemplate(layout.testTemplate)
		if err != nil {
			return err
		}
	}
	testApp := app
	if stack == "rust-cli" || stack == "rust-service" {
		testApp = cargoPackageFromRoot(app, root)
	}
	testBody = strings.ReplaceAll(testBody, "{{app}}", testApp)
	testBody = strings.ReplaceAll(testBody, "{{module}}", elixirModuleName(app, root))
	testDest := filepath.Join(root, layout.testPath)
	if err := os.MkdirAll(filepath.Dir(testDest), 0o755); err != nil {
		return err
	}
	return os.WriteFile(testDest, []byte(testBody), 0o644)
}
