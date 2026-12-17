// Drawing on a screenshot: pen, boxes and arrows, saved as a picture Claude reads together with what you meant.
const draw2 = {tool: "pin", shapes: [], cur: null};
function zoomCanvas() {
  const img = $("zoom-img"), cv = $("zoom-canvas");
  if (cv.width !== img.clientWidth || cv.height !== img.clientHeight) { cv.width = img.clientWidth; cv.height = img.clientHeight; }
  return cv;
}
function paintShapes(ctx, w, h, lw, shapes) {
  ctx.clearRect(0, 0, w, h);
  ctx.strokeStyle = getComputedStyle(document.documentElement).getPropertyValue("--pin").trim() || "#d33";
  ctx.lineWidth = lw; ctx.lineCap = "round"; ctx.lineJoin = "round";
  for (const sh of shapes) {
    ctx.beginPath();
    if (sh.t === "pen") { sh.p.forEach(([x, y], i) => { i ? ctx.lineTo(x * w, y * h) : ctx.moveTo(x * w, y * h); }); }
    else if (sh.t === "box") { ctx.rect(sh.a[0] * w, sh.a[1] * h, (sh.b[0] - sh.a[0]) * w, (sh.b[1] - sh.a[1]) * h); }
    else { const [x0, y0, x1, y1] = [sh.a[0] * w, sh.a[1] * h, sh.b[0] * w, sh.b[1] * h], ang = Math.atan2(y1 - y0, x1 - x0), L = lw * 5; ctx.moveTo(x0, y0); ctx.lineTo(x1, y1); ctx.moveTo(x1 - L * Math.cos(ang - 0.45), y1 - L * Math.sin(ang - 0.45)); ctx.lineTo(x1, y1); ctx.lineTo(x1 - L * Math.cos(ang + 0.45), y1 - L * Math.sin(ang + 0.45)); }
    ctx.stroke();
  }
}
function repaint() { $("z-save").hidden = !draw2.shapes.length; const cv = zoomCanvas();paintShapes(cv.getContext("2d"), cv.width, cv.height, 3, draw2.cur ? [...draw2.shapes, draw2.cur] : draw2.shapes); }
function setTool(t) {
  draw2.tool = t;
  document.querySelectorAll("#zoom [data-tool]").forEach(b => b.setAttribute("aria-pressed", String(b.dataset.tool === t)));
  $("zoom-canvas").style.pointerEvents = t === "pin" ? "none" : "auto"; $("zoom-canvas").style.cursor = t === "pin" ? "default" : "crosshair";
}
document.querySelectorAll("#zoom [data-tool]").forEach(b => { b.onclick = () => setTool(b.dataset.tool); });
function setZoom(z) {
  $("zoom").classList.toggle("actual", z === "actual");
  document.querySelectorAll("#zoom [data-zoom]").forEach(b => b.setAttribute("aria-pressed", String(b.dataset.zoom === z)));
  repaint();
}
document.querySelectorAll("#zoom [data-zoom]").forEach(b => { b.onclick = () => setZoom(b.dataset.zoom); });
window.addEventListener("resize", () => { if ($("zoom").open) repaint(); });
$("z-undo").onclick = () => { draw2.shapes.pop(); repaint(); };
$("z-clear").onclick = () => { draw2.shapes = []; repaint(); };
const at = ev => { const r = $("zoom-canvas").getBoundingClientRect(); return [Math.min(1, Math.max(0, (ev.clientX - r.left) / r.width)), Math.min(1, Math.max(0, (ev.clientY - r.top) / r.height))]; };
$("zoom-canvas").onpointerdown = ev => { $("zoom-canvas").setPointerCapture(ev.pointerId); const p = at(ev); draw2.cur = draw2.tool === "pen" ? {t: "pen", p: [p]} : {t: draw2.tool, a: p, b: p}; };
$("zoom-canvas").onpointermove = ev => { if (!draw2.cur) return; const p = at(ev); if (draw2.cur.t === "pen") draw2.cur.p.push(p); else draw2.cur.b = p; repaint(); };
$("zoom-canvas").onpointerup = () => { if (draw2.cur) { draw2.shapes.push(draw2.cur); draw2.cur = null; repaint(); } };
const closeZoom = async () => { if (!draw2.shapes.length || await ask("Discard your drawing?", "What you drew on this screenshot will be lost.", "Discard")) $("zoom").close(); };
$("z-close").onclick = closeZoom;
$("zoom").addEventListener("cancel", ev => { ev.preventDefault(); closeZoom(); }); // Esc
$("zoom").addEventListener("close", () => { draw2.shapes = []; draw2.cur = null; $("z-save").hidden = true; setTool("pin"); setZoom("fit"); $("z-note").value = ""; $("z-status").textContent = ""; });
$("zoom-img").addEventListener("load", () => { repaint(); });
// drawn returns the screenshot with the drawing on it as a PNG (base64), or null when there is nothing yet.
function drawn() {
  const img = $("zoom-img");
  const c = document.createElement("canvas"); c.width = img.naturalWidth; c.height = img.naturalHeight;
  const ctx = c.getContext("2d"); ctx.drawImage(img, 0, 0);
  const layer = document.createElement("canvas"); layer.width = c.width; layer.height = c.height;
  paintShapes(layer.getContext("2d"), c.width, c.height, Math.max(4, Math.round(c.width / 250)), draw2.shapes); ctx.drawImage(layer, 0, 0);
  return c.toDataURL("image/png").split(",")[1];
}
// Save drawing keeps it as a point for building looks. Discuss and Add to the queue hand the picture (drawn on, if you drew) and your words to Aside instead.
async function zoomToAside(to) {
  const note = $("z-note").value.trim();
  if (to === "queue" && !note) { $("z-status").textContent = "Say what should change first."; return; }
  try {
    let images = zoomParts.map(p => shotPath(p.file));
    if (draw2.shapes.length) images = [(await send("/api/annotations", {file: zoomFile, note, png: drawn(), attach: true})).path];
    if (!asideUrl) { $("z-status").textContent = "Aside is not running."; return; }
    $("zoom").close(); toAside(to, note, images);
  } catch (e) { $("z-status").textContent = e.message; }
}
$("z-chat").onclick = () => zoomToAside("chat");
$("z-queue").onclick = () => zoomToAside("queue");
$("z-save").onclick = async () => {
  const note = $("z-note").value.trim();
  if (!draw2.shapes.length && !note) { $("z-status").textContent = "Draw something or say what you mean first."; return; }
  const png = drawn();
  try { await send("/api/annotations", {file: zoomFile, note, png}); $("z-status").textContent = "Saved. Claude reads it when you design this screen."; draw2.shapes = []; repaint(); $("z-note").value = ""; claims = (await (await fetch("/api/claims")).json()).claims; loadClaims(); loadReview(); }
  catch (e) { $("z-status").textContent = e.message; }
};

// Freshness: say when the app's files changed after the last capture, so the pictures and readings may be old.
function loadFresh() {
  fetch("/api/fresh").then(r => r.json()).then(d => {
    // said beside the capture button, where it cannot be dismissed; the bell lists it too
    const names = d.changed ? d.files.slice(0, 4).join(", ") + (d.total > 4 ? ` and ${d.total - 4} more` : "") : "";
    const text = d.changed ? `<b>Your app changed since the last capture</b> <span class="mute">(${d.total} file${d.total === 1 ? "" : "s"}: ${esc(names)}). The screenshots and what Claude wrote about them may be out of date.</span>` : "";
    $("capstale").hidden = !d.changed; $("capstale").innerHTML = text;
    if (!d.changed) { notice("stale", null, null); return; }
    notice("stale", null, text, "The app changed since the last capture", "The screenshots and what Claude wrote about them may be out of date.", "Go to capture", goCapture);
  });
}
loadFresh(); setInterval(loadFresh, 20000); window.addEventListener("focus", loadFresh);
