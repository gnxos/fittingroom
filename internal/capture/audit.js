async () => { await document.fonts.ready;
  const q = (s) => [...document.querySelectorAll(s)];
  const hasText = (e) => [...e.childNodes].some(n => n.nodeType === 3 && n.textContent.trim());
  const fam = {}, sizes = {};
  q('body *').forEach(e => { if (!hasText(e)) return; const cs = getComputedStyle(e);
    const f = cs.fontFamily.split(',')[0].trim().replace(/['"]/g,''); fam[f] = (fam[f]||0)+1; sizes[cs.fontSize] = (sizes[cs.fontSize]||0)+1; });
  const faces = [...document.fonts].map(f => ({family: f.family.replace(/['"]/g,''), weight: f.weight, status: f.status}));
  const icons = q('link[rel*="icon"], link[rel="manifest"], link[rel="apple-touch-icon"]').map(l => ({rel: l.rel, href: l.getAttribute('href')}));
  const meta = {}; q('meta[property^="og:"], meta[name^="twitter:"], meta[name="theme-color"], meta[name="description"]').forEach(m => meta[m.getAttribute('property') || m.getAttribute('name')] = m.content);
  const imgs = q('img').map(i => ({src: i.currentSrc || i.src, alt: i.getAttribute('alt'), w: i.naturalWidth, shownW: Math.round(i.getBoundingClientRect().width), broken: i.complete && i.naturalWidth === 0}));
  const colours = {}; q('body *').forEach(e => { const cs = getComputedStyle(e);
    [cs.color, cs.backgroundColor, cs.borderTopColor].forEach(c => { if (c && !/rgba\(0, 0, 0, 0\)/.test(c)) colours[c] = (colours[c]||0)+1; }); });
  const radii = {}; q('body *').forEach(e => { const r = getComputedStyle(e).borderTopLeftRadius; if (r && r !== '0px') radii[r] = (radii[r]||0)+1; });
  const emoji = (document.body.innerText.match(/[\u{1F300}-\u{1FAFF}\u{2600}-\u{27BF}]/gu) || []).length;
  const noFocus = q('a,button,input,select,textarea,[tabindex]').filter(e => { e.focus(); const cs = getComputedStyle(e); return document.activeElement === e && cs.outlineStyle === 'none' && cs.boxShadow === 'none'; }).length;
  // ---- more faults a person would notice: contrast, labels, tiny text, heading order ----
  const rgba = (c) => { let m = c.match(/^rgba?\(([^)]+)\)/); if (m) { const p = m[1].split(/[ ,\/]+/).filter(Boolean).map(Number); return {r: p[0], g: p[1], b: p[2], a: p.length > 3 ? p[3] : 1}; }
    m = c.match(/^color\(srgb ([^)]+)\)/); if (m) { const p = m[1].split(/[ \/]+/).filter(Boolean).map(Number); return {r: p[0]*255, g: p[1]*255, b: p[2]*255, a: p.length > 3 ? p[3] : 1}; }
    if (/^(oklch|oklab|lab|lch|color)\(/.test(c)) { try { const cv = document.createElement('canvas'); cv.width = cv.height = 1; const cx = cv.getContext('2d', {willReadFrequently: true}); cx.clearRect(0, 0, 1, 1); cx.fillStyle = c; cx.fillRect(0, 0, 1, 1); const d = cx.getImageData(0, 0, 1, 1).data; return {r: d[0], g: d[1], b: d[2], a: d[3] / 255}; } catch (e) { return null; } }
    return null; };
  const lum = ({r, g, b}) => { const f = (v) => { v /= 255; return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4); }; return 0.2126*f(r) + 0.7152*f(g) + 0.0722*f(b); };
  const bgOf = (e) => { for (let n = e; n; n = n.parentElement) { const c = rgba(getComputedStyle(n).backgroundColor); if (c && c.a > 0.5) return c; } return {r: 255, g: 255, b: 255, a: 1}; }; // approximation: ignores background images
  const seen = (e) => e.getClientRects().length > 0 && getComputedStyle(e).visibility !== 'hidden' && e.checkVisibility(); // a closed <details> still gives its content boxes
  let lowContrast = 0, tinyText = 0;
  q('body *').forEach(e => { if (!hasText(e) || !seen(e)) return; const cs = getComputedStyle(e), fg = rgba(cs.color), bg = bgOf(e), size = parseFloat(cs.fontSize);
    if (size < 11) tinyText++;
    if (!fg || fg.a < 0.5) return; const a = lum(fg), b = lum(bg), ratio = (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05), large = size >= 24 || (size >= 18.66 && parseInt(cs.fontWeight) >= 700);
    if (ratio < (large ? 3 : 4.5)) lowContrast++; });
  const named = (e) => (e.innerText || '').trim() || e.getAttribute('aria-label') || e.getAttribute('aria-labelledby') || e.getAttribute('title') || (e.labels && e.labels.length) || e.querySelector('img[alt]:not([alt=""])') || e.querySelector('svg title');
  const unlabelled = q('button, a[href], select, textarea, input:not([type=hidden])').filter(e => seen(e) && !named(e)).length;
  let headingSkips = 0, prev = 0; q('h1,h2,h3,h4,h5,h6').forEach(h => { const n = +h.tagName[1]; if (prev && n > prev + 1) headingSkips++; prev = n; });
  // ---- signs of a generic, machine-made look ----
  const hue = ({r, g, b}) => { r /= 255; g /= 255; b /= 255; const mx = Math.max(r, g, b), mn = Math.min(r, g, b), d = mx - mn; if (!d) return -1; const h = mx === r ? ((g - b) / d) % 6 : mx === g ? (b - r) / d + 2 : (r - g) / d + 4; return (h * 60 + 360) % 360; };
  let slopGradient = 0; q('body *').forEach(e => { const bi = getComputedStyle(e).backgroundImage; if (!/gradient\(/.test(bi)) return;
    const hs = (bi.match(/rgba?\([^)]+\)/g) || []).map(rgba).filter(Boolean).map(hue).filter(h => h >= 0); if (hs.length >= 2 && hs.every(h => h >= 200 && h <= 310) && Math.max(...hs) - Math.min(...hs) > 20) slopGradient++; });
  const radiusTotal = Object.values(radii).reduce((a, b) => a + b, 0), radiusTop = Math.max(0, ...Object.entries(radii).filter(([r]) => parseFloat(r) >= 12 && !r.includes('%') && parseFloat(r) < 500).map(([, n]) => n));
  const slopRounding = radiusTotal >= 12 && radiusTop / radiusTotal >= 0.85 ? 1 : 0;
  const stock = ['arial', 'helvetica', 'helvetica neue', 'times new roman', 'times', 'system-ui', '-apple-system', 'blinkmacsystemfont', 'segoe ui', 'roboto', 'sans-serif', 'serif', 'georgia', 'monospace', 'ui-sans-serif', 'ui-serif', 'inter', 'sf pro text'];
  const slopFonts = !faces.length && Object.keys(fam).length > 0 && Object.keys(fam).every(f => stock.includes(f.toLowerCase())) ? 1 : 0;
  // ---- rules a designer's checklist states in code terms ----
  let transitionAll = 0, trackedCaps = 0;
  q('body, body *').forEach(e => { const cs = getComputedStyle(e);
    if (cs.transitionProperty === 'all' && parseFloat(cs.transitionDuration) > 0) transitionAll++;
    if (hasText(e) && (cs.textTransform === 'uppercase' || cs.fontVariantCaps.includes('caps')) && parseFloat(cs.letterSpacing) > 0) trackedCaps++; });
  const middleDots = (document.body.innerText.match(/\S [\u00b7\u2022] \S/g) || []).length;
  const noClip = [document.documentElement, document.body].some(e => getComputedStyle(e).overflowX !== 'clip') ? 1 : 0;
  // ---- rules read from the page's own stylesheets ----
  const stockHex = new Set(['#6366f1', '#8b5cf6', '#7c3aed', '#4f46e5', '#0f172a', '#1e293b', '#3b82f6', '#a855f7', '#ec4899', '#2563eb', 'rgb(99, 102, 241)', 'rgb(139, 92, 246)', 'rgb(124, 58, 237)', 'rgb(79, 70, 229)', 'rgb(15, 23, 42)', 'rgb(30, 41, 59)', 'rgb(59, 130, 246)', 'rgb(168, 85, 247)', 'rgb(236, 72, 153)', 'rgb(37, 99, 235)']);
  let pureTokens = 0, zeroChromaTokens = 0, offScaleN = 0, allCss = '', anyToken = false, hasSelection = false;
  let pillSelectors = new Set(), radioTabs = 0, tipHover = false, tipFocus = false, pausedRule = false, autoRules = 0, vhHero = 0, rawSpace = 0, spaceTokens = false, borderShift = 0, stickyRules = 0, focusTransition = 0, literalColours = 0, literalFonts = 0, gridNoMin = 0, motionRules = 0, reducedRule = 0;
  const colourRe = /#[0-9a-f]{3,8}\b|rgba?\(|hsla?\(/i, tokenBlock = /^(:root|html)\b/;
  const walk = (rules) => { for (const r of rules) {
    if (r.type === 1) { // a style rule
      const isTokens = tokenBlock.test(r.selectorText), sel = r.selectorText;
      allCss += r.cssText;
      if (/::selection/.test(sel)) hasSelection = true;
      if ((parseFloat(r.style.borderTopLeftRadius) >= 999 || /^(9999|999)/.test(r.style.borderTopLeftRadius)) && !/btn|button|input|select|tag|badge|chip|pill|toggle|switch|avatar|dot/i.test(sel)) sel.split(',').forEach(x => pillSelectors.add(x.trim()));
      if (/input\[type=["']?radio["']?\]|\.(radio|tab-input|tab-radio)\b/i.test(sel) && /absolute|fixed/.test(r.style.position) && /^0(px|rem)?$/.test(r.style.top.trim())) radioTabs++;
      if (/tooltip|tip\b/i.test(sel) && /(\d{3,})ms|([1-9][\d.]*)s\b/.test(r.style.transitionDelay || '')) { if (/:hover/.test(sel)) tipHover = true; if (/:focus/.test(sel)) tipFocus = true; }
      if (/:hover|:focus|\[data-loop\]/.test(sel) && /paused/.test(r.style.animationPlayState)) pausedRule = true;
      if (/carousel|marquee|ticker|rotate|slider|scroll|auto/i.test(sel) && r.style.animationIterationCount === 'infinite') autoRules++;
      for (let i = 0; i < r.style.length; i++) { const prop = r.style[i], v = r.style.getPropertyValue(prop);
        if (prop.startsWith('--')) { if (prop.startsWith('--space')) spaceTokens = true; if (isTokens) { anyToken = true; const tv = v.trim().toLowerCase(); if (/^(#fff|#ffffff|#000|#000000|white|black|rgb\(255, ?255, ?255\)|rgb\(0, ?0, ?0\)|oklch\((100|0)%)/.test(tv.replace(/;.*$/, '')) && !/^#[0-9a-f]{4}$|^#[0-9a-f]{8}$/.test(tv)) pureTokens++; if (/^oklch\(\s*[\d.]+%?\s+0(\.0+)?\s/.test(tv)) zeroChromaTokens++; } continue; }
        if (/^(padding|margin|gap|row-gap|column-gap)/.test(prop) && !v.includes('var(')) for (const m of v.matchAll(/(-?\d+(\.\d+)?)px/g)) { const n = Math.abs(parseFloat(m[1])); if (n > 2 && n % 4 !== 0) offScaleN++; }
        if ((prop === 'height' || prop === 'min-height') && /\b\d+(\.\d+)?vh\b/.test(v)) vhHero++;
        if (!isTokens && /^(padding|margin|gap|row-gap|column-gap)/.test(prop) && /[1-9]\d*(\.\d+)?px/.test(v) && !v.includes('var(')) rawSpace++;
        if (/:focus/.test(r.selectorText) && prop === 'border-top-width') { const w = parseFloat(v); const base = [...rules].find(x => x.type === 1 && x.selectorText === r.selectorText.replace(/:focus(-visible)?/, '')); const bw = base && parseFloat(base.style.getPropertyValue('border-top-width')); if (w >= 0 && bw >= 0 && w !== bw) borderShift++; }
        if (!isTokens && colourRe.test(v) && !/^var\(/.test(v.trim())) literalColours++;
        if (!isTokens && (prop === 'font-family' || prop === 'font') && /["',]/.test(v) && !v.includes('var(')) literalFonts++;
        if (/:focus/.test(r.selectorText) && /^transition/.test(prop) && !/^(none|0s|initial)\b/.test(v.trim())) focusTransition++;
        if (prop === 'position' && v.trim() === 'sticky' && /^0(px)?$/.test(r.style.top)) stickyRules++;
        if (prop === 'grid-template-columns' && /\dfr\b/.test(v) && !v.includes('minmax(')) gridNoMin++;
        if ((prop === 'transition' || prop === 'transition-duration' || prop === 'animation' || prop === 'animation-name') && !/^(none|0s|initial)\b/.test(v.trim())) motionRules++; }
    } else if (r.type === 7) motionRules++; // @keyframes
    else if (r.type === 4) { if (/prefers-reduced-motion/.test(r.conditionText || r.media.mediaText)) reducedRule++; walk(r.cssRules); }
  } };
  for (const sh of document.styleSheets) { try { walk(sh.cssRules); } catch (e) { /* a stylesheet from another site cannot be read */ } }
  const noRadioGuard = ![...document.scripts].some(x => /preventScroll/.test(x.textContent));
  const radioTabsOut = noRadioGuard ? radioTabs : 0, tooltipDelay = tipHover && tipFocus ? 1 : 0, autoRotate = pausedRule ? 0 : autoRules;
  const inlineJs = [...document.scripts].filter(x => !x.src).map(x => x.textContent).join('\n');
  let fakeSend = 0;
  if (document.querySelector('form') && inlineJs && !/\bfetch\s*\(|XMLHttpRequest|sendBeacon|\.submit\s*\(\s*\)|axios|\$\.ajax/.test(inlineJs)) {
    const SUCCESS = /\b(sent|thanks|thank you|reserved|booked|on the list|subscribed|in touch|received|confirmed|ordered|chosen|on its way|signed up|all set|you're in|you are in|done)\b/i, NEG = /\b(not|nothing|no|never|isn't|wasn't|didn't|cannot|can't|failed|try again|soon)\b/i;
    for (const m of inlineJs.matchAll(/(["'`])((?:(?!\1)[^\\\n]|\\.){4,140})\1/g)) { const str = m[2], words = str.trim().split(/\s+/); if (words.length >= 2 && SUCCESS.test(words.slice(0, 4).join(' ')) && !NEG.test(str)) { fakeSend = 1; break; } }
  }
  const wordBlocks = q('body *').filter(e => hasText(e) && seen(e)).map(e => ({ y: e.getBoundingClientRect().top + scrollY, n: [...e.childNodes].filter(c => c.nodeType === 3).map(c => c.textContent.trim().split(/\s+/).filter(Boolean).length).reduce((a, b) => a + b, 0) }));
  const wordBudget = wordBlocks.some(b => wordBlocks.filter(c => c.y >= b.y && c.y < b.y + 900).reduce((a, c) => a + c.n, 0) > 80) ? 1 : 0;
  // ---- the remaining checklist gates that code can decide (Hallmark Reflex and Finish tiers) ----
  const X = {};
  const textEls = q('body *').filter(e => hasText(e) && seen(e));
  const csOf = (e) => getComputedStyle(e);
  const fam0 = (e) => csOf(e).fontFamily.split(',')[0].trim().replace(/['"]/g, '').toLowerCase();
  const heads = q('h1,h2,h3,h4');
  // 2b gradient text, 29 glow
  X.gradientText = q('body *').filter(e => { const c = csOf(e); return (c.webkitBackgroundClip === 'text' || c.backgroundClip === 'text') && /gradient\(/.test(c.backgroundImage); }).length;
  X.glow = q('body *').filter(e => { const c = csOf(e), a = rgba(c.backgroundColor); return (/blur\((\d+)px\)/.test(c.filter) && parseFloat((c.filter.match(/blur\((\d+)px\)/) || [])[1]) >= 30) || (/blur/.test(c.backdropFilter || c.webkitBackdropFilter || '') && a && a.a > 0 && a.a < 0.9); }).length;
  // 1 stock display font, 37 font families, 38ii italic display system, 64 mono as costume
  const stockDisplay = ['inter', 'roboto', 'open sans', 'poppins', 'lato', 'system-ui', '-apple-system', 'blinkmacsystemfont', 'segoe ui', 'arial', 'helvetica', 'helvetica neue', 'ui-sans-serif'];
  const h1 = document.querySelector('h1'); X.stockDisplayFont = h1 && stockDisplay.includes(fam0(h1)) ? 1 : 0;
  X.pillRadius = pillSelectors.size >= 5 ? 1 : 0;
  X.fontFamilies = Object.keys(fam).length > 3 ? 1 : 0;
  const hs = heads.filter(seen); X.italicDisplay = hs.length >= 2 && hs.every(h => csOf(h).fontStyle === 'italic') ? 1 : 0;
  X.monoCostume = textEls.filter(e => /mono|courier|consolas|menlo|monaco/.test(fam0(e)) && parseFloat(csOf(e).fontSize) <= 14 && !/^(CODE|PRE|KBD|SAMP|TEXTAREA|INPUT)$/.test(e.tagName) && !e.closest('code,pre,kbd,samp')).length;
  // 55b caps lockup, 75 strained text, 25 line length
  X.capsLockup = textEls.filter(e => { const c = csOf(e), fs = parseFloat(c.fontSize), lh = parseFloat(c.lineHeight); return c.textTransform === 'uppercase' && lh > 0 && lh / fs < 1.02 && e.getBoundingClientRect().height < lh * 1.5; }).length;
  X.strainedText = textEls.filter(e => { const c = csOf(e), fs = parseFloat(c.fontSize), lh = parseFloat(c.lineHeight); if (e.tagName === 'P' && fs < 12) return true; if (/^(BUTTON|A|LABEL|SPAN)$/.test(e.tagName) && fs < 11) return true; return e.tagName === 'P' && lh > 0 && lh / fs < 1.3 && e.getBoundingClientRect().height > lh * 2; }).length;
  X.proseMeasure = q('p').filter(e => { const t = (e.innerText || '').trim(); if (t.length < 200 || !seen(e)) return false; const rg = document.createRange(); rg.selectNodeContents(e); const lines = new Set([...rg.getClientRects()].filter(r => r.width > 0).map(r => Math.round(r.top / 4))).size; return lines > 1 && t.length / lines >= 88; }).length;
  // 3 card tells, 5 icon in a coin, 81 empty picture, 68 wireframe slots, 18 tiny slots, 82 counting device, 83 photo wall, 85 stock close
  X.iconCoin = q('svg').filter(v => { const p = v.parentElement; if (!p) return false; const c = csOf(p), r = p.getBoundingClientRect(); const a = rgba(c.backgroundColor); return r.width <= 72 && r.height <= 72 && parseFloat(c.borderTopLeftRadius) >= r.width / 4 && a && a.a > 0.05; }).length;
  const slots = q('[data-slot]'); X.emptyPicture = slots.filter(e => !e.querySelector('img,video,svg,canvas') && !(e.innerText || '').trim()).length + q('div').filter(e => { const r = e.getBoundingClientRect(); return r.width >= 300 && r.height >= 200 && /gradient\(/.test(csOf(e).backgroundImage) && !e.children.length && !(e.innerText || '').trim(); }).length;
  X.wireframeSlots = slots.filter(e => !e.querySelector('img,video,svg,canvas')).length > 5 ? 1 : 0;
  X.tinySlots = slots.filter(e => { const r = e.getBoundingClientRect(); return r.width < 40 || r.height < 40; }).length;
  X.countingDevice = q('body *').filter(e => { const k = [...e.children]; if (k.length < 24) return false; const key = (x) => { const r = x.getBoundingClientRect(); return Math.round(r.width) + 'x' + Math.round(r.height); }; return k.every(x => !(x.innerText || '').trim()) && new Set(k.map(key)).size === 1; }).length;
  const pageArea = document.documentElement.scrollWidth * document.documentElement.scrollHeight, imgArea = q('img,video').reduce((a, i) => { const r = i.getBoundingClientRect(); return a + r.width * r.height; }, 0);
  X.photoWall = pageArea > 0 && imgArea / pageArea > 0.33 ? 1 : 0;
  const lastSection = [...document.querySelectorAll('main > *, body > section')].pop(), foot = document.querySelector('footer');
  X.stockClose = [lastSection, foot].filter(Boolean).some(e => e.querySelector('input[type=email]') && e.querySelectorAll('input:not([type=hidden])').length <= 2) ? 1 : 0;
  X.glassOrbs = q('body *').filter(e => /radial-gradient/.test(csOf(e).backgroundImage) && e.getBoundingClientRect().width > 300 && !(e.innerText || '').trim()).length;
  // 47b device frame, 30b icon libraries
  X.deviceFrame = q('[class*=phone],[class*=laptop],[class*=device],[class*=iphone],[class*=macbook],[class*=bezel]').filter(e => e.getBoundingClientRect().width > 120).length;
  X.iconLibraries = (() => { const html = document.documentElement.outerHTML + allCss; return [/lucide/i, /phosphor|\bph-(bold|fill|light|duotone)/i, /font-?awesome|\bfa-(solid|regular|brands|light)\b/i, /feather-icons|\bfeather\b/i, /tabler-icons/i, /bootstrap-icons|\bbi-[a-z]/i, /material-icons|material-symbols/i].filter(r => r.test(html)).length > 1 ? 1 : 0; })();
  // 72 cramped box, 71 crowded head, 78 small section heads, 59 section gaps
  X.crampedBox = textEls.filter(e => { const c = csOf(e), r = e.getBoundingClientRect(), a = rgba(c.backgroundColor), fs = parseFloat(c.fontSize); if (r.width < 100 || r.height < 30 || e.tagName === 'BUTTON' || e.tagName === 'A' || e.tagName === 'INPUT') return false; const boxed = (a && a.a > 0.05) || parseFloat(c.borderLeftWidth) >= 2; return boxed && Math.min(parseFloat(c.paddingTop), parseFloat(c.paddingLeft)) < Math.max(8, 0.5 * fs); }).length;
  X.crowdedHead = heads.filter(h => { if (!seen(h) || h.tagName === 'H1') return false; const r = h.getBoundingClientRect(), prev = h.previousElementSibling, next = h.nextElementSibling; if (!prev || !next) return false; const above = r.top - prev.getBoundingClientRect().bottom, below = next.getBoundingClientRect().top - r.bottom; return above >= 0 && below >= 0 && above < below; }).length;
  const h2s = q('h2').filter(seen).map(h => parseFloat(csOf(h).fontSize)).sort((a, b) => a - b); X.smallSectionHeads = h2s.length >= 2 && h2s[Math.floor(h2s.length / 2)] < 40 ? 1 : 0;
  const secs = q('main > section, body > section, section').filter(seen), gaps = secs.slice(1).map((e, i) => e.getBoundingClientRect().top - secs[i].getBoundingClientRect().bottom); X.sectionGaps = secs.length >= 3 && (gaps.some(g => g >= 0 && g < 64) || new Set(gaps.map(g => Math.round(g))).size === 1) ? 1 : 0;
  // 10b, 12, 26b, 28b, 39b, 49b, 34 extras
  X.transitionSpacing = q('body *').filter(e => /margin|padding/.test(csOf(e).transitionProperty) && parseFloat(csOf(e).transitionDuration) > 0).length;
  X.bounceEasing = q('body *').filter(e => { const f = csOf(e).transitionTimingFunction + ' ' + csOf(e).animationTimingFunction; return [...f.matchAll(/cubic-bezier\(([^)]+)\)/g)].some(m => { const v = m[1].split(',').map(Number); return v[1] > 1 || v[1] < 0 || v[3] > 1 || v[3] < 0; }); }).length;
  let activeRule = false; for (const sh of document.styleSheets) { try { for (const r of sh.cssRules) if (r.type === 1 && /:active|:disabled/.test(r.selectorText)) activeRule = true; } catch (e) { /* unreadable */ } }
  X.noActiveState = q('button,[role=button],a.btn').length && !activeRule ? 1 : 0;
  X.videoNoPoster = q('video').filter(v => !v.getAttribute('poster')).length;
  X.controlHeight = q('button,[role=button],a.btn,input:not([type=hidden]),select').filter(e => { if (!seen(e)) return false; const h = e.getBoundingClientRect().height; return h > 0 && (h < 44 || h > 52); }).length;
  X.footerWrap = q('footer a, nav a, [role=tab], [aria-label=breadcrumb] a').filter(e => seen(e) && (e.innerText || '').trim() && lineCount(e) > 1).length;
  // 22 zero chroma, 7b pure surface, 74 stock swatch, 24b off-scale spacing
  X.pureSurface = pureTokens; X.zeroChroma = zeroChromaTokens; X.offScale = offScaleN > 3 ? offScaleN : 0;
  X.stockSwatch = [...stockHex].filter(h => allCss.toLowerCase().includes(h)).length >= 2 ? 1 : 0;
  // Finish: F1 quotes, F2 ellipsis, F3 balance, F4 button recipes, F5 coin (above), F6 tabular figures, F9 hotlinked faces, F10 lottie, F16 browser surfaces, F18 (above), F19 weights, F20 orphan, F22 justify, F23 document, F24 shadow, F26 stub line
  const prose = q('p,li,blockquote').filter(seen).map(e => e.innerText || '').join(' ');
  X.straightQuotes = (prose.match(/\w'\w|"\w[^"\n]{2,}\w"/g) || []).length;
  X.threeDots = (prose.match(/\.\.\./g) || []).length;
  X.noBalance = q('h1,h2').filter(seen).filter(h => !/balance|pretty/.test(csOf(h).textWrap || csOf(h).textWrapStyle || '')).length;
  const filled = q('button,[role=button],a.btn').filter(e => { const c = csOf(e), a = rgba(c.backgroundColor); return seen(e) && a && a.a > 0.9 && lum(a) < 0.8 && (e.innerText || '').trim(); });
  const adjacentFilled = filled.some((e, i) => filled.some((f, j) => j > i && e.parentElement === f.parentElement));
  X.buttonRecipes = adjacentFilled || new Set(filled.map(e => { const c = csOf(e); return [c.backgroundColor, c.borderTopLeftRadius, c.paddingTop, c.paddingLeft].join('|'); })).size > 1 ? 1 : 0;
  X.figuresNoTabular = textEls.filter(e => parseFloat(csOf(e).fontSize) >= 40 && /^[\d][\d,.]*[%kKmM+]?$/.test((e.innerText || '').trim()) && !/tabular/.test(csOf(e).fontVariantNumeric)).length;
  X.avatarHotlinks = q('img').filter(i => /pravatar|randomuser|uifaces|thispersondoesnotexist|xsgames/i.test(i.src)).length;
  X.lottie = q('lottie-player,dotlottie-player,[data-lottie]').length;
  X.browserSurfaces = anyToken && !(hasSelection && /caret-color/.test(allCss) && /scrollbar-color/.test(allCss)) ? 1 : 0;
  const wchars = {}; textEls.forEach(e => { const w = Math.round((parseFloat(csOf(e).fontWeight) || 400) / 100) * 100; wchars[w] = (wchars[w] || 0) + [...e.childNodes].filter(c => c.nodeType === 3).map(c => c.textContent.trim().length).reduce((a, b) => a + b, 0); }); X.fontWeights = Object.values(wchars).filter(n => n >= 30).length > 3 ? 1 : 0;
  X.orphanGrid = q('body *').filter(e => { if (csOf(e).display !== 'grid') return false; const k = [...e.children].filter(seen); if (k.length < 3) return false; const rows = {}; k.forEach(x => { const t = Math.round(x.getBoundingClientRect().top / 8); rows[t] = (rows[t] || 0) + 1; }); const r = Object.keys(rows).sort((a, b) => a - b).map(t => rows[t]); return r.length > 1 && r[r.length - 1] === 1 && r[r.length - 2] > 1; }).length;
  X.justifyNoHyphens = textEls.filter(e => csOf(e).textAlign === 'justify' && csOf(e).hyphens !== 'auto').length;
  X.docMeta = (!document.documentElement.lang || !document.title.trim() || !document.querySelector('meta[name=description]')) ? 1 : 0;
  X.hairlineShadow = q('body *').filter(e => { const c = csOf(e); const m = c.boxShadow.match(/(-?\d+)px (-?\d+)px (\d+)px/); return m && parseFloat(m[3]) >= 24 && parseFloat(c.borderTopWidth) > 0 && parseFloat(c.borderTopWidth) <= 1; }).length;
  X.stubLine = q('p,h1,h2,h3').filter(e => { if (!seen(e)) return false; const t = (e.innerText || '').trim(); const words = t.split(/\s+/); if (words.length < 6) return false; const rg = document.createRange(); rg.selectNodeContents(e); const tops = [...rg.getClientRects()].filter(r => r.width > 0).map(r => Math.round(r.top / 4)); const lines = new Set(tops).size; if (lines < 2) return false; const rects = [...rg.getClientRects()].filter(r => r.width > 0); const lastTop = Math.max(...rects.map(r => r.top)); const lastW = rects.filter(r => Math.abs(r.top - lastTop) < 4).reduce((a, r) => a + r.width, 0); return lastW < e.getBoundingClientRect().width * 0.12; }).length;
  // ---- the last mechanical Reflex and Finish gates ----
  let heroEl = document.querySelector('[class*=hero]') || document.querySelector('section:has(h1)') || (h1 && (h1.closest('section, header') || h1.parentElement));
  if (heroEl && /^(MAIN|BODY|HTML)$/.test(heroEl.tagName)) heroEl = null; // an h1 straight in main has no hero block around it
  const topSections = q('main > section, body > section, body > main > div').filter(seen);
  X.accentCoverage = (() => { const sat = (c) => { const m = Math.max(c.r, c.g, c.b), n = Math.min(c.r, c.g, c.b); return m ? (m - n) / m : 0; }; const area = {}; q('body *').filter(seen).forEach(e => { const c = rgba(csOf(e).backgroundColor); if (!c || c.a < 0.9 || sat(c) < 0.5) return; const r = e.getBoundingClientRect(); const a = Math.max(0, Math.min(r.bottom, innerHeight) - Math.max(r.top, 0)) * Math.max(0, Math.min(r.right, innerWidth) - Math.max(r.left, 0)); const k = [c.r, c.g, c.b].join(','); area[k] = (area[k] || 0) + a; }); return Object.values(area).some(a => a / (innerWidth * innerHeight) > 0.08) ? 1 : 0; })();
  X.accentedWord = heads.filter(h => seen(h) && [...h.querySelectorAll('em,i,span,mark,strong,b')].some(x => { const a = csOf(x), b = csOf(h); return (x.innerText || '').trim() && (x.innerText || '').trim() !== (h.innerText || '').trim() && (a.color !== b.color || a.fontWeight !== b.fontWeight || /gradient|rgb/.test(a.backgroundImage + a.backgroundColor.replace('rgba(0, 0, 0, 0)', ''))); })).length;
  const oklch = (c) => { const f = (v) => { v /= 255; return v <= 0.04045 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4); }; const r = f(c.r), g = f(c.g), b = f(c.b); const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b), m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b), sv = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b); const L = 0.2104542553 * l + 0.793617785 * m - 0.0040720468 * sv, A = 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * sv, B = 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * sv; return {L, C: Math.hypot(A, B), H: (Math.atan2(B, A) * 180 / Math.PI + 360) % 360}; };
  X.namedLook = (() => { const bg = rgba(csOf(document.body).backgroundColor); const probe = document.createElement('span'); probe.style.color = 'var(--color-accent)'; document.body.appendChild(probe); const ac = rgba(getComputedStyle(probe).color); probe.remove(); if (!bg || !ac || !h1) return 0; const p = oklch(bg), a = oklch(ac); return p.L >= 0.9 && p.C >= 0.006 && p.H >= 55 && p.H <= 105 && a.C >= 0.08 && a.H >= 15 && a.H <= 55 && /serif|georgia|garamond|times|playfair|fraunces|cormorant|bodoni|didot|dm serif/.test(csOf(h1).fontFamily.toLowerCase()) && !/sans-serif$/.test(csOf(h1).fontFamily.toLowerCase().trim()) ? 1 : 0; })();
  X.cardTells = q('body *').filter(e => { const k = [...e.children].filter(seen); if (k.length !== 3) return false; const sz = new Set(k.map(x => Math.round(x.getBoundingClientRect().width / 4))); return sz.size === 1 && k.every(x => { const f = x.firstElementChild; return f && (f.tagName === 'svg' || f.tagName === 'IMG' || f.querySelector('svg,img')) && f.getBoundingClientRect().width <= 80 && x.querySelector('h2,h3,h4,strong'); }); }).length;
  X.aiChrome = (() => { const nav = document.querySelector('header, nav'); let aiNav = 0; if (nav) { const links = nav.querySelectorAll('a').length, btn = nav.querySelector('button, a.btn, [class*=btn], [class*=cta]'); aiNav = links >= 3 && btn && parseFloat(csOf(nav).borderBottomWidth) > 0 ? 1 : 0; } const f = document.querySelector('footer'); const cols = f ? [...f.querySelectorAll('ul,nav,div')].filter(u => u.querySelectorAll('a').length >= 3 && u.parentElement && [...u.parentElement.children].length >= 4).length : 0; return aiNav || cols >= 4 ? 1 : 0; })();
  X.echoedFact = (() => { const re = /\$\d[\d,.]*|\b\d+ ?(days?|hours?|minutes?|%|x)\b/gi, count = {}; topSections.forEach((sec, i) => { new Set((sec.innerText || '').match(re) || []).forEach(m => { count[m.toLowerCase()] = (count[m.toLowerCase()] || 0) + 1; }); }); return Object.values(count).some(n => n >= 4) ? 1 : 0; })();
  let imgHover = 0; const hoverVals = []; for (const sh of document.styleSheets) { try { for (const r of sh.cssRules) if (r.type === 1 && /:hover/.test(r.selectorText) && /translate|scale|rotate/.test(r.style.transform || '')) { hoverVals.push(r.style.transform); if (/\bimg\b|picture|video/.test(r.selectorText)) imgHover++; } } catch (e) { /* unreadable */ } }
  X.sameHover = imgHover > 0 || (hoverVals.length >= 3 && new Set(hoverVals).size < hoverVals.length) ? 1 : 0;
  const heroRect = heroEl ? heroEl.getBoundingClientRect() : null, heroTop = heroRect ? heroRect.top + scrollY : 0, heroFoot = heroRect ? heroRect.bottom + scrollY : 0;
  const heroContentBottom = heroEl ? Math.max(heroTop, ...[...heroEl.querySelectorAll('*')].filter(e => seen(e) && e.getBoundingClientRect().height > 0).map(e => e.getBoundingClientRect().bottom + scrollY)) : 0;
  const after = heroEl ? [...document.querySelectorAll('main > section, body > section, main > div, body > main > section')].filter(seen).find(e => e !== heroEl && !e.contains(heroEl) && !heroEl.contains(e) && e.getBoundingClientRect().top + scrollY >= heroFoot - 4) : null;
  X.nextSectionY = after && (after.getBoundingClientRect().top + scrollY < 760 || after.getBoundingClientRect().top + scrollY > 900) ? 1 : 0;
  X.deadBand = heroEl && Math.min(innerHeight, heroFoot) - heroContentBottom > 160 ? 1 : 0;
  X.thinSection = topSections.filter(e => e !== heroEl && !(heroEl && (e.contains(heroEl) || heroEl.contains(e)))).filter(sec => { const vis = [...sec.querySelectorAll('img,video,svg,canvas')].some(m => m.getBoundingClientRect().height >= 300); const across = [sec, ...sec.querySelectorAll('*')].some(g => { const k = [...g.children].filter(seen); return k.length >= 3 && new Set(k.map(x => Math.round(x.getBoundingClientRect().top / 8))).size === 1; }); const rows = [...sec.querySelectorAll('ul,ol,table')].some(l => l.querySelectorAll('li,tr').length >= 3); const statement = [...sec.querySelectorAll('h1,h2,h3,p,blockquote')].some(t => parseFloat(csOf(t).fontSize) >= 32); return !(vis || across || rows || statement); }).length;
  const jsAll = [...document.scripts].map(x => x.textContent + ' ' + (x.src || '')).join(' '), scrollPats = [/IntersectionObserver/, /animation-timeline|scroll-timeline/, /addEventListener\(['"]scroll/, /gsap|ScrollTrigger|lenis|locomotive/i, /position:\s*sticky[^}]*animation|animation[^}]*position:\s*sticky/].filter(r => r.test(jsAll + allCss));
  X.scrollPatterns = scrollPats.length > 1 ? 1 : 0;
  X.chunkyUnderline = q('body *').filter(e => { const c = csOf(e); return /underline/.test(c.textDecorationLine) && (parseFloat(c.textDecorationThickness) > 2 || parseFloat(c.textUnderlineOffset) > 0.25 * parseFloat(c.fontSize)); }).length;
  X.helperNoReserve = q('[class*=help],[class*=hint],[class*=field-message],[class*=error-text]').filter(e => seen(e) && parseFloat(csOf(e).minHeight) === 0 || false).length;
  X.pageInvariants = (() => { const widths = new Set(q('[class*=container],[class*=wrap],[class*=inner]').filter(seen).map(e => csOf(e).maxWidth).filter(m => m !== 'none')); const gaps = new Set(q('body *').filter(e => /grid|flex/.test(csOf(e).display) && csOf(e).columnGap !== 'normal' && [...e.children].length > 1).map(e => csOf(e).columnGap)); return widths.size > 1 || gaps.size > 2 ? 1 : 0; })();
  X.sliverText = textEls.filter(e => { const c = csOf(e), r = e.getBoundingClientRect(); if (r.width <= 0 || !/^(P|H1|H2|H3|DIV|SPAN|LI)$/.test(e.tagName)) return false; const fs = parseFloat(c.fontSize), rg = document.createRange(); rg.selectNodeContents(e); const lines = new Set([...rg.getClientRects()].filter(x => x.width > 0).map(x => Math.round(x.top / 4))).size; return r.width < fs * 8 && lines >= 4; }).length;
  // ---- gates 80, 44a, F12, F13 ----
  const dataish = /chart|graph|plot|spark|map|diagram|logo|wordmark|brand|icon|flag|qr|avatar/i;
  X.drawnIllustration = q('svg').filter(v => { if (!seen(v) || (v.parentElement && v.parentElement.closest('svg'))) return false; const r = v.getBoundingClientRect(); if (r.width < 120 || r.height < 120) return false;
    for (let n = v; n && n !== document.body; n = n.parentElement) if (dataish.test(`${typeof n.className === 'string' ? n.className : (n.className && n.className.baseVal) || ''} ${n.id || ''} ${n.getAttribute('aria-label') || ''}`)) return false;
    if (v.querySelector('text')) return false; const shapes = [...v.querySelectorAll('path, ellipse, circle, polygon')];
    const curvy = shapes.filter(x => x.tagName === 'ellipse' || (x.tagName === 'circle' && parseFloat(x.getAttribute('r') || 0) > 6) || /[CcQqSsAa]/.test(x.getAttribute('d') || '')).length;
    const fills = new Set(shapes.map(x => getComputedStyle(x).fill).filter(f => f && f !== 'none'));
    return curvy >= 3 || (shapes.length >= 6 && fills.size >= 3); }).length;
  X.heroLow = (() => { if (!heroEl) return 0; const hb = heroEl.getBoundingClientRect(), hTop = hb.top + scrollY, hBottom = hb.bottom + scrollY; let cTop = Infinity, cBottom = -Infinity;
    for (const c of heroEl.querySelectorAll('*')) { const cs = csOf(c); const painted = (c.innerText || '').trim() || /^(svg|img|canvas|video|picture)$/i.test(c.tagName) || cs.backgroundColor !== 'rgba(0, 0, 0, 0)' || cs.backgroundImage !== 'none'; if (!painted || /fixed|sticky/.test(cs.position) || !seen(c)) continue; const b = c.getBoundingClientRect(); if (b.height === 0) continue; cTop = Math.min(cTop, b.top + scrollY); cBottom = Math.max(cBottom, Math.min(b.bottom + scrollY, hBottom)); }
    if (!isFinite(cTop)) return 0; let navBottom = hTop; for (const n of q('header, nav')) { if (!seen(n) || heroEl.contains(n)) continue; const b = n.getBoundingClientRect(); if (b.bottom + scrollY <= hTop + 4) navBottom = Math.max(navBottom, b.bottom + scrollY); }
    const bottomEdge = after ? Math.min(after.getBoundingClientRect().top + scrollY, hBottom + 240) : hBottom; const topPad = cTop - navBottom, bottomPad = bottomEdge - cBottom;
    return topPad > 24 && bottomPad < topPad - 8 ? 1 : 0; })();
  X.flexUnequal = q('body *').filter(e => { const c = csOf(e); if (c.display !== 'flex' || !/^row/.test(c.flexDirection) || /center|baseline/.test(c.alignItems)) return false; const k = [...e.children].filter(seen); if (k.length < 2) return false; const hs = k.map(x => x.scrollHeight); return Math.max(...hs) - Math.min(...hs) > 16; }).length;
  X.outlierRoles = (() => { const chars = {}, roles = {}; textEls.forEach(e => { const f = fam0(e), n = [...e.childNodes].filter(c => c.nodeType === 3).map(c => c.textContent.trim().length).reduce((a, b) => a + b, 0), role = /^H[1-6]$/.test(e.tagName) ? 'head' : /^(BUTTON|A|LABEL|NAV)$/.test(e.tagName) ? 'ui' : /^(P|LI|BLOCKQUOTE)$/.test(e.tagName) ? 'body' : 'other'; chars[f] = (chars[f] || 0) + n; (roles[f] = roles[f] || new Set()).add(role); }); const fams = Object.keys(chars); if (fams.length !== 3) return 0; const outlier = fams.sort((a, b) => chars[a] - chars[b])[0]; return roles[outlier].size > 1 ? 1 : 0; })();
  // ---- candidates for the judged gates (6b, 8, 9, 16, 46b, 47c, 66, 84, 32): the tool flags the signs, a reviewer confirms ----
  const secList = q('main > section, body > section').filter(seen);
  X.templateShape = (() => { if (secList.length < 4) return 0; const threeUp = secList.slice(1).some(sec => [sec, ...sec.querySelectorAll('*')].some(g => { const k = [...g.children].filter(seen); return k.length === 3 && new Set(k.map(x => Math.round(x.getBoundingClientRect().width / 6))).size === 1 && k.every(x => x.querySelector('h2,h3,h4,strong')); })); const cta = secList.slice(1).some(sec => (sec.innerText || '').trim().split(/\s+/).length <= 30 && sec.querySelectorAll('a[href],button').length >= 1 && sec.querySelectorAll('h2,h3').length <= 1); return h1 && threeUp && cta && document.querySelector('footer') ? 1 : 0; })();
  X.sameSeparation = (() => { if (secList.length < 4) return 0; const gaps = secList.slice(1).map((e, i) => Math.round(e.getBoundingClientRect().top - secList[i].getBoundingClientRect().bottom)); const style = secList.map(e => csOf(e).backgroundColor + '|' + csOf(e).borderTopWidth); return new Set(gaps).size === 1 && new Set(style).size === 1 ? 1 : 0; })();
  X.centredHero = (() => { if (!heroEl) return 0; const cx = heroEl.getBoundingClientRect().left + heroEl.getBoundingClientRect().width / 2; const parts = [heroEl.querySelector('h1'), heroEl.querySelector('p'), heroEl.querySelector('a[href],button'), heroEl.querySelector('img,svg,video')].filter(Boolean); const centred = parts.filter(e => { const r = e.getBoundingClientRect(); return Math.abs(r.left + r.width / 2 - cx) < 12; }); return parts.length >= 3 && centred.length === parts.length && parts.some(e => csOf(e).textAlign === 'center') ? 1 : 0; })();
  X.bareFigureHead = h1 && /^[\d$€£.,%+\-\s]*\d[\d$€£.,%+\-xkKmM\s]*$/.test((h1.innerText || '').trim()) ? 1 : 0;
  X.decorationText = q('body *').filter(e => { if (!hasText(e) || !seen(e)) return false; const c = csOf(e), t = (e.innerText || '').trim(); return /vertical/.test(c.writingMode) || /rotate\(-?90deg\)|matrix\(0, -?1/.test(c.transform) || /^(scroll( down)?|beta|v\d+(\.\d+)*)$/i.test(t) || /^0?\d\s*\/\s*0?\d+$/.test(t); }).length;
  X.celebratoryToast = q('[class*=toast],[class*=snackbar],[role=status],[role=alert]').filter(e => /((saved|done|sent|created|updated)!|success!|nice work|great job|awesome|congrat|🎉)/i.test(e.textContent || '')).length + (/confetti/i.test(jsAll) ? 1 : 0);
  X.imitationMaterial = q('body *').filter(e => { const c = csOf(e); const poly = (c.clipPath.match(/polygon\(([^)]*)\)/) || [])[1]; if (poly && poly.split(',').length >= 8) return true; return !(e.innerText || '').trim() && /repeating-(linear|conic)-gradient/.test(c.backgroundImage) && e.getBoundingClientRect().width >= 300; }).length;
  X.compositionFingerprint = secList.length >= 4 ? secList.map(e => e.children.length + ':' + [...e.querySelectorAll('h1,h2,h3,img,svg,button,a[href],ul,table,form')].map(x => x.tagName[0]).join('').slice(0, 12)).join('/') : '';
  let stampText = '';
  for (const sh of document.styleSheets) { const n = sh.ownerNode; let t = ''; if (n && n.tagName === 'STYLE') t = n.textContent; else if (sh.href) { try { t = await (await fetch(sh.href)).text(); } catch (e) { /* unreadable */ } } if (t.trim()) { stampText = t; break; } }
  const noStamp = /^\s*(@charset[^;]*;\s*)?\/\*\s*Hallmark\s*\u00b7/.test(stampText) ? 0 : 1;
  const rawSpacing = spaceTokens ? rawSpace : 0;
  const noReducedMotion = motionRules > 0 && reducedRule === 0 ? 1 : 0;
  const italicHeading = q('h1,h2,h3').filter(h => [...h.querySelectorAll('em,i')].some(x => x.innerText.trim() && x.innerText.trim() !== h.innerText.trim() && getComputedStyle(x).fontStyle === 'italic')).length;
  const bordered = (e) => { const cs = getComputedStyle(e), r = e.getBoundingClientRect(); return (Math.min(parseFloat(cs.borderTopWidth), parseFloat(cs.borderRightWidth), parseFloat(cs.borderBottomWidth), parseFloat(cs.borderLeftWidth)) > 0 || cs.boxShadow !== 'none') && r.width >= 120 && r.height >= 32 && !/^(INPUT|SELECT|TEXTAREA|BUTTON|CODE|PRE|IMG|IFRAME|SUMMARY)$/.test(e.tagName); };
  const cardInCard = q('body *').filter(e => bordered(e) && (() => { for (let p = e.parentElement; p && p !== document.body; p = p.parentElement) if (bordered(p)) return true; return false; })()).length;
  const svgNoName = q('svg').filter(v => v.getAttribute('aria-hidden') !== 'true' && !v.getAttribute('aria-label') && !v.getAttribute('aria-labelledby') && !v.querySelector('title')).length;
  const eyebrows = q('h1,h2,h3').filter(h => { const p = h.previousElementSibling; if (!p) return false; const t = (p.innerText || '').trim();
    if (!t || t.length > 40 || p.querySelector('h1,h2,h3,p,ul,div')) return false; const cs = getComputedStyle(p);
    return parseFloat(cs.fontSize) < parseFloat(getComputedStyle(h).fontSize) * 0.8 && (cs.textTransform === 'uppercase' || parseFloat(cs.letterSpacing) > 0 || /^\d+\s*[\/.\u2013-]/.test(t)); }).length;
  const capsTightLeading = q('body *').filter(e => { if (!hasText(e)) return false; const cs = getComputedStyle(e), lh = parseFloat(cs.lineHeight), fs = parseFloat(cs.fontSize); return cs.textTransform === 'uppercase' && lh > 0 && lh / fs < 1; }).length;
  const stickyTop = q('body *').filter(e => { const cs = getComputedStyle(e); return cs.position === 'sticky' && parseFloat(cs.top) === 0; }).length, stickyStack = Math.max(0, stickyTop - 1, stickyRules - 1);
  const autoplayVideo = q('video[autoplay]').filter(v => !v.muted && !v.hasAttribute('muted')).length;
  const lineCount = (el) => { const rg = document.createRange(); rg.selectNodeContents(el); const rs = [...rg.getClientRects()].filter(r => r.width > 0 && r.height > 0).sort((a, b) => a.top - b.top); let n = 0, bottom = -Infinity; for (const r of rs) { if (r.top >= bottom - 2) { n++; bottom = r.bottom; } else bottom = Math.max(bottom, r.bottom); } return n; };
  const labelWrap = q('button, a.btn, nav a, [role=button]').filter(e => seen(e) && (e.innerText || '').trim() && lineCount(e) > 1).length;
  const chromeAncestor = (e) => { for (let n = e; n; n = n.parentElement) { const p = getComputedStyle(n).position; if (p === 'fixed' || p === 'sticky') return true; } return false; };
  const textCovered = q('body *').filter(e => { if (!hasText(e) || !seen(e) || chromeAncestor(e)) return false; const r = e.getBoundingClientRect(); if (r.width < 4 || r.height < 4 || r.top < 0 || r.bottom > innerHeight) return false;
    const top = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2); if (!top || top === e || e.contains(top) || top.contains(e)) return false;
    const c = rgba(getComputedStyle(top).backgroundColor); return (c && c.a >= 0.9) || /^(IMG|VIDEO|CANVAS)$/.test(top.tagName); }).length;
  const inventedMetrics = ((document.body.innerText.match(/\b\d+(\.\d+)?\s?[x\u00d7]\s?(faster|more|better|less)|\b\d{1,3}(,\d{3})+\+?\s+(teams|customers|users|companies)|\b\d+%\s+(faster|more|increase)/gi)) || []).length;
  const browserBar = q('body *').filter(e => { const kids = [...e.children].filter(k => { const r = k.getBoundingClientRect(), cs = getComputedStyle(k); return r.width >= 6 && r.width <= 16 && Math.abs(r.width - r.height) < 2 && parseFloat(cs.borderTopLeftRadius) >= r.width / 2 - 1; }); return kids.length >= 3; }).length;
  const arrows = q('a, button').filter(e => /[→←↗➜]/.test(e.innerText)).length;
  const hiddenAtRest = q('body *').filter(e => { const r = e.getBoundingClientRect(); return parseFloat(getComputedStyle(e).opacity) === 0 && r.width > 0 && r.height > 0 && (e.innerText || '').trim(); }).length;
  const label = (e) => (e.innerText || e.value || e.getAttribute('aria-label') || e.title || '').trim().replace(/\s+/g,' ').slice(0,80);
  const rect = (e) => { const r = e.getBoundingClientRect(); return {x: Math.round(r.x), y: Math.round(r.y + scrollY), w: Math.round(r.width), h: Math.round(r.height)}; };
  const headings = q('h1,h2,h3').slice(0,30).map(e => ({tag: e.tagName, text: label(e)}));
  const nav = q('nav a, header a, [role=navigation] a').slice(0,40).map(e => ({text: label(e), href: e.getAttribute('href')}));
  const buttons = q('button, [role=button], a.btn, input[type=submit]').slice(0,60).map(e => ({text: label(e), ...rect(e)}));
  const inputs = q('input, select, textarea').slice(0,40).map(e => ({type: e.type || e.tagName.toLowerCase(), name: e.name || e.id || '', label: (e.labels && e.labels[0] ? e.labels[0].innerText.trim() : (e.getAttribute('aria-label') || e.placeholder || '')).slice(0,80)}));
  return {title: document.title, lang: document.documentElement.lang, text: document.body.innerText.slice(0, 5000), headings, nav, buttons, inputs,
    fam, sizes, faces, icons, meta, imgs, colours, radii, svgIcons: q('svg').length, emoji, noFocus, lowContrast, tinyText, unlabelled, headingSkips, slopGradient, slopRounding, slopFonts, transitionAll, trackedCaps, middleDots, noClip, literalColours, literalFonts, gridNoMin, noReducedMotion, italicHeading, cardInCard, arrows, hiddenAtRest, focusTransition, svgNoName, eyebrows, capsTightLeading, stickyStack, autoplayVideo, labelWrap, textCovered, inventedMetrics, browserBar, vhHero, rawSpacing, borderShift, radioTabs: radioTabsOut, tooltipDelay, autoRotate, fakeSend, wordBudget, noStamp, ...X, fakeProduct: browserBar + (X.deviceFrame || 0),
    overflowX: document.documentElement.scrollWidth - innerWidth, h1: q('h1').length, height: document.documentElement.scrollHeight};
}
