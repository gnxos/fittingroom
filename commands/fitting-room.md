---
description: Run Fitting Room: capture your app, write the reading, and tell me what to check next
argument-hint: "[app-address] [paths...] [flags]"
---

Anything I typed (an address, pages, flags): $ARGUMENTS

Run `fitting-room ...` from my project folder (the plugin's `bin/` is on PATH). This is the one command to run. Running it again continues from wherever the project is.

## 1. Where is the project?
Run `fitting-room status --project .`. It prints the stage, a `next:` line, and `who does it:` saying whether the next step is yours (Claude's) or mine.

## 2. Do the steps for that stage, in order
Load the other commands with the Skill tool by name and pass along any address, pages and flags I typed above. Do not type flags I did not type.

- **stage capture:** load `fitting-room:capture-app`. If it stops for any reason (the app is not running, several apps are running, personal data was found, an error), give me its message and the options it gives, and **stop**. Do not go on to the reading.
- **After a capture that worked, or stage read:** load `fitting-room:read-app`.
- **stage fix:** load `fitting-room:fix`. These are fixes I queued on the board for you to repair.
- **stage rework:** load `fitting-room:read-app`; it reworks only the points I marked wrong or not sure.
- **stage review:** nothing for you to write. The points are waiting for me on the board.
- **stage confirmed:** the reading is confirmed. Offer the design steps in one line each: `/fitting-room:suggest`, `/fitting-room:design`, then `/fitting-room:apply`. Never apply on your own.
- **stage applied:** changes sit on a Fitting Room branch. Say the branch name and that merging or undoing is the user's choice.

Those commands each end with a report. When you run them from here, keep each one short and give me one combined report at the end.

## 3. Finish
Run `fitting-room start --project .` and `fitting-room status --project .` again. Then tell me:
- the board address;
- what you did in this run (and anything you could not do);
- if you captured: the report in two parts, **Capture found** (only what the tool measured) and **My observations** (your own reading, labelled as such);
- the reading: how many points, how many are low confidence, the two or three I should check first;
- the next step, in your own words (do not paste the status lines), and if it is your step, the command to run (`/fitting-room:fitting-room`); if it is mine, exactly what to do on the board.

## Rules
- Never start my app, and never add `--allow-user-data` or `--allow-remote` unless I typed it.
- If a step stops, stop the whole run and tell me why. Do not work around it.
- Do not touch my project's files or git. You only write inside `.fitting-room/`.
