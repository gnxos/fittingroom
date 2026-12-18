let data = {screens: [], facts: [], errors: {}, flow: []};

let head = "";
const loadStatus = () => fetch("/api/status").then(r => r.json()).then(s => {
  head = s.commit || "";
  $("line").textContent = "This board can only be opened from this computer.";
  const missing = s.checks.filter(k => !k.ok), names = s.checks.map(k => k.name);
  const checks = missing.length ? missing.map(k => `${k.name} missing: ${k.fix}`).join("; ") : `${names.slice(0, -1).join(", ")}${names.length > 1 ? " and " : ""}${names.slice(-1)} found`;
  $("info-ver").textContent = `(Fitting Room ${s.version})`;
  $("info").innerHTML = `<div><dt>Fitting Room version</dt><dd>${esc(s.version)}</dd></div><div><dt>Branch</dt><dd>${esc(s.branch) || "not a git repository"}</dd></div><div><dt>Project</dt><dd>${esc(s.project)}</dd></div><div><dt>Checks</dt><dd class="${missing.length ? "no" : "ok"}">${esc(checks)}</dd></div>`;
  if (typeof drawReading === "function") drawReading();
}).catch(() => { $("line").textContent = "Can't reach the board. It may have stopped. Run /fitting-room:start-server in Claude Code to start it again."; });
loadStatus();
window.addEventListener("focus", loadStatus); // the app may have changed while this tab was in the background

function load() {
  fetch("/api/screens").then(r => r.json()).then(d => { data = d; draw(); if (rv.units.length) drawReview(); });
}
function drawSkipped() {
  const skipped = data.flow.filter(f => !f.ok);
  $("skipped").hidden = !skipped.length;
  $("skipped-list").innerHTML = skipped.map(f => `<div class="row"><span><b>${esc(f.name)}</b> <span class="mute">${esc(f.device)}</span></span><span class="no">${esc(f.reason)}</span></div>`).join("");
}
function draw() {
  drawSkipped();
  if (!data.screens.length) { $("facts-wrap").hidden = true; return; }

  const pinRe = /^screen: (.+) @ (\d+),(\d+)$/;
  function drawPins() {
    document.querySelectorAll("#zoom-wrap .pin").forEach(e => e.remove());
    (typeof claims === "undefined" ? [] : claims).filter(c => c.kind === "redesign").forEach(c => {
      const m = pinRe.exec(c.evidence || ""), p = m && zoomParts.find(x => x.file === m[1]); if (!p) return;
      const d = document.createElement("span"); d.className = "pin"; d.title = c.text; d.textContent = "!";
      d.style.left = m[2] + "%"; d.style.top = (p.top * 100 + m[3] * p.h) + "%";
      $("zoom-wrap").appendChild(d);
    });
  }
  window.drawPinsHook = drawPins;
  $("zoom-img").onclick = async ev => {
    if (draw2.tool !== "pin") return;
    const r = ev.target.getBoundingClientRect(), x = Math.round((ev.clientX - r.left) / r.width * 100), fy = (ev.clientY - r.top) / r.height;
    const p = partAt(zoomParts, fy), y = Math.round((fy - p.top) / p.h * 100);
    const note = prompt("What should change here?", ""); if (note === null) return;
    try { await send("/api/claims", {kind: "redesign", text: note.trim() || "Change this", evidence: `screen: ${p.file} @ ${x},${y}`}); claims = (await (await fetch("/api/claims")).json()).claims; loadClaims(); drawPins(); } catch (err) { $("z-status").textContent = err.message; }
  };

  const flags = f => {
    const out = [];
    if (f.emoji) out.push(`${f.emoji} emoji used as icons`);
    if (!f.favicon) out.push("no favicon");
    if (!f.description) out.push("no meta description");
    if (!f.shareImage) out.push("no share image");
    if (f.h1 !== 1) out.push(`${f.h1} main headings (h1)`);
    if (f.overflowX > 0) out.push(`scrolls sideways by ${f.overflowX}px`);
    if (f.brokenImages) out.push(`${f.brokenImages} broken image(s)`);
    if (f.noFocus) out.push(`${f.noFocus} controls with no visible focus`);
    return out;
  };
  const errs = dev => Object.entries(data.errors).filter(([k]) => k.startsWith(dev + "-")).reduce((n, [, v]) => n + v, 0);
  $("facts-wrap").hidden = !data.facts.length;
  $("facts").innerHTML = data.facts.map(f => `<div class="card"><b>${esc(f.page)}</b> <span class="mute">${esc(f.device)}</span>
      <div class="mute">${esc(f.title)}</div>
      <div class="row"><span class="mute">Fonts</span><span>${esc(f.fonts.join(", ")) || "none found"}</span></div>
      <div class="row"><span class="mute">Browser errors</span><span class="${errs(f.device) ? "no" : "ok"}">${errs(f.device)}</span></div>
      <div>${flags(f).map(t => `<span class="flag">${esc(t)}</span>`).join("") || '<span class="ok">No flags</span>'}</div></div>`).join("");
}
load();

/* ---- Reading: what Claude believes about the users and the design, for the user to check ---- */
let claims = [], editing = null, draft = ""; // draft: what is typed in the open edit box, so a redraw cannot lose it
const typing = () => /^(INPUT|TEXTAREA)$/.test((document.activeElement || {}).tagName || "");
async function send(path, body, method = "POST") {
  const r = await fetch(path, {method, headers: {"Content-Type": "application/json", "X-FR-Token": TOKEN}, body: JSON.stringify(body)});
  const j = await r.json();
  if (!r.ok) throw new Error(j.error || "something went wrong");
  return j;
}
