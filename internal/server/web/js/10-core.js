let zoomFile = "", zoomParts = []; // zoomParts: where each part of a split screenshot sits in the opened picture, as fractions of its height
const TOKEN = "@@TOKEN@@";
const esc = t => String(t == null ? "" : t).replace(/[&<>"]/g, c => ({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]));
const $ = id => document.getElementById(id);
// ask: the in-page question that replaces confirm(); resolves true on the main button, false on Cancel or Esc. Focus starts on Cancel.
function ask(title, text, ok) {
  return new Promise(res => {
    const d = $("ask"); $("ask-title").textContent = title; $("ask-text").textContent = text; $("ask-ok").textContent = ok;
    d.returnValue = ""; d.onclose = () => res(d.returnValue === "ok");
    d.showModal(); $("ask-cancel").focus();
  });
}
// showErr: a muted line next to the button that caused the error, in place of alert().
function showErr(near, msg) {
  const n = near || $("work");
  let e = n.nextElementSibling; if (!e || !e.classList.contains("errline")) { e = document.createElement("span"); e.className = "errline mute"; e.setAttribute("role", "alert"); n.after(e); }
  e.textContent = msg;
}
