function loadMap() { fetch("/api/map").then(r => r.json()).then(d => { $("map").innerHTML = d.map.length ? d.map.map(m => `<li><b>${esc(m.name)}</b> (${esc(m.devices.join(", "))}): ${esc(m.how)}${m.skipped ? ` <span class="tag low">skipped: ${esc(m.skipped)}</span>` : ""}</li>`).join("") : "<li class='mute'>No click-through screens yet. Capture with a flow to see how each screen is reached.</li>"; }); }
let ideas = null; // the last flow reviews, mock-ups and screens fetched
const buildErr = {}; // look name -> why it could not be queued, kept across redraws
function loadIdeas() {
  Promise.all(["/api/features", "/api/mockups", "/api/review"].map(p => fetch(p).then(r => r.json()))).then(([{features}, d, {units}]) => { ideas = {features, d, units}; drawIdeas(); });
}
function fitViews() { document.querySelectorAll("#features .view, #mockups .view").forEach(v => { const k = v.clientWidth / +v.dataset.w; v.style.height = (+v.dataset.h * k) + "px"; v.firstElementChild.style.transform = `scale(${k})`; }); }
window.onresize = fitViews;
function drawIdeas() {
    if (!ideas) return;
    const {features, d, units} = ideas;
    const label = lookLabel;
    const chosen = new Set(claims.filter(c => c.kind === "redesign" && /^mockup: /.test(c.evidence || "")).map(c => c.evidence.slice(8)));
    const phone = $("mockups").dataset.view === "phone";
    const view = (n, title) => `<div class="view" data-w="${phone ? 390 : 1440}" data-h="${phone ? 844 : 900}"><iframe src="/mockups/${encodeURIComponent(n)}.html" sandbox tabindex="-1" title="${esc(title)}" width="${phone ? 390 : 1440}" height="${phone ? 844 : 900}"></iframe></div>`;
    const full = n => `<a class="b" href="/mockups/${encodeURIComponent(n)}.html" target="_blank" rel="noopener">Open full size</a>`;
    // A flow review's screens are the mock-ups named <slug>--step-N; they are shown with the review, not as a screen's looks.
    const review = f => {
      const steps = d.mockups.filter(n => n.startsWith(f.slug + "--step-")).sort((a, b) => a.localeCompare(b, undefined, {numeric: true}));
      return `<h3>${esc(f.title)}${f.old ? ` (${esc(f.date)}, written before the current screens)` : ""}</h3>` + (steps.length ? `<div class="mockgrid">${steps.map((n, i) => `<figure class="tile"><figcaption><b>Step ${i + 1}</b>${full(n)}</figcaption>${view(n, `${f.title}, step ${i + 1}`)}</figure>`).join("")}</div>${f.old ? "" : `<div class="doit"><button class="b" data-flow="${esc(f.slug)}">Make this change</button></div>`}` : "") + `<details><summary>Steps, pain points and proposals</summary><pre style="white-space:pre-wrap;font:inherit">${esc(f.text)}</pre></details>`;
    };
    const old = features.filter(f => f.old);
    const flows = (features.length > old.length ? features.filter(f => !f.old).map(review).join("") : old.length ? "<p class='mute'>No current reviews.</p>" : "<p class='mute'>None yet. Ask Claude to run <code>/fitting-room:design feature</code> for a feature you mark.</p>")
      + (old.length ? `<details id="old-reviews"><summary>Earlier reviews</summary>${old.map(review).join("")}</details>` : "");
    if ($("old-link")) $("old-link").hidden = !old.length;
    if ($("features").flows !== flows) { // redraw only on a change, so an opened note stays open
      $("features").innerHTML = $("features").flows = flows;
      if ($("old-reviews")) $("old-reviews").ontoggle = fitViews; // mock-ups have no width while the fold is closed
      $("features").querySelectorAll("[data-flow]").forEach(b => { b.onclick = async () => { if (await ask("Make this change?", "Claude will edit your project's files on your open Fitting Room branch (or a new one) to make this change. Nothing is merged or pushed.", "Make this change")) runJob("apply", {confirm: true, screen: b.dataset.flow}, b); }; });
    }
    const away = new Set(d.archived || []), looks = d.mockups.filter(n => !/--step-\d+$/.test(n));
    const u = units.find(x => x.key === rv.key);
    const here = looks.filter(n => u && u.mockups.includes(n));
    const loose = looks.filter(n => !units.some(x => x.mockups.includes(n))); // named after no screen: still shown, so none is lost
    const mine = here.filter(n => !away.has(n)), other = loose.filter(n => !away.has(n)), put = here.concat(loose).filter(n => away.has(n));
    const pending = new Set(claims.filter(c => c.kind === "redesign" && /^mockup: /.test(c.evidence || "") && c.status !== "done").map(c => c.evidence.slice(8)));
    const lookClaims = status => new Set(claims.filter(c => c.kind === "redesign" && /^mockup: /.test(c.evidence || "") && status.includes(c.status)).map(c => c.evidence.slice(8)));
    const queued = lookClaims(["queued"]), built = lookClaims(["queued", "done"]); // a choice not queued yet (failed, or taken back) can be pressed again
    const grid = l =>`<div class="mockgrid">` + l.map(n => `<figure class="tile${chosen.has(n) ? " chosen" : ""}"><figcaption><b>${esc(label(n))}</b><button class="b" data-choose="${esc(n)}" ${built.has(n) ? "disabled" : ""}>${built.has(n) ? "Chosen" : "Build this design"}</button>${queued.has(n) ? '<span class="mute" role="status">Queued in Aside: build this design.</span>' : ""}${buildErr[n] ? `<span class="mute" role="alert">${esc(buildErr[n])}</span>` : ""}${pending.has(n) ? `<button class="b" data-apply="${esc(n)}">Apply to my project</button>` : ""}<button class="b" data-more="${esc(n)}">More like this</button><button class="b" data-archive="${esc(n)}">Archive</button>${full(n)}</figcaption>${view(n, "Mock-up " + label(n))}</figure>`).join("") + "</div>";
    const html = (mine.length || other.length ? `<p class="mute">View: <select id="mockview" aria-label="Mock-up view"><option value="desktop"${phone ? "" : " selected"}>Desktop</option><option value="phone"${phone ? " selected" : ""}>Phone</option></select> Pick the one you like, or ask for more like it.</p><p class="mute">Build this design queues the change. You still press Send in Aside.</p>` : "")
      + (mine.length ? grid(mine) : "<p class='mute'>No designs for this screen yet.</p>")
      + (other.length ? `<h3>Other designs</h3>${grid(other)}` : "")
      + (put.length ? `<details><summary>Archived (${put.length})</summary><ul class="plain">${put.map(n => `<li class="doit"><b>${esc(label(n))}</b><button class="b small" data-restore="${esc(n)}">Restore</button>${full(n)}</li>`).join("")}</ul></details>` : "");
    $("b-go").disabled = !u;
    const bf = $("build-fold"), bk = rv.key + (mine.length ? "+" : "");
    if (bf.dataset.k !== bk) { bf.dataset.k = bk; bf.open = !mine.length; } // only on a new screen or its first design, so your choice stays
    drawPick();
    const box = $("mockups");
    if (box.html !== html) { // redraw only on a change, so the previews do not reload
      box.innerHTML = box.html = html;
      const sel = $("mockview"); if (sel) sel.onchange = () => { box.dataset.view = sel.value; drawIdeas(); };
      box.querySelectorAll("[data-choose]").forEach(el => el.onclick = async () => {
        const n = el.dataset.choose, target = rv.key; el.disabled = true; delete buildErr[n];
        try {
          const made = claims.find(c => c.kind === "redesign" && c.evidence === "mockup: " + n && c.status === "open") || await send("/api/claims", {kind: "redesign", text: "Chosen: " + label(n), evidence: "mockup: " + n});
          await makeChange(made.id, target);
        } catch (err) { buildErr[n] = err.message; el.disabled = false; }
        await loadClaims(); drawIdeas();
      });
      box.querySelectorAll("[data-archive],[data-restore]").forEach(el => el.onclick = async () => { try { await send("/api/mockups/archive", {name: el.dataset.archive || el.dataset.restore, archived: !!el.dataset.archive}); loadIdeas(); } catch (err) { showErr(el, err.message); } });
      box.querySelectorAll("[data-apply]").forEach(el => el.onclick = async () => { if (await ask("Apply this design?", "Claude will edit your project's files on your open Fitting Room branch (or a new one) to apply this design. Nothing is merged or pushed.", "Apply to my project")) runJob("apply", {confirm: true, screen: el.dataset.apply}, el); });
      box.querySelectorAll("[data-more]").forEach(el => el.onclick = async () => { const n = el.dataset.more; try { await send("/api/claims", {kind: "redesign", text: "More like: " + label(n), evidence: "more: " + n}); loadClaims(); el.textContent = "Asked. Run /fitting-room:design screen"; el.disabled = true; } catch (err) { showErr(el, err.message); } });
    }
    drawTabs();
}
function lookLabel(n) { const [screen, style] = n.split("--"); return style ? `${screen} (${style.replace(/-v(\d+)$/, " variation $1")} style)` : screen; }
// Two tabs per screen: Review, and Redesign with its count of designs.
function drawTabs() {
  const tabs = $("rv-tabs"); if (!tabs) return;
  const units = ideas ? ideas.units : [], looks = ideas ? ideas.d.mockups.filter(n => !/--step-\d+$/.test(n) && !(ideas.d.archived || []).includes(n)) : [];
  const u = units.find(x => x.key === rv.key), mine = u ? looks.filter(n => u.mockups.includes(n)).length : 0;
  // no picture (App-wide) means nothing to redesign; designs it already has stay reachable
  const can = !u || u.desktop || u.phone || mine, tab = can ? rv.tab : "review";
  tabs.innerHTML = [["review", "Review"], ...(can ? [["looks", `Redesign (${mine})`]] : [])].map(([k, t]) => `<button class="stepbtn" data-tab="${k}" aria-current="${tab === k}">${t}</button>`).join("");
  tabs.querySelectorAll("button").forEach(b => { b.onclick = () => { rv.tab = b.dataset.tab; drawTabs(); }; });
  $("rv-main").hidden = tab !== "review"; $("rv-looks").hidden = tab !== "looks";
  fitViews();
}
function loadApplied() { fetch("/api/applied").then(r => r.json()).then(d => {
  $("apply-box").hidden = !d.open && !d.kept;
  if (!d.open) {
    if (!d.kept) return;
    $("applied").innerHTML = `<p>The last change you kept, <code>${esc(d.kept.branch)}</code>, is on <code>${esc(d.kept.base)}</code>.</p><div class="doit"><button class="b" id="ap-revert">Revert it</button></div>`;
    $("ap-revert").onclick = async () => { if (!await ask("Revert the kept change?", `This adds a new commit on ${d.kept.base} that takes the change back. Nothing is pushed.`, "Revert it")) return; try { await send("/api/applied/revert", {}); loadApplied(); refreshAll(); } catch (e) { showErr($("ap-revert"), e.message); } };
    return;
  }
  $("apply-box").open = true;
  $("applied").innerHTML = `<p>Branch <code>${esc(d.branch)}</code>, started from <code>${esc(d.base)}</code>. Your <code>${esc(d.base)}</code> branch is untouched. To keep it: <code>git switch ${esc(d.base)} &amp;&amp; git merge ${esc(d.branch)}</code>. To drop it: <code>fitting-room apply undo</code>.</p><pre style="white-space:pre-wrap;overflow:auto;max-height:420px">${esc(d.diff || "No changes committed on the branch yet.")}</pre><div class="doit"><button class="b main" id="ap-keep">Keep these changes</button><button class="b" id="ap-undo">Undo all of it</button></div>`;
  $("ap-keep").onclick = async () => { if (!await ask(`Merge ${d.branch} into ${d.base}?`, `This changes your ${d.base} branch. Nothing is pushed.`, "Merge")) return; try { await send("/api/applied/merge", {}); loadApplied(); refreshAll(); } catch (e) { showErr($("ap-keep"), e.message); } };
  $("ap-undo").onclick = async () => { if (!await ask("Delete this branch?", `Delete ${d.branch} and everything on it? Your ${d.base} branch stays as it is.`, "Delete branch")) return; try { await send("/api/applied/undo", {}); loadApplied(); refreshAll(); } catch (e) { showErr($("ap-undo"), e.message); } };
}); }
// One line of counts beside Capture the app: how much was captured, and what changed since the capture before.
function loadChanged() { Promise.all(["/api/changed", "/api/screens", "/api/fresh"].map(u => fetch(u).then(r => r.json()))).then(([{diff: d}, sc, fr]) => {
  const pics = sc.screens.length, screens = new Set(sc.screens.map(s => s.page)).size;
  $("recapture").classList.toggle("main", !pics);
  if (!pics) { $("capline").textContent = ""; return; }
  const t = fr.capturedAt ? new Date(fr.capturedAt * 1000) : null, p = n => String(n).padStart(2, "0");
  const when = t ? `, captured ${t.getFullYear()}-${p(t.getMonth() + 1)}-${p(t.getDate())} ${p(t.getHours())}:${p(t.getMinutes())}` : "";
  $("capline").textContent = `${screens} screen${screens === 1 ? "" : "s"}, ${pics} picture${pics === 1 ? "" : "s"}${when}.` + (d.snapshot ? ` Since the previous capture: ${d.new.length} new, ${d.changed.length} changed, ${d.removed.length} gone.` : "");
}); }
function loadLog() { fetch("/api/readlog").then(r => r.json()).then(d => { $("readlog").innerHTML = (d.pending.length ? `<p class="mute">${d.pending.length} screen${d.pending.length === 1 ? "" : "s"} not read yet, or changed since: the next reading looks at only these.</p>` : `<p class="mute">Every screen has been read.</p>`) + (d.log.length ? `<ul>${d.log.map(e => `<li><b>${esc(e.screen)}</b> (${esc(e.at)}): ${esc(e.note)}</li>`).join("")}</ul>` : ""); }); }
function loadBrief() { fetch("/api/brief").then(r => r.json()).then(d => { const el = $("brief"); if (el.textContent !== d.brief) el.textContent = d.brief; $("brief-go").textContent = d.brief ? "Write it again" : "Write the brief"; }); }
$("brief-go").onclick = async () => { const had = !!$("brief").textContent; if (!had || await ask("Write the brief again?", "It replaces the saved brief, including any lines you had changed.", "Write it again")) runJob("brief", {confirm: had}, $("brief-go")); };
