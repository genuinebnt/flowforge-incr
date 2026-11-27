# 16: Authentication and roles

**Goal:** only known callers use the API, and only operators change things.

## Contract

- `Authorization: Bearer <token>`. 401 without a valid one, 403 if the role is
  not enough.
- `FLOWFORGE_API_TOKENS=name:role:token,...` with roles `viewer`, `operator`.
- The server **refuses to start** without tokens, unless
  `FLOWFORGE_AUTH=disabled` is set on purpose.
- The command line reads `FLOWFORGE_TOKEN`.

## Design

- **Fail closed**, both at startup and per request: anything but a read needs
  write permission, and an unknown role has none.
- **Protect the tree, not each route**, so a new route cannot be forgotten.
- Only **hashes** of tokens are kept. Errors and logs never quote them.
- Idempotency keys are now scoped to the caller.

## Limits

Static tokens cannot expire or be revoked without a restart, and there is no
per-workflow permission. Step 37 adds short-lived signed tokens between services.
