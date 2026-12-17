# Fitting Room commands

One table for every feature. A feature's first row explains it; the rows under it are its options.

- **In app:** ✅ you can do it from the board, ⬜ you cannot. Board entries come from reading the source, not from clicking through each button.
- **What the board cannot do yet:** redesign a feature, fix all visual faults at once, start or stop the board. Use the slash command.
- **Board button:** what to press on the board. A blank cell means there is no button (the board may still show the result).
- **Slash commands** are typed in Claude Code.
- **Terminal commands** are on the PATH inside Claude Code. In your own terminal, run `bin/fitting-room` from the plugin folder.
- Most terminal commands also take `--project DIR` (default: the current folder).
- A blank cell means there is no such command.

| Feature | Slash command | Terminal command | Option | In app | Board button | What it does |
|---|---|---|---|:-:|---|---|
| **Run the next step** | `/fitting-room:fitting-room` |  |  | ✅ | **Capture the app** | Works out where the project is and does what comes next. |
|  |  |  | `address` | ⬜ |  | Address of your running app, if it should not be detected. |
|  |  |  | `pages…` | ⬜ |  | Pages to capture, such as `/ /settings`. |
|  |  |  | `flags` | ⬜ |  | Passed to capture, such as `--force`. |
| **Capture and read the app** | `/fitting-room:capture-app` | `fitting-room capture` |  | ✅ | **Capture the app**; **Capture again** (after files change) | Screenshots the running app (desktop and phone, light and dark), audits it and writes the reading. |
|  |  |  | `address / --base URL` | ⬜ |  | The app's address. The slash command takes it bare, the terminal uses `--base`. |
|  |  |  | `/path …` | ⬜ |  | Pages to capture. Without them, the app's own links are followed. |
|  |  |  | `notes` | ⬜ |  | Slash command only: anything Claude should know about the app. |
|  |  |  | `--force` | ✅ | **Capture anyway** (after a capture was skipped) | Capture even if no project file changed. |
|  |  |  | `--flow FILE` | ⬜ |  | Terminal only: also capture screens reached by clicking. |
|  |  |  | `--allow-user-data` | ✅ | **Capture with personal data** (after the check stops a capture; asks first) | Capture pages that show personal data. |
|  |  |  | `--allow-remote` | ⬜ |  | Capture a deployed site you own. |
| **Recommend improvements** | `/fitting-room:design` |  |  | ✅ | **Suggest improvements for all screens** | Suggests every redesign and wording change it finds, with mock-ups for the top three redesigns. |
|  |  |  | `focus` | ⬜ |  | Words such as "the header" to narrow what is looked at. |
| **Design system** | `/fitting-room:design system` | `fitting-room design` |  | ✅ | **Preview**; **Apply to my project** | One look for the whole app. On the board you preview one on your screens, or apply it. |
|  |  |  | `system [name]` | ⬜ |  | Slash command: choose, preview and, when you say so, apply a system. |
|  |  |  | `list` | ✅ |  | Terminal: show the systems and which one is chosen. |
|  |  |  | `preview NAME --base URL` | ✅ | **Preview** (Design system tab) | Terminal: screenshot your app with that look. Project files stay as they are. Also takes `--flow`, `--allow-user-data`, `--allow-remote`. |
|  |  |  |  | ✅ | **Browse more themes** (Design system tab) | Board only: Hallmark's themes as pictures, with search, each with **Preview**; **Close themes** goes back. |
|  |  |  | `apply NAME` | ✅ | **Apply to my project** (Design system tab) | Terminal: record the choice and print its style tokens. |
| **Redesign one screen** | `/fitting-room:design screen` |  |  | ✅ | **Redesign** tab, **Redesign this screen** | Builds designs of a screen. On the board you can also mark the part to change, say what you want, and start from a blank page. |
|  |  |  | `name` | ✅ | Screen dropdown | Which screen. Without it, the first open redesign mark. |
|  |  |  | `style` | ✅ | Style dropdown | Which style. Say `compare` for one mock-up per style. |
| **Redesign a feature** | `/fitting-room:design feature` |  |  | ⬜ |  | Writes today's steps, pain points and better proposals. The app shows the results. |
|  |  |  | `description` | ⬜ |  | The flow, in a few words. |
| **Style shelf** |  | `fitting-room styles` |  | ✅ |  | The design styles used for mock-ups. |
|  |  |  | `list` | ✅ | Style dropdown | Show the styles and which are installed. |
|  |  |  | `add NAME…` | ✅ | **Redesign this screen** | Install styles. The app installs one the first time you use it. |
|  |  |  | `add --starter` | ⬜ |  | Install the starter styles. |
|  |  |  | `rm NAME` | ⬜ |  | Remove a style. |
| **Design fault check** | `/fitting-room:design-slop` | `fitting-room design-slop` |  | ✅ | **Capture the app** runs it | Checks accessibility, layout and generic-look faults. The slash command checks your app; the terminal command checks the pages you name. |
|  |  |  | `notes` | ⬜ |  | Slash command: anything to look at in particular. |
|  |  |  | `--fix [numbers]` | ⬜ |  | Slash command: list visual faults, ask once, repair on a new git branch. |
|  |  |  | `--base URL /page …` | ⬜ |  | Terminal (required): where the page is served. |
|  |  |  | `--scope page\|app` | ⬜ |  | Terminal: `app` relaxes rules for dense tool screens. Default `page`. |
|  |  |  | `--allow CHECKS` | ⬜ |  | Terminal: comma-separated checks to accept. |
|  |  |  | `--stamp` | ⬜ |  | Terminal: also require the Hallmark stamp in the CSS. |
| **Review in chat** | `/fitting-room:review` |  |  | ⬜ |  | Checks the wording on changed screens, then lists every open fault and suggestion in Claude Code; you pick by number and they are made in the same session. |
| **Retest fixes** |  | `fitting-room recheck` |  | ✅ | **Capture the app** | Adds measured faults as fixes and tests every fix again. |
| **Design brief** | `/fitting-room:brief` | `fitting-room brief` | `what to stress` | ⬜ |  | For Claude; drafted automatically before designing. The slash command writes a tidier one. |
|  |  |  | `--force` | ⬜ |  | Terminal: replace a saved brief with a new draft. |
| **Apply to your project** | `/fitting-room:apply` | `fitting-room apply` |  | ✅ | **Apply to my project** | Puts an approved design on its own git branch. |
|  |  |  | `what to apply` | ✅ | **Apply to my project** | Slash command: a design system or mock-up name. |
|  |  |  | `start NAME` | ✅ | **Apply to my project** | Terminal: open a branch. The app's apply job does this itself. |
|  |  |  | `continue` | ✅ |  | Terminal: keep working on the open branch. |
|  |  |  | `diff` | ✅ |  | Show what changed. |
|  |  |  | `merge` | ✅ | **Keep these changes** | Keep the changes. |
|  |  |  | `undo` | ✅ | **Undo all of it** | Delete the branch. |
|  |  |  |  | ✅ | **Revert it** | Board only: takes back the last change you kept, with a new commit. |
|  |  |  | `done` | ⬜ |  | Terminal: stop tracking the branch so you can merge it yourself. |
| **Show the board** | `/fitting-room:start-server` | `fitting-room start` |  | ⬜ |  | Starts the app in the background, or reports that it is running. |
|  |  |  | `--port N` | ⬜ |  | First port to try. Default 8890. |
| **Run board in foreground** |  | `fitting-room serve` |  | ⬜ |  | Runs the app and the Aside panel in this terminal. |
|  |  |  | `serve --allow GLOBS --ask GLOBS` | ⬜ |  | Which files the Aside panel may change, and which of those wait for your **Allow these edits** first. Else the project's `.fitting-room/aside.json` (`{"allow": [...], "ask": [...]}`, `"ask": []` asks about nothing), else a built-in list: screen files go straight through, code, Markdown and settings ask. |
|  |  |  | `--port N` | ⬜ |  | First port to try. Default 8890. |
|  |  |  | `--open` | ⬜ |  | Open it in the browser. |
| **Stop the board** | `/fitting-room:stop-server` | `fitting-room stop` |  | ⬜ |  | Stops this project's board. |
| **Next step** |  | `fitting-room status` |  | ✅ |  | Shows the stage and whose turn it is. |
| **Find the running app** |  | `fitting-room detect` |  | ⬜ |  | Lists web apps running from this project. |
| **What changed** |  | `fitting-room changed` |  | ✅ |  | Screens that changed since the last capture. |
| **Points and fixes** |  | `fitting-room claim` |  | ✅ |  | What Claude believes about the app's users and design, plus fixes and redesign marks. |
|  |  |  | `list` | ✅ |  | Show every point and your verdict. |
|  |  |  | `add` | ✅ | **Add** | Add a point. |
|  |  |  | `add --id ID` | ✅ | **Keep**; **Keep all N unchecked**; **Edit**; **Wrong**; **Not sure**; **No longer true**; **Still true**; **Reopen**; **All still true** | Update a point. |
|  |  |  | `--kind users\|design\|fix\|redesign` | ⬜ |  | With `add`: type of point. |
|  |  |  | `--text T` | ✅ | **Add**; **Edit** | With `add`: the point. |
|  |  |  | `--evidence E` | ⬜ |  | With `add`: what it comes from. |
|  |  |  | `--confidence high\|medium\|low` | ⬜ |  | With `add`: how sure. |
|  |  |  | `--question Q` | ⬜ |  | With `add`: something to ask you. |
|  |  |  | `--status S` | ✅ | **Keep**; **Wrong**; **Not sure**; **No longer true** | With `add`: unreviewed, kept, edited, wrong, unsure, struck, open or fixed. |
|  |  |  | `--check C` | ⬜ |  | With `add`: `screen:NAME:DEVICE` or `audit:METRIC:DEVICE`, for retesting a fix. |
|  |  |  | `rm ID` | ✅ | **Not wanted**; **Remove** | Delete a point. |
| **Read log** |  | `fitting-room readlog` |  | ✅ |  | What was read on each screen. |
|  |  |  | `list` | ✅ |  | Show the log. |
|  |  |  | `add --screen FILE --note TEXT` | ⬜ |  | Log a screen. Used by Claude. |
|  |  |  | `pending` | ⬜ |  | Screens that are new or changed and not yet read. |
| **Check your setup** |  | `fitting-room doctor` |  | ⬜ |  | Checks the tools Fitting Room needs. |
| **Version** |  | `fitting-room version` |  | ⬜ |  | Prints the version. |
| **Go through screens** |  |  |  | ✅ | **2 Design**; **Review**; **Previous**; **Next**; **Mark reviewed** | Each screen with its suggestions and faults, desktop or phone, light or dark. |
| **Draw or pin on a screenshot** |  |  |  | ✅ | **Pin**; **Draw**; **Box**; **Arrow**; **Save drawing** | Show exactly what should change. |
| **Ask for a change to a point** |  |  |  | ✅ | **Suggest a change** | On a design point. It becomes a redesign mark. |
| **Put designs away** |  |  |  | ✅ | **Archive**; **Restore** | Hides a design from the list without deleting it. |
| **Choose a design** |  |  |  | ✅ | **Build this design**; **More like this**; **Tweak this** | **Build this design** queues it in Aside. **More like this** starts Claude to build two variations; **Tweak this** builds one revised copy from your comment. |
| **Make a suggested change** |  |  |  | ✅ | **Make this change**; **Not wanted**; **Take back** | Queues a suggestion or fault in Aside. Keeping the result there marks it done. |
| **Aside panel** |  |  |  | ✅ | **Aside**; **Open queue**; **Open review**; **Discuss in Aside**; **Add to the queue**; **Send to Aside** | Discuss, queue edits and send them. |
|  |  |  | review a change | ✅ | **Keep**; **Undo**; **Edit and redo**; **Show changes** | Decide on what Claude changed. Nothing is final until you keep it. |
|  |  |  | reviewer comments | ✅ | **Fix reviewer comments** | Queues a fix on top of the change you have not kept yet. One undo takes back both. |
|  |  |  | files that ask first | ✅ | **Allow these edits** | Says yes to code, Markdown or settings files for one note. |
|  |  |  | past notes | ✅ | **History**; **Queue again**; **Trash** | Everything approved, denied, failed or cancelled. |
| **Design report** |  | `fitting-room brief --report` |  | ✅ | **Design Report**; **Download** | Points, what is still open, then finished work folded; downloadable as Markdown. |
| **Earlier versions of a screen** |  |  |  | ✅ | **History** (on a screen) | Page through how the screen looked in earlier captures. |
| **Notifications** |  |  |  | ✅ | the bell | What needs your attention, and the jobs that finished. Queued and rejected changes also show on the page. |
| **Usage** |  |  |  | ✅ | the bar at the bottom | Calls, turns, time, tokens and estimated cost of board jobs and Aside. |
| **Cancel a job** |  |  |  | ✅ | **Cancel** | Stops the running Claude job. The running job and the ones waiting are listed in the job bar, each with **Cancel**. |
