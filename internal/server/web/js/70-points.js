function loadClaims() {
  loadDesign(); loadChanged(); loadLog(); loadApplied();
  const loaded = fetch("/api/claims").then(r => r.json()).then(d => {
    const moved = JSON.stringify(d.notes) !== JSON.stringify(notes);
    claims = d.claims; notes = d.notes; loadIdeas(); if (!typing()) drawReading();
    if (moved) loadReview(); // a change moved on in Aside: the screen's cards say so
  });
  fetch("/api/next").then(r => r.json()).then(n => {
    const [label, go] = n.stage === "review" ? ["Go to the points", () => goTo("understand", "#reading [data-sec^=tocheck]")]
      : n.stage === "confirmed" ? ["Go to Design", () => { showSub("system"); goTo("review", '[data-sub="system"]'); }]
      : n.stage === "applied" ? ["See the changes", () => goTo("review", "#apply-box")]
      : ["Go to capture", goCapture];
    notice("next", $("next"), `<b>Next:</b> ${esc(n.next)} ${n.claudeNext ? 'Run <code>/fitting-room:fitting-room</code> in Claude Code.' : ""}`, "What to do next", n.next, label, go);
    const row = $("next").querySelector(".doit");
    if (n.stage === "review" && row && !row.querySelector("[data-points]")) {
      const go = document.createElement("button");
      go.className = "b main"; go.dataset.points = "1"; go.textContent = "Go to the points";
      go.onclick = () => goTo("understand", "#reading [data-sec^=tocheck]");
      row.prepend(go);
    }
  });
  return loaded;
}
// Where a change stands in Aside, in words, and the buttons that fit.
let notes = {};
const noteLabel = c => ({queued: "queued, press Send in Aside", later: "parked in Aside", running: "being worked on", review: "ready for your review", asking: "has a question for you", denied: "you undid it", failed: "did not finish", cancelled: "stopped"})[notes[c.id]] || "queued";
let partChosen = false; // only the first look picks the part; after that it is yours
function changeButtons(c) {
  if (c.status === "done" || c.status === "fixed") return '<div class="acts"><button class="b" data-act="open">Reopen</button><button class="b" data-act="dismiss">Remove</button></div>';
  if (c.status === "queued") return '<div class="acts"><button class="b" data-act="openaside">Open Aside</button><button class="b" data-act="open">Take back</button></div>';
  return '<div class="acts"><button class="b" data-act="make">Make this change</button><button class="b" data-act="dismiss">Not wanted</button></div>';
}
// brief: one line, with everything about changing the point behind Change
function claimCard(c, brief) {
  if (editing === c.id) return `<div class="card claim" data-id="${c.id}"><textarea id="edit-text" aria-label="Edit this point">${esc(draft)}</textarea>
    <div class="acts"><button class="b main" data-act="save">Save</button><button class="b" data-act="cancel">Cancel</button></div></div>`;
  const done = c.status === "kept" || c.status === "edited", stale = isStale(c);
  const about = `${c.original && c.original !== c.text ? `<div class="was">Original wording: ${esc(c.original)}</div>` : ""}
    ${done ? "" : `<div class="meta"><span class="tag ${esc(c.confidence)}">${esc(c.confidence)} confidence</span><span class="tag ${esc(c.status)}">${esc(c.status)}</span>${c.evidence ? `<span>evidence: ${esc(c.evidence)}</span>` : ""}</div>`}
    ${c.evidence && done ? `<details class="ev" data-ev="${c.id}" ${openEvidence.has(c.id) ? "open" : ""}><summary>Evidence</summary>${esc(c.evidence)}</details>` : ""}`;
  const ask = c.question ? `<div class="meta"><b>Question for you:</b> ${esc(c.question)}</div><div class="acts"><input type="text" size="40" data-answer aria-label="Your answer" value="${esc(c.answer)}" placeholder="Your answer"><button class="b" data-act="answer">Send answer</button></div>` : "";
  const acts = done || c.status === "struck" || c.status === "wrong" ? `<div class="acts">${stale ? '<button class="b small" data-act="kept">Still true</button>' : ""}${done ? '<button class="b small" data-act="edit">Edit</button>' : ""}<button class="b small" data-act="unreviewed">Reopen</button>${done ? '<button class="b small" data-act="struck" title="Keep it on record, marked out of date">No longer true</button>' : ""}</div>`
    : `<div class="acts"><button class="b" data-act="kept">Keep</button><button class="b" data-act="edit">Edit</button><button class="b wrong" data-act="wrong">Wrong</button><button class="lnk" data-act="unsure">Not sure</button>${c.kind === "design" ? '<button class="b" data-act="redesign">Suggest a change</button>' : ""}</div>`;
  return `<div class="card claim${brief ? " brief" : ""}" data-id="${c.id}">
    <div ${c.status === "struck" ? 'style="text-decoration:line-through;opacity:.65"' : ""}>${c.text ? esc(c.text) : '<i class="mute">(no answer yet)</i>'}</div>
    ${brief ? `<details data-ev="change-${c.id}" ${openEvidence.has("change-" + c.id) ? "open" : ""}><summary>Change</summary>${about}${acts}</details>${ask}` : about + ask + acts}
    ${sentTo[c.id] ? `<div class="meta" role="status">Added to Design, ${esc(sentTo[c.id].name)}. <a href="#review" data-act="gotoscreen" data-key="${esc(sentTo[c.id].key)}">Open</a></div>` : ""}</div>`;
}
// a confirmed point checked before the latest commit
const isStale = c => (c.kind === "users" || c.kind === "design") && (c.status === "kept" || c.status === "edited") && c.commit && head && c.commit !== head;
const sentTo = {}; // point id -> the Screens entry its suggestion landed on
const openEvidence = new Set(); // confirmed points whose evidence is unfolded, kept across the 3-second refresh
// pageOf says which page a change is about: the page of a screenshot its evidence names, else "App" (it is about all of it).
const pageOf = c => { const s = data.screens.find(x => (c.evidence + " " + c.text).includes(x.file)); return s ? s.page : "App"; };
// Sections folded, kept across the 3-second refresh. The two listed here start closed: each has its own key, so each state keeps its own default.
const minimised = new Set(["confirmed-waiting-users", "confirmed-waiting-design"]);
function drawReading() {
  const box = $("reading"), refocus = editing && document.activeElement === $("edit-text");
  const sel = refocus ? $("edit-text").selectionStart : 0;
  const points = claims.filter(c => c.kind === "users" || c.kind === "design"); // fixes and suggestions are on Screens
  const tocheck = c => c.status === "unreviewed" || c.status === "unsure";
  const left = points.filter(tocheck), right = points.filter(c => !tocheck(c));
  const fold = (key, head, title, body) => `<details class="sec points" data-sec="${key}" ${minimised.has(key) ? "" : "open"}><summary><${head}>${title}</${head}></summary><div>${body}</div></details>`;
  // one section per subject; inside it, what is confirmed and what is still to check, each only when it has points
  const group = (kind, title) => {
    const cards = l => l.map(c => claimCard(c, !left.length)).join("");
    const yes = right.filter(c => c.kind === kind), no = left.filter(c => c.kind === kind);
    return !yes.length && !no.length ? "" : fold(kind, "h2", title,
      (yes.length ? fold(`${left.length ? "confirmed-waiting" : "confirmed"}-${kind}`, "h3", `Confirmed (${yes.length})`, cards(yes)) : "")
      + (no.length ? fold(`tocheck-${kind}`, "h3", `To check (${no.length})`, cards(no)) : ""));
  };
  const open = points.filter(c => c.status === "unreviewed").length;
  const stale = points.filter(isStale).length;
  const done = points.length - left.length; // checked, so Wrong and No longer true count too
  const settled = points.length > 0 && !left.length;
  $("ptsdone").hidden = !settled;
  if (!partChosen && points.length) { partChosen = true; if (settled) showPart("about"); } // nothing to decide: open the reading
  notice("check", null, left.length ?`<b>Before anything is designed, check what Claude understood about your app.</b> If the users or the feel are wrong, fix them here. Choose <b>Keep</b>, <b>Edit</b>, <b>Wrong</b> or <b>Not sure</b> on each point; only points you keep or edit count as facts.` : null, "Check what Claude understood first", "Only points you keep or edit count as facts.", "Check points", () => goTo("understand", "#reading [data-sec^=tocheck]"));
  notice("claimstale", null, stale ? `<b>Your app has changed since you confirmed ${stale} point${stale === 1 ? "" : "s"}.</b> Skim ${stale === 1? "it" : "them"}, then press <b>All still true</b> or <b>Still true</b> on each one that holds. Nothing changes unless you press.` : null, "Confirmed points may be out of date", "Your app has changed since you confirmed them.", "See points", () => goTo("understand", "#reading"));
  box.innerHTML = (points.length ? `<div class="bar" aria-hidden="true">${points.map((_, i) => `<i${i < done ? ' class="on"' : ""}></i>`).join("")}</div><div class="acts">${open ? `<button class="b main" data-act="keepall">Keep all ${open} unchecked</button>` : ""}<span class="mute">${done} of ${points.length} checked</span></div>`
    : '<div class="empty">Your reading shows up here after you run <code>/fitting-room:capture-app</code> in Claude Code.</div>')
    + (points.length ? (stale ? `<div class="acts"><span class="mute">Your app has changed since you confirmed ${stale === 1 ? "1 point" : `${stale} points`}.</span><button class="b" data-act="stillall">All still true</button></div>` : "")
      + (left.length ? '<p>Go through each point and choose <b>Keep</b>, <b>Edit</b> or <b>Wrong</b>. Claude never changes a point you\'ve confirmed.</p>'
      : stale ? "" : '<div class="acts"><b>${points.length === 1 ? "The 1 point is" : `All ${points.length} points are`} confirmed.</b> Next up: the <b>Design</b> tab.<button class="b main" data-act="gotoscreens">Go to Design</button></div>')
      + group("users", "Who uses it and what they need") + group("design", "How it feels and where it falls short") : "")
    + fold("add", "h2", "Add your own point", `<div class="acts"><select id="new-kind" aria-label="Kind of point"><option value="users">Users and what they need</option><option value="design">Design</option></select><input type="text" id="new-text" aria-label="Add your own point" size="30" placeholder="Something missing or wrong"><button class="b" data-act="add">Add</button></div><p class="mute">Add anything that's missing. It counts as confirmed and is used at the next capture.</p><div class="no" id="read-err" role="alert"></div>`);
  if (refocus && $("edit-text")) { $("edit-text").focus(); $("edit-text").setSelectionRange(sel, sel); }
  const edited = claims.some(c => c.kind === "users" && c.original && c.original !== c.text);
  notice("usersedited", $("editedBanner"), edited && claims.some(c => c.kind === "fix" || c.kind === "redesign") ? `<b>You changed who the app is for,</b> so these suggestions may not fit any more. Run <code>/fitting-room:capture-app</code> in Claude Code for fresh ones.` : null, "Suggestions may be out of date", "The suggestions were written before you changed who uses the app.", "Go to capture", goCapture);
}
$("reading").addEventListener("input", e => { if (e.target.id === "edit-text") draft = e.target.value; });
$("reading").addEventListener("toggle", e => { const id = e.target.dataset && e.target.dataset.ev; if (id) e.target.open ? openEvidence.add(id) : openEvidence.delete(id); const k = e.target.dataset && e.target.dataset.sec;if (k) e.target.open ? minimised.delete(k) : minimised.add(k); }, true);
$("reading").addEventListener("click", async e => {
  const b = e.target.closest("[data-act]"); if (!b) return;
  const act = b.dataset.act, card = b.closest("[data-id]"), id = card && card.dataset.id;
  try {
    if (act === "edit") { editing = id; draft = claims.find(x => x.id === id).text; drawReading(); $("edit-text").focus(); return; }
    if (act === "cancel") { editing = null; draft = ""; drawReading(); return; }
    if (act === "save") { await send("/api/claims/" + id, {text: $("edit-text").value.trim(), status: "edited"}); editing = null; draft = ""; }
    else if (act === "gotoscreens") { showStep("review"); return; }
    else if (act === "gotoscreen") { e.preventDefault(); rv.key = b.dataset.key; showStep("screens"); loadReview(); return; }
    else if (act === "redesign") {
      const c = claims.find(x => x.id === id), made = await send("/api/claims", {kind: "redesign", text: "Redesign: " + c.text.slice(0, 300), evidence: "point: " + c.id});
      const d = await (await fetch("/api/review")).json(), u = d.units.find(u => u.issues.some(i => i.id === made.id));
      sentTo[id] = u ? {key: u.key, name: u.name} : {key: "app-wide", name: "App-wide"};
    }
    else if (act === "dismiss") await send("/api/claims/" + id, {delete: true});
    else if (act === "answer") { const v = card.querySelector("[data-answer]").value.trim(); if (!v) return; await send("/api/claims/" + id, {answer: v}); }
    else if (act === "add") { const v = $("new-text").value.trim(); if (!v) return; await send("/api/claims", {kind: $("new-kind").value, text: v}); }
    else if (act === "openaside") { showDock(true); return; }
    else if (act === "make") await makeChange(id);
    else if (act === "keepall") { for (const c of claims.filter(c => c.status === "unreviewed")) await send("/api/claims/" + c.id, {status: "kept"}); }
    else if (act === "stillall") { for (const c of claims.filter(isStale)) await send("/api/claims/" + c.id, {status: "kept"}); }
    else await send("/api/claims/" + id, {status: act});
    loadClaims();
  } catch (err) { drawReading(); $("read-err").textContent = err.message; }
});
async function makeChange(id, target) {
  const c = claims.find(x => x.id === id);
  await send("/api/claims/" + id + "/make", {target: target || (c ? pageOf(c) : "")});
  const f = $("aside-frame"); if (f.src) f.src = f.src;
}
loadClaims();
setInterval(() => { if (!typing()) loadClaims(); }, 3000);

