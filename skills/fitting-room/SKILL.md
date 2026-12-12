---
name: fitting-room
description: Start the local Fitting Room board for the current project. Use when the user asks for the fitting room, wants to open the review board, or wants to check that the Fitting Room plugin works.
---

# Fitting Room

The plugin ships a small local server. This skill starts it and tells the user where it is.

The tool is the wrapper `bin/fitting-room` in the plugin folder (the folder that holds `.claude-plugin/`, two levels above this file). It builds the binary on first use and needs Go 1.22 or newer. Every `fitting-room ...` below means that wrapper.

## Start the board
1. Run `fitting-room doctor` from the user's project. Report anything missing.
2. Start the server in the background: `fitting-room serve --project .` (use the Bash tool's background option; the process keeps running). Do not pass `--port`: it picks a free port itself, and other tools on the machine may hold common ones.
3. Read its first output line: `Fitting Room board: http://127.0.0.1:<port>/`. That printed address is the only correct one; tell the user it and use it for every later check.
4. Confirm it is up: `curl -s http://127.0.0.1:<port>/api/status` returns JSON with the version and the project path.

## Stop the board
Stop the background process you started. Do not kill processes you did not start.

## Rules
- The server binds to 127.0.0.1 only and refuses non-local requests. Never expose it on another interface.
- Do not claim the board does more than it does. This version only serves a status page.
