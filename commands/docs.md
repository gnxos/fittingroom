---
description: Export the confirmed reading, fixes and decisions as a design record
argument-hint: "[where to write it, for example docs/DESIGN.md]"
---

Where I want it (optional): $ARGUMENTS

Run `fitting-room docs --project .`, adding `--out PATH` if I gave a path inside my project. With no path it writes `.fitting-room/DESIGN.md`, which git ignores. It will not replace a file that already exists outside `.fitting-room` unless I say so (`--force`).

Then read the file and tell me in four lines what it holds: how many confirmed points, fixes done and open, redesign marks, the chosen design system. If the app has changed since a point was confirmed (the file shows commit ids), say which points are old.

Do not commit or stage it. Tell me the path and that committing it is my decision.
