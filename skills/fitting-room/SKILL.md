---
name: fitting-room
description: Show or start the local Fitting Room board for the current project. Use when the user asks for the fitting room, the board, or wants to check that the Fitting Room plugin works. Reuses the board if it is already running.
---

# Fitting Room

The plugin ships a small local server. This skill makes sure it is running for the user's project and tells them where it is.

The tool is the wrapper `bin/fitting-room` in the plugin folder (the folder that holds `.claude-plugin/`, two levels above this file). It builds the binary on first use and needs Go 1.24 or newer. Every `fitting-room ...` below means that wrapper.

## Show the board
1. Run `fitting-room doctor` from the user's project and report anything missing.
2. Run `fitting-room start --project .` once, in the foreground. Do not use background mode and do not pass `--port`. The command checks whether this project's board is already running:
   - running the current build: it prints `Fitting Room board: <url> (already running)`;
   - running an older build (after a plugin update): it replaces it and prints `(restarted)`;
   - not running: it starts the board detached, waits until it answers, and prints `(started)`.
3. Tell the user that printed address and whether it was started or already running. That address is the only correct one; use it for any later check.
4. To confirm, call `curl -s <url>api/status`. It returns JSON with the version and the project path.

## Stop the board
`fitting-room stop --project .` stops only this project's board. Never kill processes by name.

## Rules
- The server binds to 127.0.0.1 only and refuses non-local requests. Never expose it on another interface.
- Do not claim the board does more than it does. This version only serves a status page.
