---
name: screen-layout
description: Lay out one screen the way people actually take it in and reach it - what is seen first, where each action sits for thumbs on a phone and for a pointer on a desktop, what is easy to reach and what is deliberately hard, what is shown and what is hidden, and how the screen leads a person to the next step without tricks. Load this BEFORE answering (and for any request to rearrange, mock up or fix the placement of controls on a screen, including mistaken taps between neighbouring buttons), even for a short chat question, whenever someone asks to lay out, design, redesign, rearrange or review a screen, page, form, dialog, toolbar or navigation, where a button or control should go, how big tap targets should be, what sits above the fold, or "make this easier to use" - even if they never mention layout.
---

# Screen layout

A screen is a conversation with a person who is busy. They arrive with a question, glance, and either find the next step or leave. This skill decides **what goes where and why**: the order things are seen, where each action sits so it is easy or hard to reach on purpose, what is hidden, and how the screen leads to one next step. Colours, fonts and corners are not decided here; those come from the design system (or the app's current look).

Start from `.fitting-room/learnings.md` if it exists (what this person has chosen before; see `design-learnings`) and `.fitting-room/intake.md` (the written spec of the product, audience, goal, device, style and what must never go wrong; load `fitting-room:design-intake` first if it is missing). Then start from `feature-ui` output when it exists: the actions on this screen and their tiers (1 always in view, 2 quiet, 3 one step away, 4 away and guarded, 5 removed). If it does not exist, build that list from what the screen does today, in a few lines, before placing anything.

## 1. One purpose, one primary
Write one sentence: **what this screen is for** and what a person decides or does here. Name the **one primary action**. If two things feel primary, the screen has two jobs: split it, or demote one. Everything else supports or gets out of the way.

## 2. How people take a screen in
Design for scanning, not reading. Findings to design against:
- People spend more than half their viewing time above the fold and about three quarters in the first two screenfuls (Nielsen Norman Group, 2018 eye tracking, 120 people). The first view must answer three questions: *where am I, what is this for, what can I do*.
- With plain text and no cues people read in an F: two lines across, then down the left edge. Put the point in the first lines and start lines with the information-carrying word. With clear headings, people scan the headings instead (a "layer cake"): make headings descriptive, so scanning them tells the story.
- Make one thing different: the item that differs from its neighbours is the one remembered (Von Restorff). Give that to the primary action and nothing else. A second loud thing halves both.
- First and last items in a row or list are remembered best (serial position): put the key actions at the ends of a bar, the least important in the middle.
- Things close together read as related (proximity); things in a box or band read as a group (common region). Use space and bands to group, before borders and labels. Put an action next to what it changes.
- Reading order, visual order and keyboard order must be the same.

## 3. Reach: where a hand or a pointer lands
Start from the device the confirmed users points name. If they work mostly on a laptop, design for the pointer and keyboard first and give the phone only a short note on what changes; if they are on phones, do the reverse. If no point names a device, say your assumption in one line.
### On a phone
- About half of people hold a phone in one hand and tap with that thumb (49% in Hoober's 2013 observation of 1,333 people; 36% cradle it, the rest use two hands). Grip changes during a session and between people, and Hoober himself now says not to assume one grip: treat any thumb map as a **starting heuristic, not a rule**.
- So: put frequent actions in the lower half and near the centre; put rare ones where the thumb must stretch, and **do not** put the only route to a core action in the top corner. Primary actions that finish a task (send, save, pay) go in a bottom bar or right after the content, within reach.
- A close button in a top corner is hard to reach; offer a close at the bottom of a sheet or card as well.
- Destructive or rarely wanted actions go away from where frequent taps land, with space around them and undo or a confirm. "Hard to reach" is a feature for these, never for the primary.
- Do not rely on one side: left-handed people (about a third of one-handed use) reach the other corner. Centre and bottom edges work for both hands.
- Navigation: for three to five top destinations use a bottom bar; longer lists belong in a full-screen menu opened from a reachable place.
- Gestures (swipe, long-press, pull) are shortcuts only. Every gesture needs a visible control as well.

### Touch target sizes
- WCAG 2.2 level AA: at least **24 by 24 CSS pixels**, or enough space around a smaller one that a 24 px circle on it touches no other target. The stricter enhanced criterion is **44 by 44 CSS pixels**.
- Platform guides are commonly cited as 44 pt on iOS and 48 dp on Android; use **44 to 48 px on phones** for anything frequent, and keep 8 px or more between targets. (These platform numbers are widely repeated; confirm them in Apple's and Google's current guides when it matters.)
- Make the primary larger than the rest; make the targets people stab at while moving (a list row, a checkbox) large and well spaced.

### On a desktop
- A pointer reaches big, near targets fastest (Fitts's law): put the primary right after the content it acts on, large enough to hit, and keep controls that are used together close, so the hand does not cross the screen between steps.
- Edges and corners are easy to hit with a pointer, so toolbars and persistent navigation live there; a rare action does not.
- In forms, the primary button follows the last field in reading order, aligned with the fields; the cancel sits beside it, quieter. Button order in dialogs: follow the platform your people already use (consistency beats an optimised dialog). The default button is the most common action, except when it is dangerous; then nothing is the default.
- Keyboard users need the same order: visible focus, no traps, shortcuts shown on the control they trigger.
- Do not hide anything essential behind hover. It does not exist on touch.

## 4. Place each action
For every action on the screen, in this table (use it as the layout spec; keep it short):

| Action | Tier | Phone: where and how big | Desktop: where and how big | Hidden how? |

Defaults:
- **Tier 1**: phone: bottom bar or directly after the content, full width or large; desktop: after the content it affects, largest button on the screen, one per view.
- **Tier 2**: next to what it affects, smaller, same colour family, no fill.
- **Tier 3**: one labelled control ("More", "Options", a row menu). It may sit in a hard-to-reach spot, since it is rare. The control is visible and says what is inside.
- **Tier 4**: spaced away from tier 1 and 2, inside the item's menu or a separate section; confirm only if it cannot be undone; prefer undo.
- **Tier 5**: not on the screen.

Give **numbers**, not adjectives, so a mock-up can be built without guessing: every target's size and the gap to its neighbour, the three type sizes (page title, section heading, body) and the smallest text, region widths or columns, the spacing between groups, and how sticky or fixed parts behave (what they cover, safe-area padding, the on-screen keyboard). Say what is visible in the first view without scrolling at 1440 by 900 and at 390 by 844, and what is not.

Frequent taps get the **whole row or card** as the target, not a small link in a header. Two or three navigation links stay visible; do not put them behind a menu. A block's own action (copy, edit, expand) sits where the thumb is, under or inside the block on a phone, not in its top corner. Controls revealed on hover or focus are fine as a speed-up only when the same control is also visible on touch and reachable by keyboard.

Order by what the person is doing now. In a side panel or detail view, the selected item and its actions come first; supporting context (a waiting list, history, related items) goes below. Keep the actions that finish the same task together in one place (on a phone, one bottom bar: add, save draft, submit) and guard the irreversible one with a confirmation, not by moving it far from its neighbours. Put the key facts a person checks while working (running total, what is over the limit, what is late) in one highlighted place at the top.

Lead with status. The header answers the job's main question at a glance: the object's name, progress (4 of 9 inspected, 3 open), and what needs attention as highlighted counts. Highlight what needs action; mute what is fine.

A disabled or locked action says why, in words beside it ("Scan first to unlock"), and what unlocks it; a greyed button with no reason looks broken. Keep the quieter actions (skip, report a problem) apart from the main pair, so a gloved or hurried tap cannot hit the wrong one.

On a single-purpose screen (a boarding pass, a receipt, a ticket), the one or two actions people come for, such as share or add to wallet, sit right beside the main object in the first screen without scrolling, and any alert goes at the very top. Extras and risky actions go below, lower in emphasis.

Keep the selected item's actions together: one labelled action area right beside or under its details, never in a footer and never mixed in with the data. On a long phone list, collapse finished items into sections at the top and open the current one with a clearly different background, so it is obvious where you are.

Design the screen that carries the requirements. When the brief lists many things to do, show the overview or list where most of them live, not a detail screen that drops the rest; give each requirement not on it one line saying where it lives.

Match the screen's job. On a checklist, daily routine or queue the job is to get through the items, so each row shows the name and one status, nothing more, and the header is the title, the date and the progress. Details and per-item actions (note, skip, edit, archive, delete) live one step in, behind a tap on the row itself, not as a menu button on every row; a row with a separate "⋯" beside it feels inconsistent when the row is already tappable. Pick one way to open an item and use it everywhere on the screen. Add no tips, banners or explanatory messages the job does not need.

Show a guard's warning where the person will see it before they commit (a late-cancellation fee beside the Cancel action), not only after they open a menu. Rare but real requirements (block time off, print, export) stay visible as quiet buttons in the toolbar; do not reduce them to a link in a header or a menu item. The requirement list is a checklist: every item gets a place or a stated reason it is hidden.

Show vs hide: one level of hiding, two at most. Mark what is hidden so it can be found (a label, a count, "3 more"). Never hide the only way to finish a task. Never place an important action only in a hover, gesture or long-press.

## 5. Lead the person, without tricks
People ask, in order: **What is this? Is it for me? What do I do? What happens next? Can I back out?** Make the screen answer them in that order:
- A heading that says what this is in the person's words; the evidence or detail they need to decide just below it.
- **One ask per view.** Secondary choices exist but are visibly secondary.
- Put reassurance where the worry is: next to a price, an upload, a permission, a delete (what it costs, who sees it, that it can be undone), not in a footer.
- Reduce effort at the ask: defaults filled in, fewer fields, accept sloppy input, show progress for anything longer than two steps (people finish what they have started, and push harder near the end).
- Give feedback within a blink and an ending that says it worked and what comes next.
- No dark patterns: no hidden or tiny cancel, no pre-ticked consent, no fake urgency or counters, no guilt wording on the decline button, no confusing double negatives. A screen that earns the tap beats one that tricks it; tricked users leave and tell others.

## 6. Output
1. The purpose line and the primary.
2. The placement table.
3. The layout in words, the main device first (from the users points), then the other: regions top to bottom, what each holds, what is hidden and how it is found.
4. States: empty, loading, error (including a failed copy, no JavaScript, an image that does not load), partly done, done. Say what the person sees and what they can do next in each.
4b. Confirmations: the safe choice is the filled default and says what stays ("Keep my order"); the risky one is quiet and says what happens ("Cancel order"). Name the count or item when the loss is large.
4c. How we will know it worked: two or three observable checks (time or taps to finish, wrong taps, abandoned at this screen).
5. If a mock-up is asked for, build it from this, with the design system's colours, fonts, corners and borders exactly. The mock-up must show the layout the table describes, with the real words of the app.

## Check before you finish
- First view answers: where am I, what is this, what can I do.
- Exactly one primary, visibly the strongest thing; no two competing.
- Every tier 1 action reachable in one tap or click; frequent ones in the easy-to-reach areas; core actions are not only in a top corner on a phone.
- No target under 24 px (aim 44 px on phone); at least 8 px apart.
- No destructive action beside a frequent one; the irreversible have confirm or undo.
- Nothing important is only on hover, a gesture or a long-press; every shortcut has a visible control (a hover-reveal is a speed-up only if touch and keyboard see the control too).
- Reading order equals visual order equals keyboard order.
- Hidden things are labelled and at most two levels deep.
- Works with either hand and with a keyboard.
- Every number a builder needs is there: sizes, gaps, type sizes, widths, sticky behaviour. The spec is specific rather than short; use the space you have.
- No tricks from the dark-pattern list.

## Look at what you made
A design you have not looked at is a guess. When you build a page or mock-up, render it (a headless browser screenshot at the device size) and read the picture before you hand it over. Look for: text that wraps mid-word, boxes whose content spills out of them, buttons or links in the wrong font, a grid cut off with no sign that more exists, large empty areas, a main action that is not where the person's eye or hand is, and a locked action with no reason beside it. Fix what you see and render again. When the person gave a screenshot or an earlier mock-up, put the old and new side by side in your head: say what was wrong with the old one in specific terms (point at the element) before you change it, and keep what worked.

## What to avoid
- Putting everything in the first screen because it is "all important".
- Rows of equal buttons; icons without labels for anything but the universal.
- Sticky bars that cover content or the keyboard; placing the primary under a footer that scrolls it away.
- Trusting the thumb map over the person: if your users are on desktop, or use tablets, or hold phones two-handed, say so and place accordingly.

## Sources this rests on
Nielsen Norman Group: F-shaped pattern (2006), layer-cake scanning (2019), scrolling and attention (2018), OK-Cancel order (2008), progressive disclosure (2006). W3C WCAG 2.2 success criteria 2.5.8 and 2.5.5 (target size). Hoober's phone-grip research as reported by Smashing Magazine (2016, 2020) and Addy Osmani (2020), including Hoober's later caution. Laws of UX: Fitts, Hick, Von Restorff, serial position, proximity, common region, Zeigarnik, goal-gradient, peak-end. These are heuristics drawn from studies of particular people and years; use them to ask better questions about your users, not as proof.
