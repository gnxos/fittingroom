---
description: Redesign one feature (a flow, not a look): today's steps, the pain points, one or two better proposals
argument-hint: "[the feature, in a few words]"
---

The feature: $ARGUMENTS

If I named none, use the open "redesign" marks on the board (`fitting-room claim list --project .`, kind `redesign`) and take the first that is about a feature rather than a screen.

Run `fitting-room ...` from my project folder. You only write inside `.fitting-room/`; never change my project.

1. **Today's flow.** From the screens (Read the `flow-NN-*` images), `.fitting-room/flow.json` and the project's code, list the steps a person takes now, one line each, with taps counted. Use `fitting-room status --project .` and the confirmed users points to say who this is for.
2. **Pain points.** At most five, each tied to a step, each one sentence. Only what you can show from a screen, the audit or the code. Mark a guess "(assumed)".
3. **One or two proposals.** Each: the new steps, what gets removed, what it costs to build (small / medium / large) and what could go wrong. Keep what my confirmed points say works.
4. **Anti-slop gate.** If a proposal comes with a mock-up, write it as `.fitting-room/mockups/<name>.html` (see `fitting-room:redesign-screen`) and run `fitting-room antislop --scope app --base <board address> /mockups/<name>.html`. Revise until it prints `clean`. Do not show a proposal that fails.
5. Write it to `.fitting-room/features/<slug>.md` (lower-case words with dashes). The first line is `# <Feature name>`.
6. Run `fitting-room start --project .`; the note appears under "Feature redesigns" on the board. Summarise in five lines and tell me which proposal you would pick and why. Do not ask me questions.
