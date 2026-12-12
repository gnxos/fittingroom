---
description: Explain what the app does, its features, flows and screens, so every later step works from that understanding
---

Run `fitting-room ...` from my project folder. This step is read-only for my project: you read my code and the captured screens, and write one file inside `.fitting-room/`. Never change my project's files, never run my app, never touch git.

## 1. Gather
- The screens and how each is reached: `fitting-room status --project .`, `.fitting-room/flow.json` and `.fitting-room/flows.json` if they exist, and the screenshots (Read them; start with the desktop light ones).
- My confirmed points: `fitting-room claim list --project .` (only kept or edited points are facts).
- The code, with Glob, Grep and Read: routes or pages, components, templates, handlers, data models, and anything that shows what a person can do (buttons, forms, menus). Skip `node_modules`, build output and vendored files. If the project is large, read the entry points and the files that the screens point to, and say in `unknown` what you did not read.

## 2. Write `.fitting-room/overview.json`
Use the Write tool. Valid JSON in exactly this shape, plain words, no real people's names (say "a parent", "the admin"):

```
{
  "purpose": "one or two sentences: what the app is for",
  "users": ["who uses it and what they come to do"],
  "features": [{"name": "Log an entry", "what": "what a person can do, in one sentence", "screens": ["screen names"]}],
  "flows": [{"name": "Log a feeding", "goal": "what the person is trying to get done",
             "steps": [{"screen": "Day view", "action": "Opens the log box"}]}],
  "screens": [{"name": "Day view", "purpose": "what this screen is for", "actions": ["what a person can do here"]}],
  "unknown": ["things you could not tell from the code and the screens"]
}
```

Rules:
- Cover every screen in the capture, using the same names as the board (the names in `flow.json`, or the page names).
- Flows are journeys at design level: which screens a person moves through to reach a goal. No typing, no success or error states, no QA scripts. Two to six flows is plenty; write the ones the app is really built around.
- State only what the code and the screens show. A guess goes in `unknown` ("The admin may also log care: not clear"), never in a feature.
- Keep every sentence short enough to read at a glance.

## 3. Report
Run `fitting-room start --project .` and give me the board address. In four short lines say what the app is for, how many features, flows and screens you found, what you could not tell, and that the overview is under "What this app does" on the Understand step.

## Rules
- Write only `.fitting-room/overview.json`.
- Never add an override flag or touch my files unless I typed it.
