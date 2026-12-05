// The guided check's copy buttons: shown only where the clipboard works, so
// without JavaScript the PIN is plain text to select.
(() => {
  if (!navigator.clipboard) return;
  document.querySelectorAll("[data-copy]").forEach((b) => {
    b.hidden = false;
    b.addEventListener("click", () => {
      navigator.clipboard.writeText(b.dataset.copy).then(() => {
        // The label may hold a screen-reader-only part; put it back as it was.
        const was = Array.from(b.childNodes);
        b.textContent = "Copied";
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
      done.replaceChildren(tick, "Downloaded");
      if (label) label.textContent = "Download again";
    });
  });
})();

// "See all the details" opens the full report in a panel over the current
// screen instead of leaving it: from the right on a wide screen, over the
// whole screen on a phone. The panel has its own URL in history, so the
// browser's Back button closes it, and Forward opens it again. Without
// JavaScript, or if the fetch fails, the link is an ordinary link to the
// details page, which has its own "Back to your appeal".
(() => {
  const dlg = document.getElementById("details-panel");
  if (!dlg || typeof dlg.showModal !== "function" || !window.fetch) return;
  const body = dlg.querySelector("[data-panel-body]");
  let loaded = "";

  const fill = async (href) => {
    if (loaded === href) return true;
    const res = await fetch(href, { headers: { Accept: "text/html" } });
    if (!res.ok) return false;
    const doc = new DOMParser().parseFromString(await res.text(), "text/html");
    const main = doc.querySelector("main");
    if (!main) return false;
    // The panel has its own way back; the page's links back would leave the
    // screen and lose the reader's place.
    main.querySelectorAll("[data-flow-back]").forEach((e) => e.remove());
    body.replaceChildren(...main.childNodes);
    if (window.htmx) window.htmx.process(body);
    loaded = href;
    return true;
  };

  const open = async (href, push) => {
    let ok = false;
    try { ok = await fill(href); } catch { ok = false; }
    if (!ok) { location.href = href; return; }
    if (push) history.pushState({ panel: href }, "", href);
    if (!dlg.open) dlg.showModal();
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
  // In-page links inside the report ("On this page") scroll the panel.
  body.addEventListener("click", (e) => {
    const a = e.target.closest && e.target.closest('a[href^="#"]');
    if (!a) return;
    const t = body.querySelector(a.getAttribute("href"));
    if (t) { e.preventDefault(); t.scrollIntoView({ behavior: "smooth", block: "start" }); }
  });
})();
