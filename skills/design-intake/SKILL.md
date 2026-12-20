---
name: design-intake
description: Work out who a design is for and what it must achieve before any feature or screen is designed - the audience and what they prefer, the goal the feature serves, the device and situation, the style the app already has, what must never go wrong, and what already exists - from what the project already knows, and write it down as a short, checkable brief with every guess marked. Asks the person only when they are steering in chat; on the board it never stops to ask. Load this FIRST, before feature-ui or screen-layout, whenever someone asks to design, redesign, add or rethink a feature, flow or screen, or gives a bare idea ("an app for X", "a screen that does Y"), or says what they want in a sentence or two - even if they never say "requirements".
---

# Design intake

A design is only as good as the guess about the person it is for. Most weak designs answer the wrong question well. This skill makes that guess **explicit and cheap to correct**, so the design that follows is built for a real person with a real goal, and nobody has to be interviewed to get there.

The rule: **work it out yourself, write it down, let the person correct it if they want.** Never block a design on a question the project can answer. Never ask during a board job: nobody is there to answer, and waiting makes the whole run stall.

## 1. Read before you write (no questions)
Use what exists, in this order, and stop when the picture is clear:
- the person's own words: `.fitting-room/intent.md`, the screen notes in `.fitting-room/review.json`, any `.fitting-room/steer.md`, and the request itself. **Their words are authoritative; never override them.**
- the confirmed points about users and design (`fitting-room claim list --project .`; only kept or edited points are facts), the brief (`fitting-room brief --project .`) and the app overview (`.fitting-room/overview.json`).
- the screens and the look already in use (`fitting-room design list`, the screenshots), and the README.

## 2. Write `.fitting-room/intake.md` (under 250 words)
This is the written spec of the app or platform being designed. Every design skill reads it first. Seven short lines, each ending in how sure you are (**known** from the project or the person's words, **assumed** a guess):
0. **The product**: what the app or platform is, what it offers, and who runs it, in one sentence.
1. **Audience**: who, in a sentence, and what they prefer (fast and plain or rich and browsable; expert or first-time).
2. **Goal**: what this feature gives them, and the one thing they must get done.
3. **Device and situation**: laptop or phone, one hand or two, in a hurry or at leisure, outdoors, at night.
4. **Style**: the feel the app already has and what to keep.
5. **Must never go wrong**: the costly mistake (wrong money, lost data, a message sent, a safety slip).
6. **Already exists / constraints**: what is built, what must stay.

A guess is fine if it is labelled. A silent guess is the failure. When the request is only an idea, this file **is** the requirements work: infer the missing requirements here and list them, so `feature-ui` designs for them.

## 3. When to ask
Ask only if both are true: you are in a **chat** with the person, and they are **steering** (they said to ask, to check with them, or the request is too thin to guess the goal and the audience at all). Then ask **once**, in one message, in plain words:
- only about the lines marked *assumed* that would change the design, at most five questions;
- each with your best guess as the default ("Who uses it: probably a receptionist on a laptop, always on the phone - right?"), so "defaults" or "yes" is a full answer;
- and invite them to add anything else in their own words, as much as they like.
Put their reply into `intake.md` as **known** and carry on. If they do not answer, carry on with your guesses; do not wait.

## 4. Hand over
Say in two lines what you decided and what you assumed. `feature-ui` and `screen-layout` (and so every design job) start from `intake.md`: the audience sets the device and tone, the goal picks the one primary action, "must never go wrong" sets which actions are guarded.

## Checklist
- Every line says known or assumed.
- No line contradicts the person's own words.
- The goal is one thing, not a list.
- A board job asked nothing and finished.
