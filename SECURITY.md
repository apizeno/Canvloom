# Security policy

## Scope

Canvloom handles BYOK credentials, provider requests, user assets, imported projects, generated HTML/JavaScript, and local databases. Important boundaries include the encrypted credential store, outbound SSRF checks, portable project sanitization, strict Motion CSP, and `sandbox="allow-scripts"` rendering without `allow-same-origin`.

## Reporting

Do not disclose exploit details, API keys, provider credentials, user data, databases, or unsanitized logs in a public Issue or Pull Request. If the repository GitHub page provides **Report a vulnerability**, use that private channel. This repository has not independently verified whether GitHub private vulnerability reporting is enabled, so the availability of that channel is a maintainer-owned setting.

If the private GitHub channel is unavailable, contact a repository maintainer through the GitHub profile before sharing sensitive material. Do not send secrets in a public comment.

Include the affected commit or version, deployment type, reproduction steps, impact, and sanitized evidence. Preserve the smallest useful proof and avoid testing against data or services you do not own.

## Handling

Maintainers should acknowledge the report privately, reproduce it in an isolated environment, assess affected versions and exposure, prepare a fix and regression test, coordinate disclosure, and document the resolution. No fixed response SLA or bounty program is promised.

## Development safeguards

- Never commit API keys, master keys, private provider URLs, production databases, or unsanitized logs.
- Keep generated Motion HTML inside the existing CSP and sandbox boundary.
- Use the existing safe outbound HTTP client and credential service.
- Report unknown, blocked, and unverified security checks explicitly.
