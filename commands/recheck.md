---
description: After repairs, capture the app again and test every fix on the board
argument-hint: "[address, pages or flags, as for capture-app]"
---

Anything I typed (an address, pages, flags): $ARGUMENTS

Run `fitting-room ...` from my project folder. I have been repairing the faults in the Fixes needed list and want them checked again.

1. Load `fitting-room:capture-app` with Skill and run it exactly as it says, passing any address, pages and flags I typed and no others. If `.fitting-room/flow.json` exists, capture with `--flow .fitting-room/flow.json` so the screens reached by clicking are taken again. If it stops for any reason (app not running, personal data found), give me its message and stop.
2. Run `fitting-room recheck --project .`. It adds a fix for any new measured fault and tests every fix again; fixes that pass are marked fixed on the board, and fixes that came back are reopened.
3. Run `fitting-room start --project .` and give me the board address.
4. Report: how many fixes are now fixed, which are still open and why (use the tool's lines word for word), and any NEW ones. Fixes with no automatic check stay as they are: say which ones I should mark by hand.

## Rules
- Never change my project's files or git, and never start my app. You only write inside `.fitting-room/`.
