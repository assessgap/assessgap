// Loaded on every page. Without JavaScript everything here still works, just
// without these closing rules.

// The search box's suggestions close when focus or a click leaves the search
// form, so they never cover the next focused link or the hint under the box,
// and on Escape, which then keeps what was typed (#180). They show again when
// focus comes back to the box, and htmx fills them only while it has focus.
(() => {
  document.querySelectorAll("form[role=search]").forEach((form) => {
    const list = form.querySelector("#search-results");
    const box = form.querySelector("input[type=search]");
    if (!list || !box) return;
    const open = () => list.childElementCount > 0 && !list.hidden;
    const shut = () => { list.hidden = true; };
    const show = () => { list.hidden = !form.contains(document.activeElement); };
    // Tab out of the form. A click leaves through pointerdown below: some
    // browsers move focus nowhere on a click, and closing then would lose a
    // click on a suggestion.
    form.addEventListener("focusout", (e) => {
      if (e.relatedTarget && !form.contains(e.relatedTarget)) shut();
    });
    document.addEventListener("pointerdown", (e) => {
      if (!form.contains(e.target)) shut();
    });
    box.addEventListener("focus", show);
    list.addEventListener("htmx:afterSwap", show);
    form.addEventListener("keydown", (e) => {
      if (e.key !== "Escape" || !open()) return;
      // A search field clears itself on Escape; here Escape only closes.
      e.preventDefault();
      shut();
      box.focus();
    });
  });
})();
