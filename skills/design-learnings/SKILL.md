---
name: design-learnings
description: Learn this person's design preferences from what they do on the board, automatically after a design or review run, and design from the ones they confirmed. Adds candidate learnings as points to check on the board (Keep or Wrong, no extra work), and reads the kept ones before any feature or screen design. Load it at the START of every design job (use) and at the END of every design, review or apply run (learn).
---

# Design learnings

A person's choices are the best brief there is, and they are lost between runs. This skill turns repeated choices into points on the board. The person confirms or rejects them with the buttons they already use; nobody is interviewed and nothing is typed. Each project has its own learnings, kept in that project's `.fitting-room/`.

## Use (start of every design job)
Run `fitting-room claim list --project .` and take the points whose text starts with `Learning:` and whose status is kept or edited. Treat each as a constraint on layout and wording, below what the person says in this request. Name the ones you used in your write-up ("Used: main action beside the object"). If one clashes with the request, follow the request and say so in a line. Ignore unreviewed ones (not yet confirmed) and wrong or struck ones.

## Learn (end of every design, review or apply run, automatic)
1. Read `.fitting-room/actions.jsonl` (written by the board: one line per thing the person did: time, action, kind, the point's wording, what it points at). Read only lines after the last `Scanned:` date in the note of the point `Learning scan` (create it on the first run with `claim add --kind design --status struck --text "Learning scan" --note "Scanned: <today>"`; update it after each run with `claim add --id ID --note "Scanned: <today>"`). No log yet: stop quietly.
2. Look for patterns, then count them: the same layout idea chosen or rejected again; the same kind of suggestion removed each time; mock-ups chosen over others and what they share; fixes the person marks done quickly versus ignores. Add what the run itself shows too: a mock-up chosen, a redesign marked done.
3. A pattern seen **twice**, or one action with the person's own "always" or "never", becomes a candidate. One-offs stay in the log. Before adding, list the existing `Learning:` points (any status): never add one that matches an existing point, and never re-add one the person marked wrong.
4. Add at most 3 candidates per run, one command each:
`fitting-room claim add --project . --kind design --confidence low --text "Learning: <preference as a layout or wording rule>" --evidence "seen N times: <the actions, by screen or mock-up name>"`
5. Tell the person in one line at the end of your report: "N possible learnings added to the points to check." Do not ask a question and do not wait.

## What a learning is
A layout, structure or wording rule about this project ("buttons for the selected item sit beside it", "keep lists to one tap per task"). Not the look (colour, fonts, radius belong to the design system). Never copy real names, emails or personal data into one. Never change a skill's `SKILL.md` from here: a project learning becomes a skill rule only when the person says so and it has won on new briefs.
