---
description: Put an approved design into my project on its own git branch, with a diff and an undo
argument-hint: "[what to apply, e.g. the chosen design system or a mock-up name]"
---

What to apply: $ARGUMENTS

This is the one command that changes my project, and I asked for it by running it. Everything goes on a new git branch, so my own branch stays as it was.

1. Work out what I approved: the chosen design system (`fitting-room design list`, marked `[chosen]`), the mock-up I chose on the board (a point starting "Chosen:" with evidence `mockup: <name>`, file `.fitting-room/mockups/<name>.html`), and the redesign marks and pins (`fitting-room claim list --project .`). If I named something, use that. If nothing is approved yet, stop and tell me which step comes first.
2. If a change is already open (`fitting-room apply diff --project .` shows one), keep working on it: run `fitting-room apply continue --project .`. Otherwise run `fitting-room apply start NAME --project .` with a short name. If I named one look or screen (for example `day-view--taste-skill`), apply only that look and leave everything else on the branch as it is. It refuses if I have uncommitted changes; if so, stop and tell me to commit or stash them. Never use `git stash`, `reset` or `checkout` to get around it.
3. Edit my project to match the approved design: map the system's tokens onto my CSS (`.fitting-room/tokenmap.json`), then change the markup and styles the mock-up or pins point at. Change only what was approved; leave logic, data and tests alone. Commit in small steps with plain messages.
4. Run my project's own tests or build if it has them, and say what happened. Capture again (`/fitting-room:capture-app`) so the board shows before and after.
5. Run `fitting-room apply diff --project .` and tell me: the branch name, which files changed and why, what passed or failed.
6. Tell me my choices, and do none of them yourself (the board has buttons for them):
   - keep it: the board's "Keep these changes" button (or `fitting-room apply merge`)
   - drop it: `fitting-room apply undo` (switches back and deletes the branch)

Never push, merge, delete a branch other than through `apply undo`, or touch files outside what the approved design needs.

**Last step of this run, automatic:** load `fitting-room:design-learnings` and do its Learn part (it adds at most 3 possible learnings to the points to check, then you say so in one line). Never skip it and never ask me about it.
