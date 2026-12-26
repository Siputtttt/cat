---
name: clean-secure-code
description: >-
  Guides writing simple, maintainable, and secure code across backend and frontend.
  Use when designing architecture, creating or refactoring features, writing API
  endpoints, handling authentication or database queries, or reviewing code quality
  and security in tes-casn.
---

# Clean & Secure Code

Keep code boring, readable, and safe by default. Prefer clear structure over clever abstractions.

## Simplicity Rules

1. **KISS & YAGNI**: Build only what the current feature needs. Do not add plugin systems, generic factories, or unused layers.
2. **Shallow structure**: Group code by feature or clear responsibility (e.g., `handlers` / `services` / `repo` on backend; `pages` / `components` / `lib` on frontend). Avoid nesting abstractions more than 3 levels deep.
3. **Small, focused functions**: One clear job per function. Use early returns instead of deep `if/else` nesting.
4. **Single source of truth**: Define shared types, constants, and validation schemas in one place per app. Avoid magic numbers—use named constants (e.g., `TWK_CORRECT_SCORE = 5`).
5. **Explicit errors**: Return clear, user-safe error messages to the client. Log detailed technical errors only on the server (never stack traces or SQL errors in API responses).
6. **Zero dead code**: Remove unused imports, commented-out blocks, and debug logs before finishing.

## Security Defaults (Non-Negotiable)

1. **Validate all external input**: Validate request bodies, query params, and route params at the boundary (type, length, enum, range). Reject unknown/invalid payloads early.
2. **Parameterized queries only**: Never concatenate user input into SQL or shell commands. Use ORM/query builders or prepared statements.
3. **Protect exam integrity (server-side truth)**:
   - Never send correct answers, explanations, or TKP point weights in active exam payloads.
   - Calculate scores and validate exam timers on the server—never trust client-submitted scores or remaining time.
4. **Safe authentication & sessions** (when auth is added):
   - Hash passwords with `argon2` or `bcrypt` (never plain text, MD5, or SHA-1).
   - Store tokens in `HttpOnly`, `Secure`, `SameSite=Lax` cookies or follow strict short-lived token handling.
   - Verify resource ownership on every private endpoint (prevent IDOR, e.g., user A reading user B's attempt).
5. **Secrets & config hygiene**:
   - Read secrets (`DB_URL`, `JWT_SECRET`, API keys) strictly from environment variables.
   - Keep `.env` out of git; commit `.env.example` with dummy values only.
6. **XSS & CORS safety**:
   - Escape/render user or question content safely; avoid raw HTML injection (`dangerouslySetInnerHTML`, `v-html`) unless sanitized first.
   - Restrict CORS to explicit allowed origins in production.
   - Add basic rate limiting on auth and exam submission endpoints.

## Quick Review Checklist

Before finishing any code change, verify:
- [ ] Can a new developer read the main flow top-to-bottom in under 1 minute?
- [ ] Are inputs validated and errors handled cleanly without leaking internals?
- [ ] Are there any hardcoded secrets, raw SQL strings, or exposed answer keys?
- [ ] Are dependencies minimal (no heavy library added for a 5-line helper)?
