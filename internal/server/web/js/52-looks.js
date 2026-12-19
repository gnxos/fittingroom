// Looks: a design system made from one of the six styles (Claude writes it) or tuned by hand here (free).
let styleList = [], tune = null;
const LOOK_COLOURS = ["bg", "surface", "text", "muted", "line", "accent", "on-accent"];
const LOOK_FONTS = ["system-ui, sans-serif", "Georgia, serif", "'Inter', system-ui, sans-serif", "'IBM Plex Sans', system-ui, sans-serif", "'Fraunces', Georgia, serif", "'Space Grotesk', system-ui, sans-serif", "'DM Sans', system-ui, sans-serif", "'Literata', Georgia, serif", "'VT323', ui-monospace, monospace", "ui-monospace, monospace"];
fetch("/api/styles").then(r => r.json()).then(d => { styleList = d.styles || []; if (designData) renderDesign(); });
const allSystems = d => [...d.systems, ...d.themes, ...d.looks];
const hex6 = v => /^#[0-9a-fA-F]{6}$/.test(v) ? v : "#000000";
function colourRow(group, k, v) {
  return `<label class="tcol">${esc(k)}<span><input type="color" data-tc="${group}.${k}" value="${hex6(v)}" aria-label="${esc(k)} picker"><input type="text" data-tt="${group}.${k}" value="${esc(v)}" spellcheck="false" aria-label="${esc(k)} ${group === "dark" ? "(dark) " : ""}value"></span></label>`;
}
function tuner(d) {
  if (!tune) return `<div class="doit"><label for="t-base">Start from</label><select id="t-base">${allSystems(d).map(s => `<option value="${esc(s.name)}"${s.name === d.chosen ? " selected" : ""}>${esc(s.name)}</option>`).join("")}</select><button class="b" id="t-start">Tune this look</button></div>`;
  const t = tune.tokens, tk = (k, label, list) => `<label class="tcol">${label}<input type="text" list="${list}" data-tt="tokens.${k}" value="${esc(t[k])}" spellcheck="false"></label>`;
  return `<p class="mute">Change anything, watch the samples, then save. Saving is free. Preview afterwards to see it on your own screens.</p>
  <div class="tune">
    <div class="tgrid"><h3>Colours</h3>${LOOK_COLOURS.map(k => colourRow("tokens", k, t[k])).join("")}</div>
    <div class="tgrid"><h3>Type and shape</h3>${tk("font-display", "Headings", "t-fonts")}${tk("font-body", "Text", "t-fonts")}${tk("radius", "Corner radius", "t-len")}${tk("border", "Border width", "t-len")}
      <datalist id="t-fonts">${LOOK_FONTS.map(f => `<option value="${esc(f)}">`).join("")}</datalist><datalist id="t-len"><option value="0px"><option value="4px"><option value="8px"><option value="14px"><option value="1px"><option value="2px"><option value="3px"></datalist></div>
    <div class="tgrid"><h3>Dark colours</h3>${tune.dark ? LOOK_COLOURS.map(k => colourRow("dark", k, tune.dark[k])).join("") + `<button class="b small" id="t-nodark">Remove the dark palette</button>` : `<p class="mute">No dark palette. People whose device is dark will see the light one.</p><button class="b small" id="t-adddark">Add a dark palette</button>`}</div>
    <div class="tsamples">${sampleBox(Object.entries(t).map(([k, v]) => `--s-${k}:${v}`).join(";"))}${tune.dark ? sampleBox(Object.entries({...t, ...tune.dark}).map(([k, v]) => `--s-${k}:${v}`).join(";"), " dk") : ""}</div>
  </div>
  <div class="doit"><label for="t-name">Name</label><input id="t-name" value="${esc(tune.name)}" maxlength="40" placeholder="my-look"><button class="b go" id="t-save">Save this look</button><button class="b" id="t-cancel">Cancel</button><span class="mute" id="t-msg" role="status"></span></div>`;
}
function looksPanel(d) {
  const made = new Set(d.looks.map(l => l.style));
  const styleBtns = styleList.map(s => `<div class="stylerow"><b>${esc(s.name)}</b><span class="mute">${esc(s.feel || "")}</span><button class="b small" data-lookfrom="${esc(s.name)}">${made.has(s.name) ? "Write another look" : "Write a look"}</button></div>`).join("");
  return `<p class="mute">The look belongs here, not on a single screen. Each button asks Claude to read that style and write a look for your app (this uses Claude, and costs about as much as one screen redesign). It changes nothing in your project. Then preview several and compare them above.</p>
  ${styleBtns || `<p class="mute">Loading the styles.</p>`}
  ${styleList.length ? `<div class="doit"><button class="b" id="look-all">Write a look from every style</button><span class="mute">Six jobs, one after another.</span></div>` : ""}
  ${d.looks.length ? `<h3>Your looks</h3><div class="syscards">${d.looks.map(l => sysCard({...l, why: (l.style ? "From " + l.style + ". " : "") + (l.why || "")}, d, `<button class="b small" data-looktune="${esc(l.name)}">Tune</button><button class="b small" data-lookdel="${esc(l.name)}" aria-label="Delete ${esc(l.name)}">Delete</button>`)).join("")}</div>` : ""}
  <h3>Tune by hand</h3>${tuner(d)}`;
}
function bindLooks(el, d) {
  const q = s => el.querySelector(s);
  el.querySelectorAll("[data-lookfrom]").forEach(b => { b.onclick = () => { folds.looks = true; runJob("look", {style: b.dataset.lookfrom}, b); }; });
  if (q("#look-all")) q("#look-all").onclick = async () => { folds.looks = true; for (const s of styleList) { try { await send("/api/jobs", {kind: "look", style: s.name}); } catch (e) { /* already queued */ } } pollJobs(); };
  const start = name => { const s = allSystems(d).find(x => x.name === name); if (!s) return; tune = {name: name.replace(/^(look-|hallmark-)/, "") + "-tuned", tokens: {...s.tokens}, dark: s.dark ? {...s.dark} : null}; folds.looks = true; renderDesign(); };
  if (q("#t-start")) q("#t-start").onclick = () => start(q("#t-base").value);
  el.querySelectorAll("[data-looktune]").forEach(b => { b.onclick = () => start(b.dataset.looktune); });
  el.querySelectorAll("[data-lookdel]").forEach(b => { b.onclick = async () => { if (!(await ask("Delete " + b.dataset.lookdel + "?", "The look and its previews are removed. Your project is not touched.", "Delete"))) return; try { await send("/api/design/look/delete", {name: b.dataset.lookdel}); } catch (e) { alert(e.message); return; } loadDesign(); }; });
  if (!tune) return;
  const set = (path, v) => { const [g, k] = path.split("."); (g === "dark" ? tune.dark : tune.tokens)[k] = v; };
  el.querySelectorAll("[data-tt]").forEach(i => { i.onchange = () => { set(i.dataset.tt, i.value.trim()); renderDesign(); }; });
  el.querySelectorAll("[data-tc]").forEach(i => { i.onchange = () => { set(i.dataset.tc, i.value); renderDesign(); }; });
  if (q("#t-adddark")) q("#t-adddark").onclick = () => { tune.dark = Object.fromEntries(LOOK_COLOURS.map(k => [k, tune.tokens[k]])); renderDesign(); };
  if (q("#t-nodark")) q("#t-nodark").onclick = () => { tune.dark = null; renderDesign(); };
  q("#t-name").onchange = e => { tune.name = e.target.value.trim(); };
  q("#t-cancel").onclick = () => { tune = null; renderDesign(); };
  q("#t-save").onclick = async () => {
    tune.name = q("#t-name").value.trim().toLowerCase();
    const slug = tune.name.replace(/^look-/, "");
    try { await send("/api/design/look", {name: "look-" + slug, feel: "tuned by hand", tokens: tune.tokens, ...(tune.dark ? {dark: tune.dark} : {})}); } catch (e) { q("#t-msg").textContent = e.message; return; }
    tune = null; folds.looks = true; loadDesign();
  };
}
