// Looks: a design system made from one of the six styles (Claude writes it) or tuned by hand here (free).
let styleList = [], tune = null;
const LOOK_COLOURS = ["bg", "surface", "text", "muted", "line", "accent", "on-accent"];
const LOOK_FONTS = ["system-ui, sans-serif", "Georgia, serif", "'Inter', system-ui, sans-serif", "'IBM Plex Sans', system-ui, sans-serif", "'Fraunces', Georgia, serif", "'Space Grotesk', system-ui, sans-serif", "'DM Sans', system-ui, sans-serif", "'Literata', Georgia, serif", "'VT323', ui-monospace, monospace", "ui-monospace, monospace"];
fetch("/api/styles").then(r => r.json()).then(d => { styleList = d.styles || []; if (designData) renderDesign(); });
const EXTRA_COLOURS = ["success", "warning", "danger"];
// Contrast, as the WCAG formula gives it: 4.5 for text, 3 for large text and borders of controls.
const lum = h => { const c = [1, 3, 5].map(i => parseInt(h.slice(i, i + 2), 16) / 255).map(x => x <= .03928 ? x / 12.92 : ((x + .055) / 1.055) ** 2.4); return .2126 * c[0] + .7152 * c[1] + .0722 * c[2]; };
const contrast = (a, b) => { if (!/^#[0-9a-fA-F]{6}$/.test(a) || !/^#[0-9a-fA-F]{6}$/.test(b)) return 0; const [x, y] = [lum(a), lum(b)].sort((p, q) => q - p); return (x + .05) / (y + .05); };
const CHECKS = [["text", "bg", 4.5, "Text on the page"], ["text", "surface", 4.5, "Text on boxes"], ["muted", "bg", 4.5, "Quiet text on the page"], ["on-accent", "accent", 4.5, "Button text"], ["accent", "bg", 3, "Accent against the page"], ["line", "bg", 1.5, "Borders against the page"]];
function checksList(name, c) {
  const rows = CHECKS.map(([a, b, min, label]) => { const r = contrast(c[a], c[b]); return `<li class="${r >= min ? "pass" : "fail"}">${r >= min ? "✓" : "✗"} ${esc(label)}: ${r ? r.toFixed(1) : "?"}:1 (needs ${min})</li>`; }).join("");
  return `<div><b>${esc(name)}</b><ul class="checks">${rows}</ul></div>`;
}
// One colour in, a whole look out: tints for the page, ink for the text, the colour for buttons, states that stay readable. No Claude.
function hsl(h, s, l) { s /= 100; l /= 100; const a = s * Math.min(l, 1 - l), f = n => { const k = (n + h / 30) % 12; return l - a * Math.max(-1, Math.min(k - 3, 9 - k, 1)); }; return "#" + [f(0), f(8), f(4)].map(x => Math.round(x * 255).toString(16).padStart(2, "0")).join(""); }
function toHsl(hex) { const r = parseInt(hex.slice(1, 3), 16) / 255, g = parseInt(hex.slice(3, 5), 16) / 255, b = parseInt(hex.slice(5, 7), 16) / 255, mx = Math.max(r, g, b), mn = Math.min(r, g, b), l = (mx + mn) / 2, d = mx - mn; let h = 0; if (d) h = mx === r ? ((g - b) / d + (g < b ? 6 : 0)) : mx === g ? (b - r) / d + 2 : (r - g) / d + 4; return [h * 60, d ? d / (1 - Math.abs(2 * l - 1)) * 100 : 0, l * 100]; }
function readable(h, s, l, bg, min, dir) { let c = hsl(h, s, l); for (let i = 0; i < 40 && contrast(c, bg) < min; i++) c = hsl(h, s, l += dir); return c; }
function generate(seed, mode, shape, density) {
  const [h, s0] = toHsl(seed), tint = Math.min(s0, 40) * .3, part = dark => {
    const bg = hsl(h, tint, dark ? 9 : 98), surface = hsl(h, tint, dark ? 13 : 94), text = hsl(h, 12, dark ? 93 : 11);
    let accent = seed; for (let l = toHsl(seed)[2], i = 0; i < 40 && contrast(accent, bg) < 3; i++) accent = hsl(h, s0, l += dark ? 2 : -2);
    const white = "#ffffff", ink = "#111111", c = {bg, surface, text, muted: readable(h, 8, dark ? 68 : 38, bg, 4.5, dark ? 2 : -2), line: hsl(h, 10, dark ? 28 : 78), accent, "on-accent": contrast(white, accent) >= contrast(ink, accent) ? white : ink};
    [["success", 140], ["warning", 38], ["danger", 4]].forEach(([k, hue]) => { c[k] = readable(hue, 65, dark ? 62 : 32, bg, 4.5, dark ? 2 : -2); });
    return c;
  };
  const shapes = {sharp: ["0px", "none"], soft: ["6px", "0 1px 3px rgba(0,0,0,.15)"], round: ["14px", "0 4px 12px rgba(0,0,0,.15)"]}, dens = {compact: ["4px", "15px"], regular: ["8px", "16px"], airy: ["12px", "17px"]};
  const main = part(mode === "dark"), t = {...tune.tokens, ...main, radius: shapes[shape][0], shadow: shapes[shape][1], space: dens[density][0], "text-size": dens[density][1]};
  return {tokens: t, dark: mode === "light" ? part(true) : null};
}
const cssOf = (t, dark) => { const w = o => LOOK_ALL.filter(k => o[k]).map(k => `  --${k}: ${o[k]};`).join("\n"); return `:root {\n${w(t)}\n}\n` + (dark ? `@media (prefers-color-scheme: dark) {\n  :root {\n${w(dark).replace(/^ {2}/gm, "    ")}\n  }\n}\n` : ""); };
const LOOK_ALL = ["bg", "surface", "text", "muted", "line", "accent", "on-accent", ...EXTRA_COLOURS, "radius", "border", "shadow", "space", "text-size", "font-display", "font-body"];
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
    <div class="tgrid"><h3>From one colour</h3><p class="mute">Pick your brand colour. It writes the whole look, light and dark, with readable text. Then adjust anything.</p>
      <label class="tcol">Colour<input type="color" id="g-seed" value="${hex6(t.accent)}"></label>
      <label class="tcol">Mainly<select id="g-mode"><option value="light">Light (with a dark version)</option><option value="dark">Dark only</option></select></label>
      <label class="tcol">Corners<select id="g-shape"><option value="sharp">Sharp</option><option value="soft" selected>Soft</option><option value="round">Round</option></select></label>
      <label class="tcol">Spacing<select id="g-dens"><option value="compact">Compact</option><option value="regular" selected>Regular</option><option value="airy">Airy</option></select></label>
      <button class="b small" id="g-go">Write the look from this colour</button></div>
    <div class="tgrid"><h3>States</h3><p class="mute">Colours for success, warning and errors. Leave empty to skip.</p>${EXTRA_COLOURS.map(k => colourRow("tokens", k, t[k] || "")).join("")}</div>
    <div class="tgrid"><h3>Type and shape</h3>${tk("font-display", "Headings", "t-fonts")}${tk("font-body", "Text", "t-fonts")}${tk("radius", "Corner radius", "t-len")}${tk("border", "Border width", "t-len")}${tk("shadow", "Shadow", "t-shadow")}${tk("space", "Spacing unit", "t-len")}${tk("text-size", "Text size", "t-len")}
      <datalist id="t-shadow"><option value="none"><option value="0 1px 3px rgba(0,0,0,.15)"><option value="0 4px 12px rgba(0,0,0,.15)"><option value="4px 4px 0 #000000"></datalist>
      <datalist id="t-fonts">${LOOK_FONTS.map(f => `<option value="${esc(f)}">`).join("")}</datalist><datalist id="t-len"><option value="0px"><option value="4px"><option value="8px"><option value="14px"><option value="1px"><option value="2px"><option value="3px"></datalist></div>
    <div class="tgrid"><h3>Dark colours</h3>${tune.dark ? [...LOOK_COLOURS, ...EXTRA_COLOURS].map(k => colourRow("dark", k, tune.dark[k] || "")).join("") + `<button class="b small" id="t-nodark">Remove the dark palette</button>` : `<p class="mute">No dark palette. People whose device is dark will see the light one.</p><button class="b small" id="t-adddark">Add a dark palette</button>`}</div>
    <div class="tgrid"><h3>Is it readable?</h3>${checksList("Light", t)}${tune.dark ? checksList("Dark", {...t, ...tune.dark}) : ""}<p class="mute">Saving still works if a line fails, so you decide. Failing lines are hard for many people to read.</p></div>
    <div class="tsamples">${sampleBox(Object.entries(t).map(([k, v]) => `--s-${k}:${v}`).join(";"))}${tune.dark ? sampleBox(Object.entries({...t, ...tune.dark}).map(([k, v]) => `--s-${k}:${v}`).join(";"), " dk") : ""}</div>
  </div>
  <div class="doit"><label for="t-name">Name</label><input id="t-name" value="${esc(tune.name)}" maxlength="40" placeholder="my-look"><button class="b go" id="t-save">Save this look</button><button class="b" id="t-copy">Copy as CSS variables</button><button class="b" id="t-cancel">Cancel</button><span class="mute" id="t-msg" role="status"></span></div>`;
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
  q("#g-go").onclick = () => { const g = generate(q("#g-seed").value, q("#g-mode").value, q("#g-shape").value, q("#g-dens").value); tune.tokens = g.tokens; tune.dark = g.dark; renderDesign(); };
  q("#t-copy").onclick = async e => { try { await navigator.clipboard.writeText(cssOf(tune.tokens, tune.dark)); q("#t-msg").textContent = "Copied. Paste it into your stylesheet."; } catch { q("#t-msg").textContent = "Your browser would not allow copying."; } };
  q("#t-name").onchange = e => { tune.name = e.target.value.trim(); };
  q("#t-cancel").onclick = () => { tune = null; renderDesign(); };
  q("#t-save").onclick = async () => {
    tune.name = q("#t-name").value.trim().toLowerCase();
    const slug = tune.name.replace(/^look-/, "");
    try { await send("/api/design/look", {name: "look-" + slug, feel: "tuned by hand", tokens: tune.tokens, ...(tune.dark ? {dark: tune.dark} : {})}); } catch (e) { q("#t-msg").textContent = e.message; return; }
    tune = null; folds.looks = true; loadDesign();
  };
}
