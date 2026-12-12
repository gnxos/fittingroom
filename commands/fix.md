---
description: Repair the fixes you queued on the board, then test them again
argument-hint: "[address, pages or flags, as for capture-app]"
---

Anything I typed (an address, pages, flags): $ARGUMENTS

I queued fixes on the board with "Ask Claude to fix this". Repair them in my project, and check the result. This is the one step where you may change my project's files, and only for the queued fixes.

1. Run `fitting-room claim list --project .` and take the fixes whose status is `queued`. Read each one's text, evidence and check. If none are queued, say so and stop.
2. For each queued fix, find the cause in the project's code and make the smallest change that repairs it. Do not restyle anything else, do not touch git (no commits, no pushes), and do not start or restart my app. If the project has tests, run them and tell me the result.
3. Tell me which files you changed, and ask me to restart my app if it needs that to show the change (you never restart it).
4. Once I say the app is running with the change, load `fitting-room:recheck` and run it, passing any address, pages and flags I typed.
5. Report one line per fix: fixed, still open and why, or not possible and why. A fix you could not repair goes back to `open` with `fitting-room claim add --project . --id ID --status open`.

## Rules
- Only queued fixes. Never touch a fix that is `open` or `fixed`.
- Never add `--allow-user-data` or `--allow-remote` unless I typed it.
