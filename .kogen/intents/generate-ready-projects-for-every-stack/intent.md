# Generate ready projects for every stack

Slug: generate-ready-projects-for-every-stack
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### generate-ready-projects-for-every-stack


### Problem

On main, `kogen-setup generate` leaves projects incomplete or hung: unnamed command lists ignore `run_ready` (`go-service` hangs); Go modules stay `example.com/project`; servers hang or orphan children; most stacks get no `.gitignore`, check or Git commit; dotted names are refused.

### Need

Fetch `lab/generate-ready` (one commit on `64aa57afc5aaddfcbdfc2461986f9e0b560a522e`, root tree `91d871ebdb29888cb9ff7a68296624817fb5a038`) and apply its diff uncommitted with `git diff --binary 64aa57afc5aaddfcbdfc2461986f9e0b560a522e FETCH_HEAD | git apply`; write nothing else. Keep every hunk of that diff. The commit:

- allows internal single dots in app names, including Elixir module names;
- honors `run_ready` on named and unnamed recipes, adds built-in loopback readiness per stack, lets a built-in-readiness command that exits 0 pass, and reaps process-group and observed detached descendants after every command, failing on a failed cleanup or an undecodable manifest;
- adds `generate/project.go`: stack-valid module, package and identifier names, Go `example.com/project` rewrite and `main_test.go` (stock go-service `main.go` gets a `newHandler` for it), Expo `app.json` slug, `.gitignore`, build cleanup, stack checks run by generate, and an initial Git commit (amending the last one if the recipe already committed);
- sets `ASTRO_TELEMETRY_DISABLED`, `NEXT_TELEMETRY_DISABLED` and `EXPO_NO_TELEMETRY` to 1 for recipe commands unless set;
- adds starter specs in `generate/spec.go` for the stacks without one;
- turns on supervision in `cmd/kogen-setup/main.go`, updates tests (some stub the go spec check, so a busy port 8080 does not fail them), `spec/` and `README.md`.

14 files in `README.md`, `cmd/kogen-setup/`, `generate/` and `spec/`.

For Shape: write no checkout files and submit no blocked report. The 87,226-byte diff over 14 files is above the 8-file and 65,536-byte limits. Defer the controls: in controls.json give a "deferred" reason naming that size and `lab/generate-ready`, omit "correct", and list every acceptance.feature scenario under "unproven" with needs `generate/generate.go`.

Unchanged: `setup/`, `contract/`, CLI JSON schema and exit codes. Earlier Intents are history; unit tests and spec stay green.

### Acceptance

Runs from the repo root, fails on main and passes after.

1. `go-service` and `astro-content` with `demo.test` return promptly, reap servers and detached PIDs, derive `module demo.test`, clean `project` and `dist`, add `.gitignore` and leave 1 clean Git commit each (`astro-content` also passes `spec/check.sh`):

```sh
d=$(mktemp -d) && trap 'test -z "$p" || kill "$p" 2>/dev/null; rm -rf "$d"' EXIT && go build -o "$d/s" ./cmd/kogen-setup && mkdir -p "$d/m" "$d/b" && gp=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])') && cat >"$d/m/go-service.json" <<J
{"starting_points":[{"commands":["mkdir {{app}} && (cd {{app}} && go mod init example.com/project && printf 'package main\n\nimport (\n\t\"log\"\n\t\"net/http\"\n)\n\nfunc main() {\n\thttp.HandleFunc(\"/\", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(\"ok\")) })\n\tlog.Fatal(http.ListenAndServe(\"127.0.0.1:$gp\", nil))\n}\n'>main.go && printf '#!/bin/sh\nexit 0\n'>project && chmod +x project)","(cd {{app}} && go build ./...)","(cd {{app}} && go test ./...)","(cd {{app}} && go run .)"],"run_ready":{"url":"http://127.0.0.1:$gp/","body":"ok"}}]}
J
printf '{"starting_points":[{"commands":["npm create astro@latest {{app}} -- --yes","(cd {{app}} && npm run dev -- --host 127.0.0.1)"]}]}' >"$d/m/astro-content.json" && cat >"$d/b/npm" <<EOF
#!/bin/sh
[ "\$1" = create ] && { a="\$3"; mkdir -p "\$a/node_modules/.bin" "\$a/dist"; printf '{"name":"%s"}\n' "\$a">"\$a/package.json"; printf '#!/bin/sh\nwhile [ \$# -gt 0 ]; do [ "\$1" = --outDir ] && o="\$2" && shift 2 || shift; done; mkdir -p "\$o"; printf "<html><body>Astro</body></html>">"\$o/index.html"\n'>"\$a/node_modules/.bin/astro"; chmod +x "\$a/node_modules/.bin/astro"; exit 0; }
python3 - "$d/pid" <<'PY' &
import http.server,os,sys; os.setsid(); open(sys.argv[1],"w").write(str(os.getpid()))
class H(http.server.BaseHTTPRequestHandler):
 def do_GET(self): self.send_response(200); self.end_headers(); self.wfile.write(b"Astro")
 def log_message(self,*a): pass
http.server.HTTPServer(("127.0.0.1",4321),H).serve_forever()
PY
wait
EOF
chmod +x "$d/b/npm" && printf '#!/bin/sh\ncase "$*" in *"-tags spec"*) exit 0;; esac\nexec %s "$@"\n' "$(command -v go)" >"$d/b/go" && chmod +x "$d/b/go" && pt=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1]);s.close()')
python3 -m http.server "$pt" --bind 127.0.0.1 --directory "$d/m" >/dev/null 2>&1 & p=$!
curl -s --retry 30 --retry-connrefused --retry-delay 1 -o /dev/null "http://127.0.0.1:$pt/go-service.json" && export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 GIT_AUTHOR_NAME=A GIT_AUTHOR_EMAIL=a@e.test GIT_COMMITTER_NAME=A GIT_COMMITTER_EMAIL=a@e.test && PATH="$d/b:$PATH" perl -e 'alarm 300;exec @ARGV' "$d/s" generate --menu "http://127.0.0.1:$pt/" go-service demo.test "$d/o1" >/dev/null && g="$d/o1/demo.test" && grep -qx 'module demo.test' "$g/go.mod" && test -f "$g/.gitignore" -a -f "$g/main_test.go" -a ! -e "$g/project" && test "$(git -C "$g" rev-list --count HEAD)" -eq 1 && test -z "$(git -C "$g" status --porcelain)" && (cd "$g" && go test ./...) >/dev/null && python3 -c 'import socket,sys;s=socket.socket();rc=s.connect_ex(("127.0.0.1",int(sys.argv[1])));sys.exit(rc==0)' "$gp" && PATH="$d/b:$PATH" perl -e 'alarm 300;exec @ARGV' "$d/s" generate --menu "http://127.0.0.1:$pt/" astro-content demo.test "$d/o2" >/dev/null && ! kill -0 "$(cat "$d/pid")" 2>/dev/null && a="$d/o2/demo.test" && test -f "$a/.gitignore" -a ! -e "$a/dist" && test "$(git -C "$a" rev-list --count HEAD)" -eq 1 && (cd "$a" && sh spec/check.sh) >/dev/null
```
