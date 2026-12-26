# TNYlab security

## Reporting a vulnerability

Please keep vulnerability details private. Check the [TNYlab Security tab](https://github.com/MieleMadness/TNYlab/security) for **Report a vulnerability**. If that option is unavailable, ask [the maintainer](https://github.com/MieleMadness) for a private contact route through the [project tracker](https://github.com/MieleMadness/OpenCommand/issues). A public request should contain only a request for a secure contact method. Wait for that channel before sharing details.

In private, include the affected Git commit, operating system, component, expected and observed behavior, potential impact and minimal steps to reproduce using synthetic data. For an issue in unmodified upstream Beszel, consult [Beszel's own security policy](https://github.com/henrygd/beszel/security/policy).

## Protecting deployment data

- Keep runtime configuration, data directories, backups and logs outside your checkout and Docker build context. Restrict access to the service account. Commit only templates with dummy values.
- Before sharing diagnostics, remove passwords, keys, tokens, session cookies, playback tickets, complete RTSP URLs, network addresses, device identifiers and personal details. Avoid screenshots of live camera views. Use `docker compose config --quiet` to validate a Compose file without printing expanded credentials.
- Review staged changes before pushing. Ignore rules do not protect files already tracked by Git. To check staged changes locally with Gitleaks 8.30.1, run `gitleaks git --staged --redact .` from the repository root. Automated scans can miss private information.
- If a credential was exposed, revoke or rotate it promptly and check relevant access logs. Removing the file from a later commit does not invalidate the credential.
