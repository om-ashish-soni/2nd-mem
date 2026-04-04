# EPIC: SECONDMEM-AUTH-COPILOT — GitHub Copilot Auth Provider

## Feature Summary

Enable secondmem to use a user's existing GitHub Copilot subscription as a free LLM backend, with two implementation modes — an official PAT-based flow and an advanced device-flow mode mirroring how open-source tools like `aider` and `copilot-api` work.

---

## Technical Background — The 3-Layer Token System

Copilot auth is NOT a simple API key. It is a 3-layer token exchange:

```
Layer 1 — GitHub OAuth Token (ghu_xxxx) or Fine-grained PAT (ghp_xxxx)
  ↓  obtained via Device Flow using VSCode's client_id
  ↓  OR created manually as a fine-grained PAT with "Copilot Requests" permission

Layer 2 — Copilot Session Token (short-lived, ~30 min)
  ↓  exchange GitHub token for a Copilot session token
  ↓  GET https://api.github.com/copilot_internal/v2/token
  ↓  expires every ~30 minutes, must be refreshed automatically

Layer 3 — Actual LLM API Call
  → POST https://api.githubcopilot.com/chat/completions
  → Authorization: Bearer <copilot_session_token>
  → OpenAI-compatible request body
  → Models available: GPT-4o, Claude Sonnet 4.5, Gemini Pro and more
```

## Two Implementation Paths

| Path | What It Is | Risk |
|---|---|---|
| Path A — Official PAT | Fine-grained PAT with `Copilot Requests` permission | None — fully official |
| Path B — Device Flow | VSCode client_id OAuth device flow | ToS violation risk — unofficial |

---

## Stories

---

### SECONDMEM-019 | GitHub Copilot Auth — Official PAT Mode

**Type:** Story
**Priority:** P1
**Epic:** Auth System
**Status:** To Do

#### User Story

As a secondmem user with a GitHub Copilot subscription, I want to authenticate using a fine-grained GitHub PAT so I can use Copilot models without paying for a separate API key.

#### How It Works

```
1. User visits: https://github.com/settings/personal-access-tokens/new
2. Creates fine-grained PAT with "Copilot Requests" permission
3. Runs: secondmem auth copilot --pat
4. CLI prompts for token, validates scope, saves to config
5. On every LLM call:
   a. GET https://api.github.com/copilot_internal/v2/token
      Authorization: Bearer ghp_xxxx
   b. Returns: { token: "tid=...", expires_at: ... }
   c. POST https://api.githubcopilot.com/chat/completions
      Authorization: Bearer <session_token>
      OpenAI-compatible body
```

#### CLI UX

```bash
secondmem auth copilot --pat

# Output:
Enter your GitHub fine-grained PAT (needs "Copilot Requests" permission): ****
Validating token...
✓ Token valid
✓ Copilot subscription verified: Pro
✓ Saved to ~/.secondmem/config.toml

secondmem auth status
# provider: copilot (pat mode) | user: @om | model: gpt-4o
```

#### Config Written

```toml
[copilot]
mode = "pat"
github_token = "ghp_xxxx"
session_token = ""        # filled at runtime, refreshed every 30 min
session_expires = ""
model = "gpt-4o"
```

#### Acceptance Criteria

- [ ] `secondmem auth copilot --pat` prompts for token interactively (masked input)
- [ ] Validates token has Copilot Requests scope before saving
- [ ] Token stored to `~/.secondmem/config.toml` under `[copilot]`
- [ ] On every ingest/ask: PAT exchanged for session token before LLM call
- [ ] Session token cached in memory, refreshed 2 min before 30 min expiry
- [ ] If PAT is invalid or expired: clear error message + re-auth prompt shown
- [ ] `secondmem auth status` shows `provider: copilot (pat mode)`
- [ ] Works on Linux, macOS, and Windows

---

### SECONDMEM-019b | GitHub Copilot Auth — Device Flow Mode (Advanced/Unofficial)

**Type:** Story
**Priority:** P2
**Epic:** Auth System
**Status:** To Do

> **WARNING:** This story implements an unofficial integration using GitHub's internal Copilot API via VSCode's public OAuth client ID (`Iv1.b507a08c87ecfe98`). This is not officially sanctioned for third-party tools and may violate GitHub's Terms of Service. secondmem MUST show a clear disclaimer to the user before proceeding. Use at your own risk.

#### User Story

As a power user, I want to authenticate via GitHub OAuth device flow (the same way aider and open-source tools do it) so I don't need to manually create a PAT.

#### How It Works

```
Step 1 — Request Device Code
POST https://github.com/login/device/code
Body: {
  "client_id": "Iv1.b507a08c87ecfe98",   ← VSCode's public client ID (same for all users)
  "scope": "read:user"
}
Response: { device_code, user_code, verification_uri, expires_in, interval }

Step 2 — Show User Code
Display: https://github.com/login/device
Display: user_code (e.g. ABCD-1234)
Copy user_code to clipboard automatically
Open browser automatically if possible

Step 3 — Poll for GitHub OAuth Token
POST https://github.com/login/oauth/access_token
Body: {
  "client_id": "Iv1.b507a08c87ecfe98",
  "device_code": "...",
  "grant_type": "urn:ietf:params:oauth:grant-type:device_code"
}
Poll every `interval` seconds until:
  → access_token returned (ghu_xxxx)  ← long-lived GitHub OAuth token
  → or expires_in exceeded → timeout error

Step 4 — Save OAuth Token
Save ghu_xxxx to ~/.secondmem/config.toml

Step 5 — Runtime: Exchange for Copilot Session Token (same as PAT mode)
GET https://api.github.com/copilot_internal/v2/token
Authorization: Bearer ghu_xxxx
→ returns short-lived session token
→ used for actual LLM calls to api.githubcopilot.com
```

#### CLI UX

```bash
secondmem auth copilot --device

# Output:
! WARNING: This uses GitHub's internal Copilot API via the VSCode OAuth app.
! This is not officially supported for third-party tools and may violate
! GitHub's Terms of Service. Proceed at your own risk.
Continue? [y/N]: y

Open this URL in your browser: https://github.com/login/device
Enter code: ABCD-1234  ← copied to clipboard automatically

Waiting for GitHub authorization...
✓ Authenticated as @om
✓ Copilot subscription verified: Pro
✓ Saved to ~/.secondmem/config.toml
```

#### Config Written

```toml
[copilot]
mode = "device"
github_token = "ghu_xxxx"    # long-lived GitHub OAuth token
session_token = ""
session_expires = ""
model = "gpt-4o"
```

#### Acceptance Criteria

- [ ] Full device flow implemented: POST device/code → poll access_token → save
- [ ] Browser opened automatically (fallback: print URL if browser unavailable)
- [ ] `user_code` copied to clipboard automatically
- [ ] **Disclaimer displayed — user must type `y` to confirm before any request is made**
- [ ] Verifies active Copilot subscription after auth succeeds
- [ ] Token saved to config.toml under `[copilot]`
- [ ] Runtime session token exchange + refresh identical to SECONDMEM-019
- [ ] `secondmem auth status` shows `provider: copilot (device-flow mode)`
- [ ] Handles polling edge cases: `authorization_pending`, `slow_down`, `expired_token`, `access_denied`
- [ ] Works on Linux, macOS, and Windows

---

### SECONDMEM-019c | Copilot Session Token Manager

**Type:** Sub-task
**Priority:** P1
**Epic:** Auth System
**Blocks:** SECONDMEM-019, SECONDMEM-019b
**Status:** To Do

#### Description

The Copilot session token (`tid=...`) is short-lived (~30 minutes). A token manager must handle expiry and refresh transparently so ingest/ask operations never fail mid-run due to a stale token.

#### Implementation (Go)

```go
type CopilotTokenManager struct {
    githubToken  string       // long-lived PAT (ghp_) or OAuth token (ghu_)
    sessionToken string       // short-lived Copilot session token
    expiresAt    time.Time
    mu           sync.Mutex
}

func (m *CopilotTokenManager) GetSessionToken() (string, error) {
    m.mu.Lock()
    defer m.mu.Unlock()

    // Refresh 2 minutes before actual expiry to avoid edge cases
    if time.Now().Before(m.expiresAt.Add(-2 * time.Minute)) {
        return m.sessionToken, nil
    }
    return m.refresh()
}

func (m *CopilotTokenManager) refresh() (string, error) {
    // GET https://api.github.com/copilot_internal/v2/token
    // Authorization: Bearer <githubToken>
    // Parse response: { token: "tid=...", expires_at: <unix_timestamp> }
    // Save to m.sessionToken and m.expiresAt
}
```

#### Acceptance Criteria

- [ ] Session token refreshed automatically 2 min before expiry
- [ ] Thread-safe using `sync.Mutex`
- [ ] Shared by both PAT mode (SECONDMEM-019) and device flow mode (SECONDMEM-019b)
- [ ] Refresh failure surfaces a clear error message — does not silently fail
- [ ] Refresh events logged to `~/.secondmem/logs/ingest.log`
- [ ] Token never written to disk — held in memory only during session

---

### SECONDMEM-019d | Copilot Model Selection

**Type:** Sub-task
**Priority:** P2
**Epic:** Auth System
**Parent:** SECONDMEM-019
**Status:** To Do

#### Description

Copilot hosts multiple models (GPT-4o, Claude Sonnet 4.5, Gemini Pro, etc). The available model list is dynamic and discoverable at runtime via the Copilot models endpoint. secondmem should let users choose their preferred model at auth time or change it later.

#### Model Discovery

```bash
GET https://api.githubcopilot.com/models
Authorization: Bearer <session_token>
# Returns list of models available for user's subscription tier
```

#### CLI

```bash
# Set model at auth time
secondmem auth copilot --pat --model claude-sonnet-4-5

# Change model later
secondmem config set copilot.model gpt-4o

# List available models
secondmem auth copilot --list-models
```

#### Config

```toml
[copilot]
model = "claude-sonnet-4-5"    # default — best reasoning for knowledge tasks
```

#### Acceptance Criteria

- [ ] `--model` flag accepted on `secondmem auth copilot`
- [ ] `secondmem config set copilot.model <name>` updates config
- [ ] `secondmem auth copilot --list-models` fetches and prints available models
- [ ] Default model set to `claude-sonnet-4-5` (best for knowledge base reasoning)
- [ ] Invalid model name: clear error with list of valid options

---

## Story Summary

| Story | Description | Mode | ToS Risk | Priority |
|---|---|---|---|---|
| SECONDMEM-019 | PAT-based Copilot auth | Official | None | P1 |
| SECONDMEM-019b | Device flow Copilot auth | Unofficial | Yes — disclaimer required | P2 |
| SECONDMEM-019c | Session token manager (shared) | Both | None | P1 |
| SECONDMEM-019d | Model selection | Both | None | P2 |

## Implementation Order

```
1. SECONDMEM-019c  →  build session token manager first (shared foundation)
2. SECONDMEM-019   →  PAT mode (official, ship this first)
3. SECONDMEM-019   →  validate + end-to-end test with real ingest + ask
4. SECONDMEM-019b  →  device flow mode (power user, ship after PAT is stable)
5. SECONDMEM-019d  →  model selection (polish, last)
```

## Key Endpoints Reference

| Purpose | Method | URL |
|---|---|---|
| Request device code | POST | `https://github.com/login/device/code` |
| Poll for OAuth token | POST | `https://github.com/login/oauth/access_token` |
| Exchange for session token | GET | `https://api.github.com/copilot_internal/v2/token` |
| LLM completions | POST | `https://api.githubcopilot.com/chat/completions` |
| List available models | GET | `https://api.githubcopilot.com/models` |

## Notes

- VSCode's public OAuth client_id used in device flow: `Iv1.b507a08c87ecfe98` — this is hardcoded in official Copilot extensions and is the same for all users
- The Copilot completions endpoint is OpenAI-compatible — same request/response shape as `api.openai.com/v1/chat/completions`
- Session tokens are never written to disk — only the long-lived github_token is persisted in config.toml
- Both auth modes share the same `CopilotProvider` struct in `providers/copilot.go` — only token acquisition differs