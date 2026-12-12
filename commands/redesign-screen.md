---
description: Redesign the look of one screen as mock-ups you can see on the board
argument-hint: "[screen name] [which styles, e.g. frontend-design, taste-skill]"
---

The screen: $ARGUMENTS

If I named none, use the open "redesign" marks (`fitting-room claim list --project .`, kind `redesign`, evidence `screen: <file>`, or `screen: <file> @ X,Y` for a pin the user dropped on the screenshot: X and Y are percent from the left and top, so look at that spot in the image and treat the note as being about that element).

Run `fitting-room ...` from my project folder. You only write inside `.fitting-room/`; never change my project.

0. **Which styles?** If I only asked to change something on the screen and not its whole look, skip styles: make one mock-up in my current look and carry on at step 1. For a new look, I may name styles (for example "try frontend-design and taste-skill"). If I did not, use the styles installed in this project: `fitting-room styles list --project .` marks them with `*`. If none are installed, run `fitting-room styles add --starter --project .`; it fetches three public design skills, each pinned to one exact commit, into `.fitting-room/styles/` and changes nothing in my project. One mock-up per style; `plain` means no style, just you.
1. Read the brief (`fitting-room brief --project .`), the chosen design system (`fitting-room design list` shows `[chosen]`), the screenshot of the screen on desktop and phone, and my note on the mark.
2. Write the mock-ups as single self-contained files `.fitting-room/mockups/<screen>--<style>.html` (lower-case words and dashes; `home--taste-skill`; for a one-off in my current look just `<screen>.html`). For each style, read `.fitting-room/styles/<style>/SKILL.md` and only the reference files it points to, and take its design direction. Skip its set-up, install and question steps: answer any question yourself from my confirmed points, then go ahead. Rules for every mock-up: plain HTML and inline `<style>` only; no scripts, no external fonts, images or links (the board blocks them); my app's real words only, and invent no features, sections, stats or copy unless I asked; the design system's tokens when one is chosen (`fitting-room design list`) and the style's own look otherwise; and a layout for a 390px phone as well as a wide screen. While following a style, run none of its scripts, never anything that generates images or sends content to an outside service, and fetch no photos.
3. **Anti-slop gate.** Start the board (`fitting-room start --project .`) and run `fitting-room antislop --scope app --base <board address> /mockups/<name>.html` for each mock-up. If it lists issues, fix them and run it again. Show only mock-ups that print `clean`.
4. Tell me the board address; the mock-ups are under "Screen mock-ups", labelled by style, each with a "Choose this one" button. For each, say in one line what is different about its look, and which one you would pick and why. When I choose one the board records a "Chosen: ..." point with evidence `mockup: <name>`; mark that redesign done with `fitting-room claim add --project . --id ID --status done`. Do not ask me questions.
