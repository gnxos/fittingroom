// Review the screens one by one: the picture, what it is for, what was found, your note, and looks for just this screen.
const rv = {tab: "review", units: [], key: "", view: matchMedia("(max-width:700px)").matches ? "phone" : "desktop", theme: "light", asks: {}, sent: {}, showSent: {}}; // asks: unsent words per screen, kept across redraws; sent: screens whose note just went to Aside
const stem = f => f.replace(/-\d+(?=\.\w+$)/, ""); // the parts of one long screen share it
const screenUrl = f => "/screens/" + encodeURIComponent(f);
const partAt = (parts, y) => parts.find(p => y < p.top + p.h) || parts[parts.length - 1];
console.assert(partAt([{top: 0, h: .5}, {top: .5, h: .5}], .5).top === .5, "partAt");
// tall stacks the parts into one picture; spans says where each one landed.
async function tall(urls) {
  if (urls.length === 1) return {url: urls[0], spans: [{top: 0, h: 1}]};
  const imgs = await Promise.all(urls.map(async u => { const i = new Image(); i.src = u; await i.decode(); return i; }));
  const c = document.createElement("canvas"); c.width = Math.max(...imgs.map(i => i.naturalWidth)); c.height = imgs.reduce((n, i) => n + i.naturalHeight, 0);
  const ctx = c.getContext("2d"); let y = 0;
  const spans = imgs.map(i => { ctx.drawImage(i, 0, y); const span = {top: y / c.height, h: i.naturalHeight / c.height}; y += i.naturalHeight; return span; });
  return {url: c.toDataURL("image/png"), spans};
}
async function openZoom(file) {
  const same = data.screens.filter(s => stem(s.file) === stem(file)).sort((a, b) => a.part - b.part).map(s => s.file);
  let files = same.length ? same : [file], t;
  try { t = await tall(files.map(screenUrl)); } catch (e) { files = [file]; t = await tall([screenUrl(file)]); } // a part did not load: show the clicked one
  zoomParts = t.spans.map((s, k) => ({file: files[k], ...s})); zoomFile = files[0];
  $("zoom-img").src = t.url; if (window.drawPinsHook) window.drawPinsHook(); $("zoom").showModal();
}
async function saveReview(u, status, note, complete) { await send("/api/review", {key: u.key, status, note, complete}); }
function loadReview() {
  fetch("/api/review").then(r => r.json()).then(d => {
    rv.units = d.units;
    if (!rv.units.some(u => u.key === rv.key)) rv.key = (rv.units.find(u => u.status !== "done") || rv.units[0] || {}).key || "";
    $("rv-progress").textContent = d.total ? `${d.done} of ${d.total} screens reviewed` : "";
    const all = d.total > 0 && d.complete === d.total; // then there is nothing left to ask suggestions for
    $("scrdone").hidden = !all; document.querySelector("[data-job=suggest]").hidden = all;
    drawReview();
  });
}
function drawReview() {
  const list = $("rv-list"), main = $("rv-main");
  drawIdeas(); // the looks under the screen follow the one you are on
  const pick = $("rv-pick"), state = u => u.complete ? "complete" : u.status === "done" ? "reviewed" : u.status === "changed" ? "changed" : u.issues.length ? u.issues.length + " to decide" : "";
  const go = key => { rv.key = key; if (rv.tab === "all") rv.tab = "review"; drawReview(); };
  pick.innerHTML = rv.units.map(u => `<option value="${esc(u.key)}">${esc(u.name)}${state(u) ? ` (${state(u)})` : ""}</option>`).join("");
  pick.value = rv.key; pick.onchange = () => go(pick.value);
  if (!rv.units.length) { list.innerHTML = $("rv-head").innerHTML = "";main.innerHTML = `<p class="mute">No screens yet. Go to <b>1 Understand</b> and press <b>Capture the app</b>.</p>`; return; }
  list.innerHTML = rv.units.map(u => `<button class="b" data-key="${esc(u.key)}" title="${esc(u.name)}" aria-current="${u.key === rv.key}"><span>${esc(u.name)}</span>${u.complete ? `<span class="sysmark" role="img" aria-label="complete"></span>` : `<span class="mute">${state(u)}</span>`}</button>`).join("");
  list.querySelectorAll("button").forEach(b => { b.onclick = () => go(b.dataset.key); });
  const i = rv.units.findIndex(u => u.key === rv.key), u = rv.units[i], file = rv.view === "phone" && u.phone ? u.phone : u.desktop || u.phone;
  asidePage = u.key; if (!$("dock").hidden) syncAside();
  // every part of this screen for the chosen device and theme; the best single picture when there is none
  const mine = data.screens.filter(s => s.page === u.key && (rv.view === "all" || s.device === (rv.view === "phone" && u.phone ? "mobile" : "desktop")) && (rv.theme === "all" || s.theme === rv.theme));
  const shots = mine.length ? mine.map(s => s.file) : file ? [file] : [];
  const shotLabel = f => { const s = data.screens.find(x => x.file === f); return s ? `${s.device === "mobile" ? "Phone" : "Desktop"}, ${s.theme}` : f; };
  // the parts of one long screen (names ending -1, -2, -3) are one picture
  const pictures = {}, partNo = f => +(/-(\d+)\.\w+$/.exec(f) || [0, 0])[1];
  [...shots].sort((a, b) => partNo(a) - partNo(b)).forEach(f => (pictures[stem(f)] ||= []).push(f));
  const count = new Set(data.screens.filter(s => s.page === u.key).map(s => stem(s.file))).size; // every view and theme
  const any = file || data.screens.some(s => s.page === u.key); // any view or theme; App-wide has none
  const shotButton = f => `<button class="shot" data-shot="${esc(f)}" aria-label="Open ${esc(f)} to draw on it and pin what should change"><img src="/screens/${encodeURIComponent(f)}" alt="Screenshot of ${esc(u.name)}" loading="lazy"></button>`;
  $("rv-head").innerHTML = `<h2>${esc(u.name)}</h2><p class="mute">${esc(u.how)}</p>`;
  main.innerHTML = `${u.status === "changed" ? `<p class="warn">This screen looks different from when you reviewed it. Look at it again, then mark it reviewed.</p>` : ""}
    <div class="rvsplit${any ? "" : " nopic"}"><div><div class="doit"><button class="b" id="rv-prev"${i === 0 ? "disabled" : ""}>Previous</button><span class="mute">Screen ${i + 1} of ${rv.units.length}${any ? `, ${count} picture${count === 1 ? "" : "s"}` : ""}</span><button class="b" id="rv-next" ${i === rv.units.length - 1 ? "disabled" : ""}>Next</button>${any ? `<label for="rv-view" class="mute">View</label><select id="rv-view"><option value="desktop"${rv.view === "desktop" ? " selected" : ""}>Desktop</option><option value="phone"${rv.view === "phone" ? " selected" : ""}>Phone</option><option value="all"${rv.view === "all" ? " selected" : ""}>All</option></select><span style="white-space:nowrap"><label for="rv-theme" class="mute">Theme</label> <select id="rv-theme"><option value="light"${rv.theme === "light" ? " selected" : ""}>Light</option><option value="dark"${rv.theme === "dark" ? " selected" : ""}>Dark</option><option value="all"${rv.theme === "all" ? " selected" : ""}>All</option></select></span>` : ""}</div>
    ${!any ? "" : shots.length ? Object.values(pictures).map(p => `<p class="mute" style="margin:8px 0 4px;font-size:13px">${esc(shotLabel(p[0]))}</p>` + (p.length > 1 ? `<div class="parts">${p.map(shotButton).join("")}</div>` : shotButton(p[0]))).join("") +`<p class="mute">Click a picture to pin what should change.</p><div id="rv-history" hidden></div>` : `<p class="mute">No picture of this screen.</p>`}</div><div>
    ${u.purpose ? `<div class="card"><b>What this screen is for</b><p>${esc(u.purpose)}</p>${(u.actions || []).length ? `<ul>${u.actions.map(a => `<li>${esc(a)}</li>`).join("")}</ul>` : ""}</div>` : ""}
    <h2>Suggestions and faults here</h2>${u.issues.length ? (() => {
      const card = x => {
        const c = claims.find(k => k.id === x.id) || x, open = c.status === "open", editing = open && rv.editing === x.id;
        const inside = editing ? `<textarea rows="3" maxlength="600" aria-label="Suggested change">${esc(rv.draft)}</textarea><div class="ends"><button class="b small main" data-act="save-change">Save</button><button class="b small" data-act="cancel-change">Cancel</button></div>`
          : `${open ? '<button class="b small pen" data-act="reword">Edit</button>' : ""}<p>${c.change ? esc(c.change) : "No change written yet."}</p>${c.files ? `<p class="files">Files: ${esc(c.files.split(",").join(", "))}</p>` : ""}`;
        return `<div class="card claim found" data-id="${x.id}">
          <div>${esc(x.text.replace(/^Suggestion: (wording\.\s*)?(.)/i, (m, w, a) => a.toUpperCase()))}<span class="kind">${c.status === "queued" ? `<span class="tag">${noteLabel(c)}</span> ` : ""}<span class="tag">${c.kind === "fix" ? "Fault" : /^Suggestion: wording/i.test(x.text) ? "Wording" : "Suggestion"}</span></span></div>
          <details class="chg"${(rv.open ||= new Set()).has(x.id) ? " open" : ""}><summary>Suggested change</summary><div class="body">${inside}</div></details>
          ${open ? changeButtons(c).replace('<button class="b" data-act="dismiss">', (talking.has(x.id) ? '<button class="b" data-act="untalk">Back to list</button>' : '<button class="b" data-act="discuss">Discuss</button>') + '<button class="b" data-act="dismiss">') : changeButtons(c)}</div>`;
      };
      const isSent = x => { const s = (claims.find(k => k.id === x.id) || x).status; return s === "queued" || s === "done"; };
      const rest = u.issues.filter(x => !isSent(x)), sentList = u.issues.filter(isSent), shown = rv.showSent[u.key];
      const open = rest.filter(x => !talking.has(x.id)), talked = rest.filter(x => talking.has(x.id));
      return open.map(card).join("") + (talked.length ? `<details id="rv-talked"${rv.showTalk ? " open" : ""}><summary>In discussion (${talked.length})</summary>${talked.map(card).join("")}</details>` : "") + (sentList.length ? `<details id="rv-showsent"${shown ? " open" : ""}><summary>Sent to Aside (${sentList.length})</summary>${sentList.map(card).join("")}</details>` : "");
    })() : `<p class="mute">Nothing found on this screen yet.</p>`}
    <div class="doit" style="justify-content:flex-end"${u.complete ? " hidden" : ""}><button class="b${u.status === "done" ? "" : " main"}" id="rv-done">${u.status === "done" ? "Reviewed (undo)" : "Mark reviewed"}</button></div>
    ${u.understood ? `<div class="card"><b>What was understood about this screen</b>${u.understood.split(/\n+/).filter(l => l && !l.startsWith("# ")).map(l => `<p>${esc(l.replace(/\*\*/g, ""))}</p>`).join("")}</div>` : ""}
    <div class="card"><label for="rv-ask"><b>Ask for a change</b></label><p class="mute">The screenshot goes with it.</p><textarea id="rv-ask">${esc(rv.asks[u.key])}</textarea><div class="doit"><button class="b" id="rv-send">Send to Aside</button>${rv.sent[u.key] ? '<span class="mute" id="rv-sent" role="status">Sent to the Aside queue.</span>' : ""}</div></div>
    <div class="doit sysdone">${u.complete ? `<span class="sysmark" role="img" aria-label="complete"></span><button class="b small" id="rv-complete">Reopen</button>` : `<span class="mute">Happy with the look?</span><button class="b go" id="rv-complete">Mark complete</button>`}</div>
    </div></div>`;
  const first = shots.length ? pictures[stem(shots[0])] : [];
  if (shots.length) Promise.all(first.map(f => fetch("/api/history?file=" + encodeURIComponent(f)).then(r => r.json()))).then(hs => {
    const lists = hs.map(h => h.versions || []), all = lists.flat();
    const snapUrl = v => `/snapshots/${encodeURIComponent(v.snapshot)}/${encodeURIComponent(v.file)}`;
    // One look per snapshot in which any part changed; an unchanged part keeps its earlier picture.
    // shortcut: a part the page no longer had in a later snapshot is still shown there; compare all parts in snapshot.History if that matters.
    const vs = [...new Set(all.map(v => v.snapshot).filter(Boolean))].sort().map(s => ({label: all.find(v => v.snapshot === s).label, urls: lists.map(l => l.filter(v => v.snapshot && v.snapshot <= s).pop()).filter(Boolean).map(snapUrl)}));
    if (all.some(v => !v.snapshot)) vs.push({label: "now", now: true, urls: first.map(screenUrl)});
    else if (vs.length) vs[vs.length - 1].now = true;
    const box = $("rv-history");
    if (!box || vs.length < 2 || rv.key !== u.key) return;
    box.hidden = false;
    box.innerHTML = `<details><summary><b>History (${vs.length})</b></summary><ul class="plain" style="display:flex;gap:12px;margin:0;padding:8px 0;overflow-x:auto;max-width:960px;scroll-snap-type:x mandatory">${vs.map((v, k) => `<li style="list-style:none;margin:0;flex:0 0 150px;scroll-snap-align:start"><button type="button" data-k="${k}" class="shot" aria-label="Open the look from ${esc(v.label)} large"><img src="${v.urls[0]}" alt="" loading="lazy" style="display:block;width:150px;height:191px;object-fit:cover;object-position:top"></button><span class="mute" style="font-size:13px">${esc(v.label)}${v.now ? " (now)" : ""}</span></li>`).join("")}</ul>${u.key === "flow-02-screens" ? `<a class="b" style="line-height:32px" id="old-link" href="#old-reviews"${ideas && ideas.features.some(f => f.old) ? "" : " hidden"}>Earlier reviews</a>` : ""}</details>`;
    if ($("old-link")) $("old-link").onclick = e => { e.preventDefault(); const fold = $("old-reviews"); $("feat-box").open = fold.open = true; fold.scrollIntoView(); fold.firstElementChild.focus(); }; // the address hash holds the step, so it is left alone
    box.firstElementChild.ontoggle = e => { const ul = e.target.querySelector("ul"); if (e.target.open) ul.scrollLeft = ul.scrollWidth; }; // the latest look is last; scroll back one by one
    let at = 0;
    const show = k => { at = k; const v = vs[k]; tall(v.urls).catch(() => ({url: v.urls[0]})).then(t => { if (at === k) $("hist-img").src = t.url; }); $("hist-img").alt = "Look from " + v.label; $("hist").classList.toggle("actual", v.urls.length > 1);$("hist-date").textContent = `${v.label}${v.now && v.label !== "now" ? ", now" : ""} (${k + 1} of ${vs.length})`; $("hist-prev").disabled = k === 0; $("hist-next").disabled = k === vs.length - 1; };
    box.querySelectorAll("[data-k]").forEach(b => { b.onclick = () => { show(+b.dataset.k); $("hist").showModal(); }; });
    $("hist-prev").onclick = () => { if (at > 0) show(at - 1); };
    $("hist-next").onclick = () => { if (at < vs.length - 1) show(at + 1); };
    $("hist").onkeydown = e => { if (e.key === "ArrowLeft") { e.preventDefault(); $("hist-prev").click(); } else if (e.key === "ArrowRight") { e.preventDefault(); $("hist-next").click(); } };
  });
  $("rv-prev").onclick = async () => { rv.key = rv.units[i - 1].key; drawReview(); };
  $("rv-next").onclick = async () => { rv.key = rv.units[i + 1].key; drawReview(); };
  if ($("rv-talked")) $("rv-talked").ontoggle = e => { rv.showTalk = e.target.open; };
  if ($("rv-showsent")) $("rv-showsent").ontoggle = e => { rv.showSent[u.key] = e.target.open; };
  if (any) $("rv-view").onchange =e => { rv.view = e.target.value; drawReview(); };
  main.querySelectorAll("[data-id] [data-act]").forEach(b => { b.onclick = async () => {
    const id = b.closest("[data-id]").dataset.id, act = b.dataset.act;
    if (act === "openaside") return showDock(true);
    try {
      if (act === "reword") return reword(id);
      if (act === "cancel-change") { rv.editing = ""; return drawReview(); }
      // sending while still typing sends what is in the box
      if (rv.editing === id && ["save-change", "make", "discuss"].includes(act)) await saveChange(id);
      if (act === "save-change") return drawReview();
      if (act === "discuss") {
        const c = claims.find(k => k.id === id);
        if (!toAside("chat", `About this ${c.kind === "fix" ? "fault" : "suggestion"}: ${c.text}\nSuggested change: ${c.change || "none yet"}\nEvidence: ${c.evidence || "none"}\n\nMy question: `, file && [shotPath(file)])) showErr(b, "Aside is not running.");
        else { talk(id, true); drawReview(); }
        return;
      }
      if (act === "untalk") { talk(id, false); return drawReview(); }
      if (act === "make") await makeChange(id);
      else await send("/api/claims/" + id, act === "dismiss" ? {delete: true} : {status: act});
      await loadClaims(); loadReview();
    } catch (err) { showErr(b, err.message); }
  }; });
  main.querySelectorAll(".found").forEach(el => {
    const id = el.dataset.id, box = el.querySelector("textarea");
    const fold = el.querySelector("details");
    fold.ontoggle = () => { rv.open[fold.open ? "add" : "delete"](id); };
    if (el.querySelector(".pen")) fold.querySelector(".body").ondblclick = () => reword(id);
    if (box) { box.oninput = () => { rv.draft = box.value; }; box.onkeydown = ev => { if (ev.key === "Escape") { rv.editing = ""; drawReview(); } }; }
  });
  if (any) $("rv-theme").onchange =e => { rv.theme = e.target.value; drawReview(); };
  main.querySelectorAll("[data-shot]").forEach(b => { b.onclick = () => openZoom(b.dataset.shot); });
  $("rv-ask").oninput = e => { rv.asks[u.key] = e.target.value; rv.sent[u.key] = false; const s = $("rv-sent"); if (s) s.remove(); };
  $("rv-send").onclick = () => {
    const v = $("rv-ask").value.trim(); if (!v) return $("rv-ask").focus();
    if (!toAside("queue", v, file && [shotPath(file)])) return showErr($("rv-send"), "Aside is not running.");
    rv.asks[u.key] = ""; rv.sent[u.key] = true; $("rv-ask").value = ""; $("rv-send").after(Object.assign(document.createElement("span"), {id: "rv-sent", className: "mute", textContent: "Sent to the Aside queue."}));
  };
  $("rv-done").onclick = async () => { await saveReview(u, u.status === "done" ? "todo" : "done", u.note || ""); const nxt = rv.units[i + 1]; if (u.status !== "done" && nxt) rv.key = nxt.key; loadReview(); };
  // completing also counts as reviewed
  $("rv-complete").onclick = async () => { await saveReview(u, u.complete ? u.status : "done", u.note || "", !u.complete); loadReview(); };
}
// The suggested change is reworded in its box; what is saved there is what gets sent.
const talking = new Set(JSON.parse(localStorage.frDiscuss || "[]"));
function talk(id, on) { talking[on ? "add" : "delete"](id); localStorage.frDiscuss = JSON.stringify([...talking]); }
function reword(id) {
  rv.editing = id; rv.draft = claims.find(k => k.id === id).change || ""; (rv.open ||= new Set()).add(id); drawReview();
  const box = $("rv-main").querySelector(".chg textarea"); box.focus(); box.setSelectionRange(box.value.length, box.value.length);
}
async function saveChange(id) {
  const change = rv.draft.trim();
  await send("/api/claims/" + id, {change}); claims.find(k => k.id === id).change = change; rv.editing = "";
}
loadReview();
