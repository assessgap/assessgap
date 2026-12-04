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
