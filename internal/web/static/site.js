// Loaded on every page. Without JavaScript everything here still works, just
// without these closing rules.

// The phone menu (a <details> in the header) lies over the page, so it closes
// when focus or a click leaves it, and on Escape, which puts focus back on
// its Menu button (#181). Escape is heard anywhere while it is open: Safari
// doesn't focus a clicked Menu button, so focus may not be inside.
(() => {
  document.querySelectorAll("details[data-menu]").forEach((menu) => {
    const button = menu.querySelector("summary");
    document.addEventListener("keydown", (e) => {
      if (e.key !== "Escape" || !menu.open) return;
      menu.open = false;
      button.focus();
    });
    menu.addEventListener("focusout", (e) => {
      if (e.relatedTarget && !menu.contains(e.relatedTarget)) menu.open = false;
    });
    document.addEventListener("pointerdown", (e) => {
      if (menu.open && !menu.contains(e.target)) menu.open = false;
    });
  });
})();

// The search box's suggestions close when focus or a click leaves the search
// form, so they never cover the next focused link or the hint under the box,
// and on Escape, which then keeps what was typed (#180). They show again when
// focus comes back to the box, unless Escape closed them: then only typing
// does. htmx fills them only while the form has focus.
(() => {
  document.querySelectorAll("form[role=search]").forEach((form) => {
    const list = form.querySelector("#search-results");
    const box = form.querySelector("input[type=search]");
    const said = form.querySelector("[data-search-status]");
    if (!list || !box) return;
    let dismissed = false;
    const open = () => list.childElementCount > 0 && !list.hidden;
    const shut = () => { list.hidden = true; };
    const show = () => { list.hidden = dismissed || !form.contains(document.activeElement); };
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
    box.addEventListener("input", () => { dismissed = false; });
    list.addEventListener("htmx:afterSwap", () => {
      show();
      // Say only the list's first line (how many match, or why none do),
      // not every row, each time it fills.
      if (said && !list.hidden) {
        const first = list.querySelector("p");
        said.textContent = first ? first.textContent.trim() : "";
      }
    });
    form.addEventListener("keydown", (e) => {
      if (e.key !== "Escape" || !open()) return;
      // A search field clears itself on Escape; here Escape only closes.
      e.preventDefault();
      dismissed = true;
      shut();
      box.focus();
    });
  });
})();
