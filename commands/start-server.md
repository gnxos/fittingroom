---
description: Show the Fitting Room board for this project, starting its server if needed
---

Run `fitting-room ...` from my project folder (the plugin's `bin/` is on PATH). Make sure the board is running for this project and tell me where it is.

1. Run `fitting-room doctor` and report anything missing.
2. Run `fitting-room start --project .` once, in the foreground. Do not use background mode and do not pass `--port`. The command checks whether this project's board is already running:
   - running the current build: it prints `Fitting Room board: <url> (already running)`;
   - running an older build (after a plugin update): it replaces it and prints `(restarted)`;
   - not running: it starts the board detached, waits until it answers, and prints `(started)`.
3. Tell me the printed address and whether it was started, restarted or already running. That address is the only correct one.
4. To confirm, call `curl -s <url>api/status`: it returns JSON with the version and the project path.

The board binds to 127.0.0.1 only. Never expose it on another interface, and never kill processes by name.
