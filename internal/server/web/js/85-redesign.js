// Tell Claude: the words are saved where Claude reads them.

// Design this screen: the form, then Claude builds the designs.
function loadStyles() {
  fetch("/api/styles").then(r => r.json()).then(d => {
    const cur = $("b-style").value;
    $("b-style").innerHTML = `<option value="">Hallmark (default)</option>` + d.styles.filter(s => s.name !== "hallmark").map(s => `<option value="${esc(s.name)}">${esc(s.name)}${s.installed ? "" : " (installs on first use)"}</option>`).join("") + `<option value="compare">Compare all five</option>`;
    $("b-style").value = cur;
  });
}
// The part to change, as left,top,width,height in percent of the screen's picture. It belongs to one screen.
let area = null, areaFor = "";
function drawPick() {
  const u = rv.units.find(x => x.key === rv.key), f = u && (u.desktop || u.phone), blank = $("b-from").value === "blank";
  if (areaFor !== rv.key) { area = null; areaFor = rv.key; }
  $("b-what").disabled = blank; // a blank page redoes the whole screen
  $("b-part").hidden = blank || $("b-what").value !== "part" || !f;
  if (f && $("b-img").dataset.f !== f) { $("b-img").dataset.f = f; $("b-img").src = "/screens/" + encodeURIComponent(f); }
  const b = $("b-box"); b.hidden = $("b-clear").hidden = !area;
  if (area) [b.style.left, b.style.top, b.style.width, b.style.height] = area.map(v => v + "%");
}
$("b-what").onchange = $("b-from").onchange = drawPick;
$("b-clear").onclick = () => { area = null; $("b-said").textContent = ""; drawPick(); };
$("b-pick").onpointerdown = e => {
  const r = $("b-pick").getBoundingClientRect(), at = e => [Math.min(100, Math.max(0, (e.clientX - r.left) / r.width * 100)), Math.min(100, Math.max(0, (e.clientY - r.top) / r.height * 100))];
  const [x, y] = at(e);
  $("b-pick").setPointerCapture(e.pointerId);
  $("b-pick").onpointermove = e => { const [x2, y2] = at(e); area = [Math.min(x, x2), Math.min(y, y2), Math.abs(x2 - x), Math.abs(y2 - y)].map(Math.round); drawPick(); };
  $("b-pick").onpointerup = $("b-pick").onpointercancel = () => { $("b-pick").onpointermove = null; if (area && (area[2] < 2 || area[3] < 2)) area = null; drawPick(); };
};
$("b-go").onclick = async () => {
  const fresh = $("b-from").value === "blank", part = !fresh && $("b-what").value === "part";
  $("b-said").textContent = "";
  if (part && !area) { $("b-said").textContent = "Drag a box on the picture first."; return; }
  await runJob("redesign", {screen: rv.key, style: $("b-style").value, words: $("b-words").value.trim(), area: part ? area.join(",") : "", fresh}, $("b-go"));
};
loadStyles();

// What this app does: Claude's written overview, shown as purpose, features, flows and what it could not tell.
// The section starts closed while points wait to be checked and open when none do; what the user chose is remembered.
let settingFold = false;
function foldOverview() {
  const el = $("ov-fold"); if (!el) return;
  const saved = localStorage.frOverview, want = saved ? saved === "1" : !claims.some(c => (c.kind === "users" || c.kind === "design") && c.status === "unreviewed");
  if (el.open !== want) { settingFold = true; el.open = want; setTimeout(() => { settingFold = false; }, 0); }
}
$("overview").addEventListener("toggle", e => { if (e.target.id === "ov-fold" && !settingFold) localStorage.frOverview = e.target.open ? "1" : "0"; }, true);
function loadOverview() {
  Promise.all(["/api/overview", "/api/review"].map(p => fetch(p).then(r => r.json()))).then(([d, review]) => {
    const o = d.overview, box = $("overview");
    const picture = name => {
      const u = review.units.find(x => x.name.toLowerCase() === String(name).toLowerCase()), f = u && (u.desktop || u.phone);
      return f ? `<button class="shot" data-shot="${esc(f)}" aria-label="Open the screenshot of ${esc(name)}"><img src="/screens/${encodeURIComponent(f)}" alt="" loading="lazy"></button>` : `<div class="mute">No picture of this screen.</div>`;
    };
    if (d.error) { box.innerHTML = `<p class="warn">${esc(d.error)}</p>`; return; }
    if (!o) { box.innerHTML = `<p class="mute">No overview yet. <b>Capture the app</b> makes Claude read your code and screens and write down what the app is for, what it can do, and how people move through it.</p>`; return; }
    const list = a => (a || []).filter(Boolean);
    box.innerHTML = `<details class="sec" id="ov-fold"><summary><b>What this app does</b></summary><p>${esc(o.purpose || "")}</p>`
      + (list(o.users).length ? `<p class="mute"><b>Who uses it:</b> ${list(o.users).map(esc).join("; ")}</p>` : "")
      + (list(o.features).length ? `<h3>Features</h3><div class="ovgrid">${o.features.map(f => `<div class="card"><b>${esc(f.name)}</b><div>${esc(f.what || "")}</div><div class="chips">${list(f.screens).map(x => `<span class="chip">${esc(x)}</span>`).join("")}</div></div>`).join("")}</div>` : "")
      + (list(o.flows).length ? `<h3>Flows</h3>${o.flows.map(f => `<div class="card" style="margin-bottom:12px"><b>${esc(f.name)}</b> <span class="mute">${esc(f.goal || "")}</span><ol class="flowrow">${list(f.steps).map(st => `<li><b>${esc(st.screen)}</b>: ${esc(st.action || "")}${picture(st.screen)}</li>`).join("")}</ol>${list(f.suggestions).length ? `<b>Suggestions about the path</b><ul>${list(f.suggestions).map(s => `<li>${esc(s)}</li>`).join("")}</ul>` : ""}</div>`).join("")}` : "")
      + (list(o.unknown).length ? `<details class="about"><summary>What Claude could not tell (${o.unknown.length})</summary><ul>${o.unknown.map(u => `<li>${esc(u)}</li>`).join("")}</ul></details>` : "")
      + `</details>`;
    foldOverview();
    box.querySelectorAll("[data-shot]").forEach(b => { b.onclick = () => openZoom(b.dataset.shot); });
  });
}
loadOverview();

