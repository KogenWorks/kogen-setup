# Drop removed providers from kogen-setup

Slug: kogen-setup-only-three-providers
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Drop removed providers from kogen-setup

Slug: kogen-setup-only-three-providers

### Problem

On current origin/main of kogen-setup, `kogen init` builds init routes from every saved login in the `kogen-loop` catalog except `openai-compatible`, so a saved SuperGrok or OpenCode Go login becomes an init route, and a saved OpenAI-compatible key gets a special message.

### Need

Remove all handling for `supergrok`, `openai-compatible`, `messages-compatible`, and other removed providers with no compatibility path:

- Build init routes only from saved `chatgpt` and `anthropic` logins plus `claude-code` and `antigravity`.
- Remove the OpenAI-compatible special cases and message so the ordinary "not signed in" refusal applies.
- Stop passing a base URL to the discovery request.
- Update `consumes/`, `setup/`, and `spec/` features/prose/tests to match.

Earlier accepted behaviour that names a removed provider is replaced by this request.

### Acceptance

- `kogen init` only offers routes for `chatgpt`, `anthropic`, `claude-code`, and `antigravity`.
- Saved `supergrok` or `openai-compatible` credentials are not offered as init routes and receive no special-case message.
- All unit and spec tests in `kogen-setup` pass.
