// ---- steps, work bar and the buttons that start Claude ----
const STEPS = ["understand", "review"]; // Tell Claude lives in the Aside panel
function showStep(n) {
  if (n === "screens") { showSub("screens"); n = "review"; } // #screens goes straight to the screen list
  if (!STEPS.includes(n)) n = "understand";
  document.querySelectorAll(".stepbox").forEach(e => { e.hidden = e.dataset.step !== n; });
  document.querySelectorAll(".steps .stepbtn").forEach(b => b.setAttribute("aria-current", b.dataset.go === n ? "true" : "false"));
  try { history.replaceState(null, "", "#" + n); } catch (e) { /* the address bar is not essential */ }
  if (!$("dock").hidden) syncAside();
  fitViews(); // previews drawn while the step was hidden have no size yet
}
document.querySelectorAll("[data-go]").forEach(b => { b.onclick = () => {
  if (b.dataset.go === "review" && designData && designData.done) showSub("screens");
  showStep(b.dataset.go);
}; });
// Understand has two parts too: the points to decide, and what Claude says the app does.
function showPart(name) {
  document.querySelectorAll("[data-part]").forEach(x => x.setAttribute("aria-current", String(x.dataset.part === name)));
  $("panel").hidden = name !== "points"; $("overview").hidden = name !== "about";
}
document.querySelectorAll("[data-part]").forEach(b => { b.onclick = () => showPart(b.dataset.part); });
// Design has two parts: one look for the whole app, which comes first, or one screen at a time.
function showSub(name) {
  document.querySelectorAll("[data-sub]").forEach(x => x.setAttribute("aria-current", String(x.dataset.sub === name)));
  $("sub-screens").hidden = $("rvhead").hidden = name !== "screens"; $("sub-system").hidden = name !== "system";
  if (!$("dock").hidden) syncAside();
  fitViews();
}
document.querySelectorAll("[data-sub]").forEach(b => { b.onclick = () => showSub(b.dataset.sub); });
showStep(location.hash.slice(1));
window.addEventListener("hashchange", () => showStep(location.hash.slice(1)));

// Footer: one slim usage line on every step; open it for the run details, usage by kind and the last ten calls.
function setFoot(on) {
  $("foot-body").hidden = !on; $("foot-btn").setAttribute("aria-expanded", String(on)); $("foot-arrow").innerHTML = on ? "&#x25BE;" : "&#x25B8;";
  document.body.classList.toggle("footopen", on); localStorage.frFoot = on ? "1" : "";
}
$("foot-btn").onclick = () => setFoot($("foot-body").hidden);
setFoot(!!localStorage.frFoot);
const fmtTime = ms => ms >= 60000 ? Math.round(ms / 60000) + "m" : Math.round(ms / 1000) + "s";
const fmtLong = ms => ms >= 60000 ? Math.floor(ms / 60000) + "m " + Math.round(ms % 60000 / 1000) + "s" : Math.round(ms / 1000) + "s";
const fmtTok = n => n >= 1e6 ? (n / 1e6).toFixed(1) + "M" : n >= 1000 ? Math.round(n / 1000) + "k" : String(n);
function loadUsage() {
  fetch("/api/usage").then(r => r.json()).then(({runs}) => {
    const sum = (l, f) => l.reduce((t, r) => t + (+r[f] || 0), 0);
    const tok = fmtTok(sum(runs, "in") + sum(runs, "out")), cached = fmtTok(sum(runs, "cacheRead") + sum(runs, "cacheWrite")), cost = "about $" + sum(runs, "cost").toFixed(2);
    $("foot-line").innerHTML = runs.length ? `<span class="chip">${runs.length} call${runs.length === 1 ? "" : "s"}</span><span class="chip">${sum(runs, "turns")} turns</span><span class="chip">${fmtTime(sum(runs, "ms"))} agent time</span><span class="chip">${tok} new tokens</span><span class="chip">${cached} cached</span><span class="chip cost">${cost}</span>` : '<span class="mute">Usage: none yet</span>';
    $("foot-tiles").innerHTML = runs.length ? `<div class="tile cost"><b>${cost}</b><span>Cost, estimated by Claude Code</span></div><div class="tile"><b>${fmtLong(sum(runs, "ms"))}</b><span>Agent time</span></div><div class="tile"><b>${sum(runs, "turns")}</b><span>Turns</span></div><div class="tile"><b>${tok}</b><span>New tokens, plus ${cached} cached</span></div>` : "";
    const kinds = [...new Set(runs.map(r => r.kind))];
    $("foot-kinds").innerHTML = kinds.length ? `<table><tr><th>Kind</th><th>Calls</th><th>Turns</th><th>Agent time</th><th>Tokens</th><th>Cost</th><th>Failed</th></tr>${kinds.map(k => { const l = runs.filter(r => r.kind === k); return `<tr><td>${esc(k)}</td><td>${l.length}</td><td>${sum(l, "turns")}</td><td>${fmtLong(sum(l, "ms"))}</td><td>${fmtTok(sum(l, "in") + sum(l, "out"))}</td><td>$${sum(l, "cost").toFixed(2)}</td><td>${l.filter(r => !r.ok).length}</td></tr>`; }).join("")}</table>` : '<p class="mute">No calls yet.</p>';
    $("foot-last").innerHTML = runs.length ? `<table><tr><th>When</th><th>Kind</th><th>Turns</th><th>Time</th><th>Tokens</th><th>Cost</th><th>Result</th></tr>${runs.slice(-10).map(r => `<tr><td>${esc(new Date(r.at < 1e12 ? r.at * 1000 : r.at).toLocaleTimeString([], {hour: "2-digit", minute: "2-digit", hourCycle: "h23"}))}</td><td>${esc(r.kind)}</td><td>${+r.turns || 0}</td><td>${fmtLong(+r.ms || 0)}</td><td>${fmtTok((+r.in || 0) + (+r.out || 0))}</td><td>$${(+r.cost || 0).toFixed(2)}</td><td class="${r.ok ? "ok" : "no"}">${r.ok ? "ok" : "failed"}</td></tr>`).join("")}</table>` : "";
  }).catch(() => {});
}
loadUsage(); setInterval(loadUsage, 10000);

let lastJob = null, dismissed = "";
function refreshAll() { loadUsage(); loadStatus(); load(); loadClaims(); loadStyles(); loadOverview(); loadReview(); loadApplied(); loadFresh(); loadDesign(); }
// Jobs show in the bar above the page: the running one, those waiting, and what finished since this page opened.
const opened = Math.floor(Date.now() / 1000);
const jobName = x => esc(x.title) + (x.screen ? ` (${esc(x.screen)})` : "");
function jobRows(d) {
  const word = {failed: "Did not work", cancelled: "Stopped"}; // what finished well is a line under the bell
  return (d.waiting || []).map(w => `<div class="jobrow">Waiting: ${jobName(w)}<button class="b small" data-unqueue="${esc(w.id)}">Cancel</button></div>`)
    .concat((d.recent || []).filter(x => word[x.status] && x.ended >= opened && x.id !== d.current.id).slice(0, 3).map(x => `<div class="mute">${word[x.status]}: ${jobName(x)}</div>`)).join("");
}
$("work").addEventListener("click", async e => {
  const b = e.target.closest("[data-unqueue]");
  if (b) try { await send("/api/jobs/" + b.dataset.unqueue + "/cancel", {}); pollJobs(); } catch (err) { showErr(b, err.message); }
});
// The capture box holds the one capture button: none while a capture runs or waits, and the personal-data one
// after a capture stopped for that, until it is dismissed.
const captures = ["recheck", "recapture", "capture-data"];
function drawCapture(d) {
  const all = [d.current, ...(d.recent || [])].filter(x => x && captures.includes(x.kind));
  const busy = (d.waiting || []).some(x => captures.includes(x.kind)) || all.some(x => x.status === "running");
  const stop = all[0], blocked = !busy && stop && stop.blocked && localStorage.frCapDismissed !== stop.id;
  $("recapture").hidden = busy || blocked; $("capdata").hidden = $("capdismiss").hidden = !blocked;
  $("recapture").closest(".caprow").classList.toggle("capturing", busy);
  $("capdismiss").onclick = () => { localStorage.frCapDismissed = stop.id; drawCapture(d); };
}
$("capdata").onclick = async () => { if (await ask("Capture with personal data?", "The screenshots may show real names, emails or phone numbers. They are saved in .fitting-room on this machine, and Claude reads them.", "Capture")) runJob("capture-data", {confirm: true}, $("capdata")); };
async function pollJobs() {
  let d; try { d = await (await fetch("/api/jobs")).json(); } catch (e) { return; }
  const j = d.current, box = $("work");
  if (lastJob && lastJob.status === "running" && (!j || j.id !== lastJob.id || j.status !== "running")) {
    const ended = j && j.id === lastJob.id ? j : (d.recent || []).find(r => r.id === lastJob.id); // the next job may already be current
    if (ended && ended.status === "done" && ended.title.startsWith("Preview ")) showPreview = ended.title.slice(8);
    refreshAll();
  }
  lastJob = j;
  drawCapture(d);
  const done = (d.recent || []).filter(x => x.status === "done" && x.ended >= opened).map(jobName).join(", ");
  notice("done", null, done ? `<b>Finished:</b> ${done}` : null, "Finished", (d.recent || []).filter(x => x.status === "done" && x.ended >= opened).map(x => x.title).join(", "));
  if (!j || (j.status !== "running" && dismissed === j.id)) { box.hidden = true; return; }
  box.hidden = false;
  const secs = Math.max(0, Math.round(Date.now() / 1000 - j.started));
  const again = j.status === "done" && j.title === "Capture the app" && j.skipped === true;
  const cost = j.costUsd ? `, about $${j.costUsd.toFixed(2)}` : "";
  const more = $("work-more") && $("work-more").open, focused = box.contains(document.activeElement) && document.activeElement.id; // the redraw below would lose both
  if (j.status === "running") { const rows = jobRows(d); box.innerHTML = `<b>Claude is working: ${esc(j.title)}</b><span class="mute">${secs}s</span>${j.activity ? `<details id="work-more" ${more ? "open" : ""}><summary id="work-sum">Details</summary><code>${esc(j.activity)}</code></details>` : ""}<button class="b" id="cancel-job" style="margin-left:auto">Cancel</button>${rows ? `<div style="flex-basis:100%;order:2">${rows}</div>` : ""}`; }
  else box.innerHTML = `<b>${j.status === "done" ? "Done" : j.status === "cancelled" ? "Stopped" : "That did not work"}: ${esc(j.title)}</b><span class="mute">${esc(j.status === "failed" ? j.error : (j.summary || "").replace(/[*`]/g, "").slice(0, 240))}${cost}</span>${again ? '<button class="b main" data-job="recapture">Capture anyway</button>' : ""}<button class="b" id="dismiss-job">Dismiss</button>${again ? '<span class="mute">Nothing in the project changed, so no new screenshots were taken.</span>' : ""}`;
  if (focused && $(focused)) $(focused).focus();
  box.querySelectorAll("[data-job]").forEach(b => { b.onclick = () => runJob(b.dataset.job, {}, b); });
  const c =$("cancel-job"); if (c) c.onclick = async () => { try { await send("/api/jobs/" + j.id + "/cancel", {}); pollJobs(); } catch (e) { showErr(c, e.message); } };
  const x =$("dismiss-job"); if (x) x.onclick = () => { dismissed = j.id; box.hidden = true; };
}
async function runJob(kind, extra, near) { try { await send("/api/jobs", {kind, ...extra}); pollJobs(); } catch (e) { showErr(near, e.message); } }
document.querySelectorAll("[data-job]").forEach(b => { b.onclick = () => runJob(b.dataset.job, {}, b); });
setInterval(pollJobs, 2500); pollJobs();

