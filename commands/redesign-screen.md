---
description: Redesign the look of one screen as mock-ups you can see on the board
argument-hint: "[screen name, or leave empty to use the screens you marked]"
---

The screen: $ARGUMENTS

If I named none, use the open "redesign" marks (`fitting-room claim list --project .`, kind `redesign`, evidence `screen: <file>`, or `screen: <file> @ X,Y` for a pin the user dropped on the screenshot: X and Y are percent from the left and top, so look at that spot in the image and treat the note as being about that element).

Run `fitting-room ...` from my project folder. You only write inside `.fitting-room/`; never change my project.

0. **New page or whole redesign?** If I asked for a brand-new page or site, or to redesign the whole look of a screen rather than change what is on it, build it with Hallmark, which Fitting Room installs with it. Invoke the `hallmark` skill (Skill tool) and answer its questions yourself so it does not stop: audience, use and tone from my confirmed points (`fitting-room claim list --project .`), the real words and screens from my app as material, then say "go ahead". Rules while it runs: build in a scratch folder `.fitting-room/hallmark/<name>/`, never in my project; never run `scripts/imagegen.mjs` or any script that sends content to an outside service, and fetch no photos (use empty stand-ins); the `.fitting-room/mockups/<name>.html` you finish with must be one self-contained file, so inline its tokens and base CSS into one `<style>`, with no scripts, no external requests and no images except inline SVG. Then carry on at step 3. For changes to a screen of my existing app, skip this step and carry on below.
1. Read the brief (`fitting-room brief --project .`), the chosen design system (`fitting-room design list` shows `[chosen]`), the screenshot of the screen on desktop and phone, and my note on the mark.
2. Write one or two mock-ups as single self-contained files `.fitting-room/mockups/<name>.html` (lower-case words and dashes). Rules for a mock-up: plain HTML and inline `<style>` only; no scripts, no external fonts, images or links (the board blocks them), real words from my app instead of filler, the design system's tokens (`fitting-room design list`), and a layout for a 390px phone as well as a wide screen.
3. **Anti-slop gate.** Start the board (`fitting-room start --project .`) and run `fitting-room antislop --scope app --base <board address> /mockups/<name>.html` for each mock-up. If it lists issues, fix them and run it again. Show only mock-ups that print `clean`.
4. Tell me the board address; the mock-ups are under "Screen mock-ups". For each, say in two lines what changed from today and why, and which one you would pick. When I choose one, mark the redesign done with `fitting-room claim add --project . --id ID --status done`. Do not ask me questions.
