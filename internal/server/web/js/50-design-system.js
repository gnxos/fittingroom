let designData = null, designPick = {sys: "", file: ""}, showPreview = ""; // showPreview: the look a finished preview job made, to bring into view
function markDone(done) {
  $("sysdone").hidden = !done;
  document.querySelector("[data-sub=system]").title = done ? "Design system: complete" : "";
}
function loadDesign() {
  fetch("/api/design").then(r => r.json()).then(d => {
    const first = !designData; designData = d; markDone(d.done); renderDesign();
    if (first && d.done) showSub("screens"); // a settled design system needs no visit
  });
}
const sampleBox = (style, cls = "") => `<div class="syssample${cls}" style="${esc(style)}" aria-hidden="true"><div class="st">Title text</div><p>Content looks like this, on the background colour.</p>
    <div class="sbox"><small>A quieter note</small><span class="sbtn">Main button</span></div></div>`;
// A small sample page drawn in the system's own colours, fonts, corners and borders.
function sysCard(s, d, extra = "") {
  const style = Object.entries(s.tokens).map(([k, v]) => `--s-${k}:${v}`).join(";"), font = k => s.tokens[k].split(",")[0].replace(/'/g, "");
  return `<figure class="syscard">${sampleBox(style)}${s.dark ? sampleBox(Object.entries({...s.tokens, ...s.dark}).map(([k, v]) => `--s-${k}:${v}`).join(";"), " dk") : ""}
    <figcaption><b>${esc(s.name)}</b>${s.name === d.chosen ? " (chosen)" : d.previews[s.name] ? " (previewed)" : ""}<span class="mute">${esc(s.feel.split(":")[0])}</span>${s.why ? `<span>${esc(s.why)}</span>` : ""}<span class="mute">${esc([...new Set([font("font-display"), font("font-body")])].join(" + "))}</span>
    <button class="b" data-preview="${esc(s.name)}" aria-label="Preview ${esc(s.name)}">Preview</button>${extra}${d.previews[s.name] ? `<button class="b small" data-sysapply="${esc(s.name)}" aria-label="Apply ${esc(s.name)}">Apply to my project</button>` : ""}</figcaption></figure>`;
}
// Claude's picks from the confirmed points; the built-in looks stand in until there are some.
function suggestedCards(d) {
  const s = d.suggested;
  if (!s) return `<p class="mute">Capture the app to get looks that fit it. Until then, try one of these four.</p><div class="syscards">${d.systems.map(x => sysCard(x, d)).join("")}</div>`;
  return `${s.stale ? `<p class="mute">Your points have changed, so these looks may not fit any more. <b>Capture the app</b> again for fresh ones.</p>` : ""}${s.view ? `<h2>Your look and your users</h2><p>${esc(s.view)}</p>` : ""}${s.none ? `<p>${esc(s.none)}</p>` : ""}
  ${s.picks.length ? `<h2>If you would like to try something else</h2><p class="mute">Yours stays as it is unless you apply one.</p><div class="syscards">${s.picks.map(x => sysCard(x, d)).join("")}</div>` : ""}`;
}
// Hallmark's themes, shown as its own sample pages: a quick look that costs nothing.
let themesOpen = false, themeQuery = "";
function themeGallery(d) {
  if (!d.themes.length) return `<p class="mute">Hallmark brings more themes. It installs the first time you redesign a screen with it.</p>`;
  return `<div id="themes"><div class="themehead"><h2>More themes</h2><input type="search" id="theme-q" autocomplete="off" aria-label="Search themes" placeholder="Search: data, editorial, dark" value="${esc(themeQuery)}"><button class="b" id="themes-close">Close themes</button></div><p class="mute">Each theme is shown on a made-up product. Look at its colours, fonts and shapes, and ignore the layout.</p>
    <div class="syscards">${d.themes.map(t => `<figure class="syscard" data-words="${esc([t.title, t.feel, t.keywords].join(" ").toLowerCase())}">
    <button class="themepic" data-theme="${esc(t.picture)}" data-title="${esc(t.title)}"><img src="/themes/${encodeURIComponent(t.picture)}" alt="${esc(t.title)} sample page" loading="lazy"></button>
    <figcaption><b>${esc(t.title)}</b>${t.name === d.chosen ? " (chosen)" : d.previews[t.name] ? " (previewed)" : ""}<span class="mute">${esc(t.feel)}</span>
    <button class="b" data-preview="${esc(t.name)}" aria-label="Preview ${esc(t.title)}">Preview</button>${d.previews[t.name] ? `<button class="b small" data-sysapply="${esc(t.name)}" aria-label="Apply ${esc(t.title)}">Apply to my project</button>` : ""}</figcaption></figure>`).join("")}</div></div>`;
}
function filterThemes() { document.querySelectorAll("#themes .syscard").forEach(c => { c.hidden = !c.dataset.words.includes(themeQuery.trim().toLowerCase()); }); }
// "flow-03-design-tab-desktop-light.png" reads as "design tab, desktop, light".
function shotLabel(f) { const m = f.replace(/(-1)?\.png$/, "").match(/^(?:flow-\d+-)?(.*)-(desktop|mobile)-(light|dark)$/); return m ? `${m[1].replace(/-/g, " ")}, ${m[2] === "mobile" ? "phone" : "desktop"}, ${m[3]}` : f; }
// The screen as it is and as previewed, first on the tab because it is what gets reviewed.
function previewCompare(have, files) {
  if (!have.length) return "";
  const pic = (src, alt, cap) => `<figure><button class="cmppic" data-big aria-label="See ${esc(cap)} full screen"><img src="${src}" alt="${esc(alt)}" onerror="this.alt='not captured in the current set'"></button><figcaption>${esc(cap)}</figcaption></figure>`;
  return `<div class="doit"><label for="dsys">Look</label><select id="dsys">${have.map(n => `<option ${n === designPick.sys ? "selected" : ""}>${esc(n)}</option>`).join("")}</select><label for="dfile">Screen</label><select id="dfile">${files.map(f => `<option value="${esc(f)}" ${f === designPick.file ? "selected" : ""}>${esc(shotLabel(f))}</option>`).join("")}</select><button class="b" data-big>See full screen</button></div>
  <div class="cmp">${pic("/screens/" + encodeURIComponent(designPick.file), "Current screen", "Now")}${pic(`/previews/${encodeURIComponent(designPick.sys)}/${encodeURIComponent(designPick.file)}`, "Preview " + designPick.sys, designPick.sys + " (preview)")}</div>`;
}
// Previews open when asked for; suggestions stay as you last left them.
const folds = {previews: false, sug: localStorage.frSuggestions !== "closed"};
const fold = (key, title, body) => `<details class="about" data-fold="${key}" ${folds[key] ? "open" : ""}><summary><b>${title}</b></summary>${body}</details>`;
function renderDesign() {
  const d = designData, el = $("design"); if (!d) return;
  const have = Object.keys(d.previews), arrived = have.includes(showPreview);
  if (arrived) { designPick.sys = showPreview; folds.previews = true; themesOpen = false; } // the pictures are on the main view
  if (!designPick.sys || !have.includes(designPick.sys)) designPick.sys = have[0] || "";
  const files = d.previews[designPick.sys] || [];
  if (!files.includes(designPick.file)) designPick.file = files.find(f => f.includes("-desktop-light")) || files[0] || "";
  el.innerHTML = themesOpen && d.themes.length ? themeGallery(d) : `<div class="syshead"><p class="mute">${d.chosen ? `Chosen: <b>${esc(d.chosen)}</b>. ` : ""}Find the look that suits your app. Start with our suggestions${d.themes.length ? `, or pick from ${d.themes.length} more themes` : ""}. <b>Preview</b> one to see it beside your app. Your files don’t change. If you like it, <b>Apply to my project</b> puts it on a separate branch, so you can undo it.</p>${d.themes.length && !themesOpen ? `<button class="b" id="themes-btn" aria-expanded="false" aria-controls="themes">Browse ${d.themes.length} more themes</button>` : ""}</div>
   ${have.length ? fold("previews", `Your previews (${have.length})`, previewCompare(have, files)) : ""}
   ${fold("sug", "Suggestions for your app", suggestedCards(d))}
   ${fold("looks", `Your looks: from the six styles, and tuned by hand (${d.looks.length})`, looksPanel(d))}
   ${d.themes.length ? "" : themeGallery(d)}
   <div class="doit sysdone">${d.done ? `<span class="sysmark" role="img" aria-label="complete"></span><button class="b small" id="done-btn">Reopen</button>` : `<span class="mute">Happy with this look? Mark it complete. You can reopen it later.</span><button class="b go" id="done-btn">Mark complete</button>`}</div>`;
  if ($("done-btn")) $("done-btn").onclick = async () => {
    try { await send("/api/design/done", {done: !d.done}); } catch (e) { alert(e.message); return; }
    d.done = !d.done; markDone(d.done); renderDesign();
    if (d.done) showSub("screens");
  };
  if (arrived) { showPreview = ""; el.querySelector("[data-fold=previews]").scrollIntoView({block: "start"}); }

  bindLooks(el, d);
  el.querySelectorAll("[data-fold]").forEach(x => { x.ontoggle = () => { folds[x.dataset.fold] = x.open; if (x.dataset.fold === "sug") localStorage.frSuggestions = x.open ? "open" : "closed"; }; });
  el.querySelectorAll("[data-preview]").forEach(b => { b.onclick = () => { folds.previews = true; runJob("preview", {system: b.dataset.preview}, b); }; });
  el.querySelectorAll("[data-sysapply]").forEach(b => { b.onclick = async () => { const n = b.dataset.sysapply; if (await ask(`Apply ${n}?`, `Try ${n} on your real app. It goes on a separate branch, so you can undo it.`, "Apply to my project")) runJob("apply", {confirm: true, screen: n}, b); }; });
  if ($("themes-btn")) $("themes-btn").onclick = () => { themesOpen = true; renderDesign(); $("themes").scrollIntoView({block: "start"}); $("themes-close").focus(); };
  if ($("themes")) {
    $("themes-close").onclick = () => { themesOpen = false; renderDesign(); $("themes-btn").focus(); $("themes-btn").scrollIntoView({block: "center"}); };
    $("theme-q").oninput = e => { themeQuery = e.target.value; filterThemes(); };
    el.querySelectorAll("[data-theme]").forEach(b => { b.onclick = () => { $("theme-img").src = "/themes/" + encodeURIComponent(b.dataset.theme); $("theme-img").alt = b.dataset.title + " sample page"; $("theme-name").textContent = b.dataset.title; $("theme-view").showModal(); }; });
    filterThemes();
  }
  el.querySelectorAll("[data-big]").forEach(b => { b.onclick = () => {
    const now = "/screens/" + encodeURIComponent(designPick.file), next = `/previews/${encodeURIComponent(designPick.sys)}/${encodeURIComponent(designPick.file)}`;
    $("cmp-title").textContent = `${shotLabel(designPick.file)}: now and ${designPick.sys}`; $("cmp-now").src = now; $("cmp-next").src = next; $("cmp-next-name").textContent = designPick.sys; $("cmp-view").showModal(); }; });
  if ($("dsys")) { $("dsys").onchange = e => { designPick.sys = e.target.value; renderDesign(); }; $("dfile").onchange = e => { designPick.file = e.target.value; renderDesign(); }; }
}
