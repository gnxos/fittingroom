# Fitting Room

A Claude Code plugin that starts a local board for reviewing and redesigning a web app.

## Install

In Claude Code:

    /plugin marketplace add gnxos/fittingroom
    /plugin install fitting-room@fittingroom

Needs Go 1.24 or newer (the wrapper `bin/fitting-room` builds the binary on first use and downloads its one dependency), git, Google Chrome and the `claude` CLI.

## Use

Every command, option and board button: [COMMANDS.md](COMMANDS.md).

Run one command in your project's folder, with your app running on test data:

    /fitting-room:fitting-room

It works out where the project is and does the next step: capture the app (pages plus the screens reached by clicking), write the reading of its users and design, and tell you what to check on the board. Run it again after you have checked the points, and it continues (reworking what you marked wrong or not sure). The board shows a **Next** banner with the same answer, so you never need to remember the order. It stops, and tells you why, if the app is not running, if several apps are running, or if the pages show personal data.

The steps are also available one at a time: `/fitting-room:capture-app`, `/fitting-room:start-server` and `/fitting-room:stop-server`.

### Work from the board
After the first command, the board is where you work. It has two steps and a side panel:

1. **Understand.** **Capture the app** takes the screenshots, audits the app and writes down what it is for, who uses it, its features and flows, and what it could not tell. Check each point about your users and design here; after the app changes, **All still true** confirms the old points in one press. **Design Report** shows it all and downloads it as Markdown.
2. **Design.** Two tabs. **Design system** holds one look for the whole app, with up to three suggested for yours from the points you confirmed (or why none fits): **Preview** shows it on your screens without changing your files. **Browse more themes** opens Hallmark's sample page for each of its themes, once that style is installed, with a search box and **Close themes**. **Screens** holds your screens, each with two tabs:
   - **Review:** the screen on desktop or phone, light or dark, with its suggestions and faults. **Suggest improvements for all screens** fills them in. **Make this change** queues one in Aside; after you press Send there and Keep the result, it is marked done. Click a picture to draw on it (pin, pen, box, arrow). **Mark reviewed** moves you on. **Mark complete**, under Ask for a change, says you are happy with the look: once every screen is complete, the Screens tab gets a check. A new fault reopens a completed screen, a new suggestion does not. On a phone it starts with the phone pictures.
   - **Redesign:** say what to change, the whole screen or a part you mark, in your own words, from today's screen or a blank page. The form is folded once a screen has designs. **Redesign this screen** builds it in the style you pick (or compares all). **Build this design** queues your choice in Aside, and **Archive** puts a design away without deleting it. The tab is not shown for App-wide, which has no picture.

The **Aside** side panel is where you say what you want in your own words, queue edits, and keep or undo each change.

The board says what is waiting for you on the page: how many action items sit in the Aside queue, or that the reviewer rejected a change, with a button that opens the right tab. The bell lists the other notices, each with a button that goes there, and the jobs that finished.

When you click a button that needs Claude, the board starts Claude Code on your machine with your own login, shows what it is doing and what the run cost, and has a **Cancel** button. One job runs at a time; others you start wait their turn, listed in the job bar, where you can cancel any of them. Restarting the board drops the ones waiting. A job may write only inside `.fitting-room/`, and may run only the `fitting-room` command; applying a look is the one job that may edit your project, and it needs your confirmation first. Set `FITTING_ROOM_CLAUDE` to use a different `claude` command.

### Capture your app

With your app running locally, run `/fitting-room:capture-app`. Fitting Room finds the app by looking for a web server started from your project's folder, so you don't need to give an address, and finds its pages by following the app's own links. You can still name them: `/fitting-room:capture-app http://localhost:3000 / /settings`. Claude takes desktop and phone screenshots in light and dark plus a design audit, and the board shows them in its **Design** step.

Capture works on this machine or your network (`localhost`, `*.test`, `*.local`, private addresses; http or https). Other addresses need `--allow-remote`, meant for a deployed site you own.

### Personal data

Before taking any screenshot, capture checks each page for real-looking personal data (email addresses, phone numbers, payment card numbers, social security numbers, bank account numbers, including form fields). If it finds some it stops, takes nothing, and tells you which pages and what kind, with values masked. Switch the app to sample data and capture again, or, if capturing with the data is fine, add `--allow-user-data`, or press **Capture with personal data** on the board, which asks you first. Example addresses such as `test@example.com` count as sample data. It cannot recognise names or street addresses.

### Read the app

`/fitting-room:capture-app` also writes the reading: Claude writes down who it thinks uses your app and what its design is, as claims with the evidence and a confidence level, and never interrupts you with questions: where it cannot tell, it writes its best guess as a low-confidence assumption (a thin app gets a few short assumptions from the README and code). The board's **Understand** step shows each point, grouped in sections you can fold, with **Keep**, **Edit**, **Wrong**, **Not sure** and **No longer true** (keeps it on record as no longer true). Design points are about feel and what works, never fonts or colours (the audit lists those, and they are easy to change). Only points you keep or edit count as facts for later stages, and each remembers the git commit it was confirmed at: when the app changes, the board says so and you press **Still true** on the ones that hold. Run the command again after correcting and Claude reworks only the points you marked wrong or unsure.

## Safety
The server listens on 127.0.0.1 only and refuses any request whose Host or Origin is not its own address. It sends nothing off your machine.

## Develop

    go vet ./... && go test ./...
    bin/fitting-room doctor
    bin/fitting-room start --project .   # shows or starts the board
    bin/fitting-room stop --project .

## Fixes
`fitting-room recheck` and Claude list the faults to fix. Each shows on its screen in the **Design** step on its **Review** tab; nothing is queued until you press **Make this change**. `fitting-room recheck` adds a fix for every fault the capture measured (a screen that could not be reached, console errors, sideways scrolling or buttons under 44px on a phone, missing focus outlines, no favicon, broken images, text with too little contrast, controls with no accessible name, text under 11px, skipped heading levels, a control that animates every property, spaced-out capital labels, middle-dot text strings, a page that does not clip sideways overflow, colours and fonts written straight into rules instead of tokens, grids without `minmax(0, 1fr)`, motion with no reduced-motion rule, one italic word in a heading, a card inside a card, text with no container cap, a hero sized in `vh`, wrapping button labels, text painted under another box, and many more rules from Hallmark's checklist (every check names its Hallmark gate in `recheck.GateOf`), and signs of a generic look such as only stock fonts, a purple-to-blue gradient, uniform rounding or filler copy) and Claude adds faults it saw itself. After you repair them, run `/fitting-room:capture-app`: it captures again, marks the fixes that now pass as fixed, and reopens any that came back.

The reading is documentation, not an exam: Claude does not interrupt with questions. It writes its best guesses as low-confidence assumptions, and you mark the ones that turn out wrong **No longer true** (or Edit them), whenever you know more.

## Styles: pick the look you want
Fitting Room keeps a small shelf of third-party design skills ("styles"). `fitting-room styles list` shows them; `styles add NAME` installs one into `.fitting-room/styles/` in your project's data folder, pinned to one exact commit (nothing changes in your own project or your Claude settings); `styles rm NAME` removes it.
- **Use the one you know:** `/fitting-room:design screen home taste-skill` builds the mock-up in that style, installing it first if needed.
- **No style named:** it uses `hallmark`.
- **Compare (optional):** say "compare" (or name several) and it builds one mock-up per style, every style on the shelf if you name none. The board shows them side by side, labelled by style, and **Build this design** records your pick and queues it in Aside; you press Send there.
- **Side by side:** a screen's **Redesign** tab shows every design in a grid; switch **View** to Phone to see the 390px layout, or open any design full size.
- **More and tweaks:** under each design, **More like this** starts Claude to build two new variations of that style (`home--taste-skill-v2`, `-v3`), and **Tweak this** builds one revised copy from what you write in **What should change or stay?** (the comment is optional for More like this). The original is kept. Each click is a Claude run on your account; if another job is running, it waits in line.
- **Apply:** `/fitting-room:apply` puts the chosen mock-up into your project on a branch.

On the shelf: hallmark (graphic, distinctive; the default), frontend-design (refined, editorial), taste-skill (clean, bold, illustrative), ui-ux-pro-max (neo-brutalist), anti-ui-slop (playful) and impeccable (director-led craft). Their licences are theirs; read each skill's own LICENSE before relying on its output commercially.

## Design: marks, systems, mock-ups, records
- **Fix it:** **Make this change** on a fix puts it in the Aside queue, where you send it and keep or undo the change. `/fitting-room:design-slop --fix` repairs the visual design fixes on its own git branch after you say yes, with no board needed.
- **Generic-look checks:** `/fitting-room:design-slop` and the recheck look for signs of a machine-made design. `fitting-room design-slop --base URL /page` checks any proposed page (add `--scope app` for a dense tool screen, which is exempt from the word budget, the 1920px container cap and the 1280 x 800 fold; add `--stamp` to require Hallmark's stamp as the first line of the CSS) (every mock-up must print `clean` before it is shown).
- **Review in chat:** `/fitting-room:review` checks the wording on changed screens, lists every open fault and suggestion in Claude Code, you pick by number, and they are made in the same session.
- **Automatic suggestions:** `/fitting-room:design` looks at every screen and region (sidebar, header, panels, pages) and adds every "Suggestion:" redesign it can back with a concrete problem, each aimed at easier to reach, easier to read or nicer to look at, with mock-ups for the top three that pass the design-slop gate. It also checks the wording on every screen, completed ones too, and adds "Suggestion: wording" items with the old and new words.
- **Pins:** click a screenshot on the board to draw on it or pin exactly what should change. The pin is saved as a redesign mark with its position (`screen: FILE @ X,Y`, in percent) and shows on that screenshot, so Claude can look at the right spot.
- **Put it in your project:** `/fitting-room:apply` is the only command that edits your project. It makes a branch `fitting-room/NAME` from your current branch (and refuses if you have uncommitted changes), applies only what you approved, and commits there. The board shows the branch and its diff. You merge it yourself (`git switch BASE && git merge BRANCH`, then `fitting-room apply done`) or drop it with `fitting-room apply undo`. Fitting Room never pushes or merges.
- **Suggest a change:** on a design point, marks it; the marks, with your note, feed the brief Claude reads before designing (drafted automatically into `.fitting-room/brief.md`; `/fitting-room:brief` writes a tidier one). `fitting-room brief --report` prints the Design Report instead.
- **Design systems:** `fitting-room design list` shows four (warm-paper, quiet-ink, bold-blocks, printout). `design preview NAME --base URL` captures your own app with that look injected into the browser tab only (nothing in your project changes) and the board shows it on the **Design system** tab beside the current screens. `design apply NAME` records your choice and prints the `:root{}` tokens. `/fitting-room:design system` runs the whole thing; Claude maps the system's tokens to your CSS variables in `.fitting-room/tokenmap.json`.
- **Features and screens:** `/fitting-room:design feature` writes a note with today's steps, pain points and proposals to `.fitting-room/features/`; `/fitting-room:design screen` writes mock-ups to `.fitting-room/mockups/`. The board shows designs on each screen's **Redesign** tab and feature notes under **Flow reviews**, and serves mock-ups with a policy that blocks scripts and anything from the network. It also shows how you reach each screen, from `flow.json`.
- **Keeping it going:** each new capture first keeps the old one as a dated snapshot (the last 5). `fitting-room changed` shows screens that changed, appeared or went, and **History** on a screen pages through how it looked before. The board's Design Report page holds the confirmed points, fixes and decisions, and downloads as Markdown. A capture is skipped when no file changed since the last one (`--force` takes it anyway).
