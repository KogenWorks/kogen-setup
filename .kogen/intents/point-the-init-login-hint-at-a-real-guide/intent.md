# Point the init login hint at a real guide

Slug: point-the-init-login-hint-at-a-real-guide
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### point-the-init-login-hint-at-a-real-guide

### Problem
When nobody is signed in, `kogen init` ends its hint with: with anthropic or claude-code, init then needs the configuration-first files described in docs/getting-started.md ("Without ChatGPT"). Kogen's `docs/getting-started.md` has no such section. The statement is also out of date: Init writes the lineup itself for an Anthropic key or a Claude Code token. The path is relative, so a person with only the installed `kogen` cannot open it.

### Need
- The last line of the login hint is exactly: sign-in guide: https://github.com/KogenWorks/kogen/blob/main/docs/getting-started.md, section "2. Sign in"
- The other four lines, the refusal, its exit status and the fact that nothing is read or written stay as they are. The Claude Code line keeps `CLAUDE_CODE_OAUTH_TOKEN`, the name Claude Code uses.
- Users of this text: the `provider/login` refusal of `kogen init`, its rendered and JSON output, and `TestInitWithoutLoginWritesNothing` in `setup/init_test.go`, which changes with it.

### Acceptance
Run from the repository root. It fails today.

```sh
! grep -qF 'Without ChatGPT' setup/init_route.go setup/init_test.go && grep -qF 'sign-in guide: https://github.com/KogenWorks/kogen/blob/main/docs/getting-started.md, section "2. Sign in"' setup/init_route.go && go test -count=1 -run '^TestInitWithoutLoginWritesNothing$' ./setup
```
