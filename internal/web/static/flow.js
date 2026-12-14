// The guided check's copy buttons: shown only where the clipboard works, so
// without JavaScript the PIN is plain text to select.
(() => {
  if (!navigator.clipboard) return;
  // One polite live region says "Copied" to screen readers; the button's own
  // text change isn't announced.
  const said = document.createElement("p");
  said.className = "sr-only";
  said.setAttribute("role", "status");
  document.body.append(said);
  document.querySelectorAll("[data-copy]").forEach((b) => {
    b.hidden = false;
    b.addEventListener("click", () => {
      navigator.clipboard.writeText(b.dataset.copy).then(() => {
        // A translated page gives the word in its language (data-copied);
        // English pages carry none, so they stay as they were.
        const copied = b.dataset.copied || "Copied";
        said.textContent = "";
        setTimeout(() => { said.textContent = copied + " " + b.dataset.copy; }, 50);
        // The label may hold a screen-reader-only part; put it back as it was.
        const was = Array.from(b.childNodes);
        b.textContent = copied;
        setTimeout(() => b.replaceChildren(...was), 1500);
      });
    });
  });
})();

// The evidence report's download: after a click, say so next to the button.
// It's the one thing on the packet screen the page itself knows; nothing is
// stored, so a reload shows the plain button again.
(() => {
  document.querySelectorAll("a[data-download]").forEach((a) => {
    a.addEventListener("click", () => {
      const done = a.parentElement.querySelector("[data-downloaded]");
      const label = a.querySelector("[data-download-label]");
      if (!done || done.textContent) return;
      const tick = document.createElement("span");
      tick.setAttribute("aria-hidden", "true");
      tick.className = "font-bold text-ink";
      tick.textContent = "✓ ";
      done.replaceChildren(tick, a.dataset.done || "Downloaded");
      if (label) label.textContent = a.dataset.again || "Download again";
    });
  });
})();

// The email signup (on File it) posts in place, so the homeowner stays on the
// screen, as htmx's hx-post did elsewhere. htmx isn't loaded on the guided
// check: it would keep the URL, answers included, in the browser's session
// storage (#92).
// The HX-Request header asks the server for the bare result to swap in.
// Without JavaScript, or if the post fails, the form posts as a plain form.
(() => {
  if (!window.fetch || !window.FormData || !window.URLSearchParams) return;
  document.addEventListener("submit", async (e) => {
    const f = e.target;
    if (!(f instanceof HTMLFormElement) || !/^(\/[a-z]{2})?\/notify$/.test(f.getAttribute("action") || "")) return;
    e.preventDefault();
    let res;
    try {
      res = await fetch(f.getAttribute("action"), { method: "POST", body: new URLSearchParams(new FormData(f)), headers: { "HX-Request": "true" } });
    } catch { res = null; }
    if (!res || !res.ok) { f.submit(); return; }
    const t = document.createElement("template");
    t.innerHTML = await res.text();
    // The result marks where focus goes, as htmx reads it elsewhere: the
    // address to correct, or the message (#182). The swap removed the
    // focused button, which would leave focus at the top of the page.
    const next = t.content.querySelector("[autofocus]");
    f.replaceWith(t.content);
    if (next) next.focus();
  });
})();

// "See all the details" opens the full report in a panel over the current
// screen instead of leaving it: from the right on a wide screen, over the
// whole screen on a phone. The panel has its own URL in history, so the
// browser's Back button closes it, and Forward opens it again. Without
// JavaScript, or if the fetch fails, the link is an ordinary link to the
// details page, which has its own "Back to your steps".
(() => {
  const dlg = document.getElementById("details-panel");
  if (!dlg || typeof dlg.showModal !== "function" || !window.fetch) return;
  const body = dlg.querySelector("[data-panel-body]");
  let loaded = "";
  // The tab names the details while the panel is open, and the step again
  // once it closes, however it closes (#63).
  let panelTitle = "";
  const stepTitle = document.title;
  dlg.addEventListener("close", () => { document.title = stepTitle; });

  const fill = async (href) => {
    if (loaded === href) return true;
    const res = await fetch(href, { headers: { Accept: "text/html" } });
    if (!res.ok) return false;
    const doc = new DOMParser().parseFromString(await res.text(), "text/html");
    const main = doc.querySelector("main");
    if (!main) return false;
    // The panel has its own way back; the page's links back would leave the
    // screen and lose the reader's place.
    // A translated page's breadcrumb has a translated name, so it is
    // marked data-breadcrumb (an English one keeps its markup as it was).
    main.querySelectorAll("[data-flow-back], nav[aria-label='Breadcrumb'], nav[data-breadcrumb]").forEach((e) => e.remove());
    // The panel's own h2 names it; the page's h1 would be a second h1 on
    // the screen, so it becomes the panel's second-level heading. The page's
    // <header> was inside <main>; in the dialog it would be a second banner
    // landmark, so it becomes a plain <div> (#212).
    const retag = (e, tag) => {
      const n = document.createElement(tag);
      n.className = e.className;
      n.replaceChildren(...e.childNodes);
      e.replaceWith(n);
    };
    main.querySelectorAll("h1").forEach((h) => retag(h, "h2"));
    main.querySelectorAll("header").forEach((h) => retag(h, "div"));
    body.replaceChildren(...main.childNodes);
    panelTitle = doc.title;
    loaded = href;
    return true;
  };

  // A second click while the details load would add a second history entry,
  // and Back would then leave the panel open on the details URL.
  let opening = false;
  const open = async (href, push) => {
    if (opening) return;
    opening = true;
    let ok = false;
    try { ok = await fill(href); } catch { ok = false; } finally { opening = false; }
    if (!ok) { location.href = href; return; }
    if (push && !dlg.open) history.pushState({ panel: href }, "", href);
    if (!dlg.open) dlg.showModal();
    if (panelTitle) document.title = panelTitle;
    dlg.scrollTop = 0;
  };

  // Close through history when the panel added an entry, so Back and the
  // close button leave history in the same state.
  const close = () => {
    if (history.state && history.state.panel) history.back();
    else dlg.close();
  };

  document.querySelectorAll("a[data-panel]").forEach((a) => {
    a.addEventListener("click", (e) => {
      if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
      e.preventDefault();
      open(a.href, true);
    });
  });
  dlg.querySelector("[data-panel-close]").addEventListener("click", close);
  dlg.addEventListener("cancel", (e) => { e.preventDefault(); close(); }); // Esc
  dlg.addEventListener("click", (e) => { if (e.target === dlg) close(); }); // the backdrop
  window.addEventListener("popstate", (e) => {
    if (e.state && e.state.panel) open(e.state.panel, false);
    else if (dlg.open) dlg.close();
  });
  // In-page links inside the report ("On this page") scroll the panel:
  // smoothly, unless the reader asked for reduced motion, as the panel's
  // slide-in does.
  const still = window.matchMedia("(prefers-reduced-motion: reduce)");
  body.addEventListener("click", (e) => {
    const a = e.target.closest && e.target.closest('a[href^="#"]');
    if (!a) return;
    const t = body.querySelector(a.getAttribute("href"));
    if (t) { e.preventDefault(); t.scrollIntoView({ behavior: still.matches ? "auto" : "smooth", block: "start" }); }
  });
})();
