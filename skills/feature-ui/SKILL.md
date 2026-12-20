---
name: feature-ui
description: Design a feature from the UI side before any screen is drawn - list every action a person might take, rank each one (always in view, quiet, one step away, deliberately hard to reach, or not needed at all), pick how each is surfaced (button, row menu, shortcut, default, step), compare two different structures, and hand the screens a clear action plan. Load this BEFORE answering (and for any request to decide what a feature's buttons, actions or options should be), even for a short chat question, whenever someone asks which actions, buttons, toggles or controls a feature, flow, form, settings page, checkout, ticket view or bulk action should have, which to show or hide, or how to design, redesign or rethink one - even if they never say "feature design".
---

# Feature UI

A feature is a set of actions in a sequence. Most weak interfaces are weak here, before any layout: every action got the same weight, so the one that matters is lost among nine that do not. This skill decides **which actions exist, how prominent each is, and how each is reached**. Screens come after, using `screen-layout`.

Work from the person, not from the old design. Read `.fitting-room/learnings.md` if it exists (what this person has chosen before; see `design-learnings`). Start from `.fitting-room/intake.md` (load `fitting-room:design-intake` first if it is missing or the request has changed): the audience, goal, device, style and what must never go wrong. Then read the app overview, the screens that exist, and the person's words. Do not stop to ask; `design-intake` already decides when asking is right.

## 0. If a screen already exists, judge it first
Look at the actual screenshot or page, not a description of it. List what is wrong and what works, each pointing at a specific element ("the Period panel's To field spills out of its card", "the day columns hide entries behind '7 more'"). Keep what works. This is the understanding the redesign stands on; a redesign that cannot say what was wrong with the old screen will repeat it.

## 1. The situation (4 lines, no more)
- **Who**, in the situation they are in (hurried, one hand, first time, expert, interrupted).
- **The job**, as "When ___, I want to ___, so I can ___".
- **How often**: every visit, weekly, once. Frequency decides how much the interface may ask of them.
- **What finished looks like**: the one visible result that tells them it worked.

## 2. List every action, then rank it
Write every action a person might take in this feature, including the ones people forget: prepare, do the job, check, undo or correct, finish, leave halfway and return, recover from a mistake, rare admin, get help, and anything destructive. Table, one row each:

| Action | How often (every time / often / sometimes / rare) | Needed to finish? | Cost of a mistake (none / fixable / permanent) |

If the brief says people click the wrong thing, find the **cause** before ranking: same-size neighbours, a risky action next to a frequent one, a target that is too small, a label that does not say what happens. Fix the cause (move, separate, resize, rename, add undo), not the symptom.

Then give each a **tier**. The tier is set by frequency and by whether it finishes the job; the cost of a mistake sets how *far away and how guarded* it is, not whether it exists.

| Tier | What belongs here | Rule |
|---|---|---|
| **1 Always in view** | The action that finishes the job, and what is needed on nearly every visit | At most one primary per screen. Largest, clearest, easiest to reach. |
| **2 In view, quiet** | Frequent but not the goal: undo, edit, cancel, switch view | Visible, smaller, no competing colour |
| **3 One step away** | Sometimes-needed and setup: filters, sort, options, bulk, export | Behind a labelled control ("More", "Options", a row menu). One level, two at most. |
| **4 Away and guarded** | Destructive or permanent, or rare and risky | Separate from frequent actions, never beside the primary; prefer undo over a confirm dialog when it can be undone; confirm only when it cannot |
| **5 Not needed** | Does not help finish the job, duplicates another, or the system can decide | Remove it. Ask of each action: can this happen by default, or be inferred? Complexity does not vanish, it moves; decide who carries it. |

**Reach.** On a touch device each action also gets a reach class, using the rules in `screen-layout` section 3: *easy* (lower half and centre, used one-handed), *stretch* (top corners, far edges, fine for rare actions) or *away* (deliberately separated). Tier 1 is always easy. Never leave a tier 1 or 2 action in the stretch zone, and never put a guarded action in the easy zone beside a frequent one. On a desktop, say instead which action sits next to the thing it changes.

**Guard in proportion to the loss.** Nothing to lose: no guard. Fixable: act at once and show an undo for about 10 seconds. Permanent or large (delete for good, remove access, bulk actions): a confirmation that names what will happen and how many items, the safe choice as the filled default, and where possible a recovery window ("kept 30 days") instead of a bare warning. Say which level each tier 4 action gets.

Check the totals: more than about five visible choices at a decision point slows people down (Hick's law). If tier 1 and 2 together exceed that, push some down or group them.

## 3. How each action is reached
For every action pick the way it appears. Use the lightest way that fits its tier and the device:

- **Primary button** in the flow, next to what it affects (tier 1)
- **Inline link or icon with a label** beside the item (tier 2)
- **Row or card menu** ("..." with a text label for screen readers) for per-item actions (tier 3)
- **Toolbar or "Options" panel** for actions on the whole view (tier 3)
- **Bulk bar** that appears only after items are selected (tier 3, discloses itself)
- **Context menu, long-press, swipe, keyboard shortcut, command palette**: fast paths for people who repeat the action. Never the only way: every one needs a visible button or menu equivalent.
- **Progressive reveal**: an action that appears only after the step that makes it possible
- **A default or automatic behaviour** that removes the action altogether
- **Settings or admin area** for set-once choices
- **Hidden by role or state** when it does not apply to this person now (but say why when it is merely unavailable, do not just vanish it)

Write the chosen way next to each action. Name what a person sees *and* how they would find an action that is hidden (a label, a count, a hint).

## 4. The flow
- Count steps and taps for the main job, today (if it exists) and proposed. The proposed count must not be higher unless you say why.
- At each step: how many choices are in front of them, what tells them it worked (feedback inside about 0.4 seconds), where they see progress on anything longer than two steps, and what the last screen says (a clear ending and the next step; people judge a flow by its peak and its end).
- List the states each step has: empty, loading, error, done, partly done and returned to. An empty state names the next action.
- Prefer undo to "are you sure?". Prefer a default to a question. Prefer forgiving input (accept the formats people actually type) to a strict form.
- Follow what the person already knows from other apps (Jakob's law) unless you have a clear reason not to, and say the reason.

## 5. Two different structures, then choose
Write **two** genuinely different ways to build the feature, not two variants of the same one. The rejected option must be one a sensible designer would ship in some situation; if you cannot make it believable, you have the wrong second option, so change what differs (the model of the feature, not the position of a button). For example: everything on one screen with inline editing, versus a short step-by-step; a command-first flow versus a menu-first one; do-it-now versus draft-then-send. For each: the steps, tier 1 and 2 actions, what is hidden, build cost (small, medium, large), and what could go wrong. Then **recommend one and say why in two sentences**, using the situation in section 1. If the best answer is plainly one design, say so and name the alternative you rejected and why.

## 6. Write it up
Save as `.fitting-room/features/<slug>.md` when the command asks for a file; the first line is `# <Feature name>`. Keep it under about 120 lines, in this order:
1. **Who and when** (section 1)
2. **Actions** (the table with tier and how each is reached)
3. **Flow** (steps with tap counts, states)
4. **Option A / Option B** and the recommendation
5. **Build notes**: sizes of targets and the spacing between them, what is remembered and for how long (a typed code, a selection, a draft), roles and labels for assistive tech and the focus order, the failure states (what the person sees if the request fails or is partly done), and the exact words of the key buttons and messages.
6. **How we will know it worked**: two or three things that can be observed (taps or time to finish, wrong-click rate, support questions, how many people use the hidden action).
7. **For the screens**: each screen the feature needs, with the tier 1, 2 and 3 actions it carries, and which actions are hidden. This is what `screen-layout` starts from.

## Check before you finish
- Exactly one tier 1 primary on each screen, and the name of that action says what it does ("Send reminder", not "Submit").
- Every action has a tier and a way to be reached; nothing is in tier 5 by accident of being forgotten.
- No destructive action sits beside a frequent one; every irreversible one has undo or a confirm.
- Anything a fast path reaches also has a visible way.
- The proposal's step count is not higher than today's, or says why.
- You wrote two options, and the recommendation points back to who and when.
- Every tier 1 and 2 action has a reach class on touch, and every tier 4 action has a guard level.
- The spec is detailed enough to build without guessing: be specific rather than short. Use the space you have.
- You invented no feature the person did not ask for; extra ideas go in one "Not now" line.

## What to avoid
- All actions as equal buttons in a row.
- Hiding the one action people came for in a menu, or putting a rare one in the most prominent place because the team built it last.
- A confirm dialog on every action (people stop reading them).
- Gesture-only or hover-only actions.
- Counting "can do" as "should show".

## Sources this rests on
Nielsen Norman Group, progressive disclosure (defer rare features to a secondary level; more than two levels is rarely usable). Laws of UX: Hick's law (choices slow decisions), Miller's law (chunk), Jakob's law (familiar patterns), Tesler's law (complexity moves, it does not vanish), Doherty threshold (feedback under 400 ms), Peak-end rule. They are heuristics, not rules; weigh them against what you know of these users.
