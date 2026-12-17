---
description: Write the design brief from the points you confirmed and the screens you marked for redesign
argument-hint: "[what you want the brief to stress]"
---

Notes from me (optional): $ARGUMENTS

Run `fitting-room ...` from my project folder.

1. Run `fitting-room brief --project .`. It drafts `.fitting-room/brief.md` from my confirmed points, the screens and points I marked with "Suggest a change", the open fixes, and lists the assumptions that are still unconfirmed. It keeps a brief that already exists unless the points have changed since (the old one is then in `.fitting-room/brief.old.md`; carry over any lines I changed); `--force` replaces it.
2. Read the draft. Rewrite it into a short brief of at most one page, in plain words: who it is for, how it should feel, what to keep, what to change first, what to avoid. Use only what is in the draft and my notes above. Do not add facts of your own; if you add a guess, mark it "(assumed)". Write it to `.fitting-room/brief.md`.
3. Run `fitting-room start --project .` and give me the board address.
4. Show me the brief in chat and tell me I can change any line by saying so here. Do not ask me questions.

## Rules
- You only write inside `.fitting-room/`. Never touch my project's files or git.
