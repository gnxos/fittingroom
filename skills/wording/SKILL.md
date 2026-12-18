---
name: wording
description: Write or fix any text a person reads in the Fitting Room board, its dialogs, notices, empty states, labels, error messages and next-step lines. Use it whenever you add, change or review user-facing words in the board, even for one short label, and whenever a wording suggestion is made.
---

# Wording for the Fitting Room board

The reader is a busy person who built an app and is checking what a tool understood. They should know what is on the page, what to press, and what happens next, without reading twice. These rules come from 68 choices the owner made between versions of the same text. Where a rule has a reason, the reason is what to apply to cases the examples don't cover.

For general clarity (specific over vague, active over passive, no jargon) read `clarify.md` in the impeccable style folder. For stock phrases that make writing sound machine-made, read the humanizer list. This file only adds what is particular to this board.

## Start from the person, never from the old text

The old sentence is a trap. If you read it first, you will only polish it, and its structure stays. This is a website, not a book: people glance, they do not read paragraphs. So work in this order:

1. **Write down the situation in one line, without looking at the old text:** who is here, what they just did or are about to do, and what they need to know to go on. ("They pressed Delete on a branch. They need to know what goes, and that their main branch is safe.")
2. **List the facts that must survive** (what happens, what is safe, what is the next action). Take them from the old text, as a list, then put the old text away.
3. **Write the new text from the situation and the list.** Change the whole sentence, the order and the shape if that serves the person. Lead with what they should do or what will happen, not with background. A label, a button or a short heading often beats a sentence. Cut anything they could work out themselves.
4. **Compare with the old text last.** Check that every fact is still there. If your version reads like the old one with words swapped, you polished it: start again from step 1.

If a next step is missing from the facts but the person would need it ("then reload", "run this command"), add it and say you added it, so the owner can check it is true.

Aim for a first line a person gets in two seconds. Put the action or the outcome first, the reason second, the reassurance last.

## The way people speak

Write the way a person would say it to someone standing next to them. Short, common words. Fragments are fine, sometimes better: "No screens yet." beats "There are currently no screens available." Too much grammar makes a sentence heavy; too little makes it unclear. Keep the grammar the ear needs and drop the rest.

Work in two passes, because they pull in opposite directions:

1. **Give it substance (the marketing pass).** Make sure the text says what the person gains or needs: the result, the reason, the next step. Specific beats vague.
2. **Clean it (the humanizer pass).** Cut what the person does not need, swap stiff words for plain ones, remove stock phrases. Stop when one more cut would lose a fact.

The target is the right amount: enough to engage and to answer "what is this and what do I do?", not so much that it takes a second read. If you are unsure, the shorter version that keeps every fact wins on a screen. Choose words a tired person understands at once. Never use two words where one works.

## What to write

1. **Say what the page offers, not only what the buttons do.** An intro answers "what can I do here?" first. Weak: "Shows the saved reports." Good: "Every report you have saved, newest first. Open one to see what changed."
2. **Name the control exactly, in bold inside sentences.** (A button's own label is plain text, with no bold marks.) Use the label the person sees. "Press **Capture the app**", "Go to **1 Understand**", "**Keep**, **Edit** or **Wrong**". Never "the button" or "step 1".
3. **Say the reason in a few words.** "Your settings have changed, so these results may not be current." beats "Your points changed." The person learns why, and what to do about it.
4. **An empty state says what to do, in the fewest words.** "Nothing saved yet. Go to **Reports** and press **Create report**." Pages that sell a result may add one line about what they will get.
5. **Reassure about safety in its own sentence, once.** "It goes on a separate branch, so you can undo it. Nothing is merged or pushed." Do not repeat it in every dialog.
6. **Tone follows the place.** Pop-ups and confirmations are plain and short, because the person is deciding. Pages, headings and empty states can be warmer: "Your app", "Want something different?", "Hallmark brings more themes."
7. **Use "Claude" sparingly.** Name it only where the sentence needs a subject ("Claude never changes a point you've confirmed", "answer Claude's questions"). Where the sentence works without it, drop it: "Estimated cost", "Working on: task", "Saved. It's used when you design this screen." Never write "your agent". The name will later be replaced by whichever agent runs the tool, so keep it as a single word that can be swapped.
8. **Keep one word for one thing.** The same action has the same name on every screen, and the same sentence is used when it appears in two places.
9. **Put the thing the person is looking at first.** "Each theme is shown on a made-up product", not "Look at these samples and judge them". Then say what to do with it.
10. **Write one finished sentence.** The code that fills in numbers handles singular and plural. Do not write `{point|points}` or `(s)`; write the sentence for the general case and say in your note that a count is involved.

## What to avoid

- A colon or a bracket doing the work of a sentence: "since: the next reading…", "(on a separate branch)". Write a sentence.
- Stiff passive or office words: "predate", "the following", "in order to". Say it plainly.
- Hype in pop-ups: "unlocks", "supercharge", "Ready to try X for real?".
- Telling the person not to worry. Say what is true instead.
- Em dashes, "just", "simply", "easy", and lists of three adjectives.
- Real people's names or emails in any text.

## Examples (old, then chosen)

- "Claude is still working; wait for it to finish" → "Still working. Try again when it finishes."
- "Write the reading: who uses the app and what its design is." → "Next, find out who uses your app and how it should feel."
- "This reapplies your app's design in X. Don't worry: Claude does it on a separate branch, so you can revert." → "Try X on your real app. It goes on a separate branch, so you can undo it."
- "Rework N points you marked wrong or not sure." → "Redo the N points you marked Wrong or Not sure."

## Checks before you finish

1. Check the new text against the eight rules.
2. Read it aloud. If a sentence needs a second read, split it.
3. Keep every fact the old text had (branch, nothing pushed, files saved on this machine). Wording changes never remove a safety statement.
4. Make singular and plural correct ("1 change is", "3 changes are").
5. If the text is built from variables, check the sentence with one, two and zero.
