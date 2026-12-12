---
description: Choose a design system, see it on your own app, and apply it
argument-hint: "[system name: warm-paper | quiet-ink | bold-blocks]"
---

What I typed (a system name, an address, flags): $ARGUMENTS

Run `fitting-room ...` from my project folder.

## 1. See the choices
Run `fitting-room design list`. Tell me the three systems in one line each. If I named one, use it. If not, pick the one that fits the confirmed design points in `.fitting-room/brief.md` best and say why in one sentence. Do not ask me.

## 2. Map the app's variables (once)
Read my project's CSS. If it keeps its colours, radius and fonts in CSS variables, write `.fitting-room/tokenmap.json` mapping each token to the variable that holds it, for example `{"bg":"--background","text":"--ink","accent":"--brand","radius":"--radius","font-body":"--font"}`. Tokens: bg, surface, text, muted, line, accent, on-accent, radius, border, font-display, font-body. Leave out any token you cannot match. If the project has no variables, skip this; the preview then sets only the page background, text colour and fonts.

## 3. Preview on my own site
Find the running app as `fitting-room:capture-app` does (`fitting-room detect --project .`), then run `fitting-room design preview NAME --base ADDRESS` (add `--flow .fitting-room/flow.json` if that file exists; pass `--allow-user-data` or `--allow-remote` only if I typed them). It captures my app with the new look injected into the browser tab only; nothing in my project changes. The board shows "Design systems" with the current screen and the preview side by side.

## 4. Apply (only when I say so)
When I say to apply it, run `fitting-room design apply NAME`; it records my choice in `.fitting-room/design.json` and prints the `:root{}` block. Then edit my project's tokens to match (and add the font links the system needs), run the tests, ask me to restart the app if needed, and load `fitting-room:recheck` and `fitting-room:antislop`.

## Rules
- Previewing never changes my project. Applying changes it only after I say apply.
- Never start or restart my app. Never add `--allow-user-data` or `--allow-remote` unless I typed it.
