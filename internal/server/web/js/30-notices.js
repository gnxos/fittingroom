// Notices: banners (and the reading's own warnings) are listed under the bell. A banner can be hushed and brought back; a
// hushed notice stays hushed until its text changes. A notice with no box (box null) lives only in the list.
const hushed = JSON.parse(localStorage.frDismissed || "{}"), live = {};
const isHushed = i => hushed[i] === live[i].html;
function drawBell() {
  const ids = Object.keys(live), shown = ids.filter(i => !isHushed(i)).length;
  $("bellN").textContent = shown; $("bellN").hidden = !shown; $("bell").setAttribute("aria-label", `Notifications${shown ? `, ${shown} new` : ""}`);
  $("nlist").innerHTML = ids.length ? ids.map(i => {
    const h = isHushed(i), n = live[i];
    return `<li class="nrow"><span${h ? ' class="mute"' : ""}><b>${esc(n.title)}</b>${h ? "" : `<br>${esc(n.line).replace(/\/fitting-room:[a-z-]+/g, '<span style="white-space:nowrap">$&</span>')}`}</span>${h || !n.go ? "" : `<button class="b" data-go-n="${i}">${esc(n.label)}</button>`}<button class="b small" data-n="${i}">${h ? "Show" : "Dismiss"}</button></li>`;
  }).join("") : '<li class="mute">Nothing to show.</li>';
  $("nlist").querySelectorAll("[data-n]").forEach(b => { b.onclick = () => { const i = b.dataset.n; isHushed(i) ? undismiss(i) : dismiss(i); }; });
  $("nlist").querySelectorAll("[data-go-n]").forEach(b => { b.onclick = () => live[b.dataset.goN].go(); });
  $("bell").title = shown ? `${shown} new` : "No new notifications";
  const nb = ids.filter(i => live[i].box && !isHushed(i)).length; // banners still showing: one line with a count, opened on demand
  $("banners").hidden = !nb; $("banners-sum").textContent = `${nb} notice${nb === 1 ? "" : "s"} about your app and these points`;
}
function dismiss(id) { hushed[id] = live[id].html; localStorage.frDismissed = JSON.stringify(hushed); if (live[id].box) live[id].box.hidden = true; drawBell(); }
function undismiss(id) { delete hushed[id]; localStorage.frDismissed = JSON.stringify(hushed); const b = live[id].box; if (b) { b.hidden = false; b.scrollIntoView({block: "nearest"}); } drawBell(); }
// goTo opens a step and brings one thing on it into view, unfolding it if it is a fold.
function goTo(step, sel) {
  showStep(step);
  const el = document.querySelector(sel); if (!el) return;
  if (el.closest("#panel")) showPart("points"); else if (el.closest("#overview")) showPart("about");
  for (let d = el; d; d = d.parentElement) if (d.tagName === "DETAILS") d.open = true;
  el.scrollIntoView({block: "start"}); (el.querySelector("summary") || el).focus();
}
const goCapture = () => goTo("understand", "#recapture");
// notice shows html under a name, in box (a banner) or only in the list (box null); html null removes it.
// In the list it is its title, one line, and a button (label) that runs go.
function notice(id, box, html, title, line, label, go) {
  if (html == null) { if (live[id]) { delete live[id]; if (box) box.hidden = true; drawBell(); } return; }
  if (live[id] && live[id].html === html) return; // nothing new: leave the list alone, so a click on it is not lost to a redraw
  live[id] = {box, html, title, line, label, go};
  if (box) {
    box.innerHTML = html;
    // Dismiss sits beside the notice's own button, when it has one
    let row = box.querySelector(".doit"); if (!row) box.append(row = Object.assign(document.createElement("div"), {className: "doit"}));
    row.insertAdjacentHTML("beforeend", '<button class="b" data-x>Dismiss</button>');
    box.querySelector("[data-x]").onclick = () => dismiss(id);
    box.hidden = isHushed(id);
  }
  drawBell();
}
