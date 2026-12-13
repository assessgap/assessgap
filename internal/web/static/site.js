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
//
// The arrow keys move through them as a WAI-ARIA 1.2 combobox (#226): focus
// stays in the box, which points at the highlighted row with
// aria-activedescendant. Down opens the list and highlights its first row;
// Up on the first row goes back to the text; Enter opens the highlighted row
// and otherwise submits as before; typing, or focus leaving the box, clears
// the highlight. /search's own list (#55) works the same, except that it is
// part of the page: it never closes, its rows stay in the Tab order, and
// Escape clears the highlight but never the text. The roles are added here,
// not in the HTML: without JavaScript the rows are plain links and the box a
// plain field whose form submits.
(() => {
  document.querySelectorAll("form[role=search]").forEach((form) => {
    const box = form.querySelector("input[type=search]");
    const list = box && document.getElementById(box.getAttribute("aria-controls"));
    const said = form.querySelector("[data-search-status]");
    if (!list || !window.htmx) return;
    // The dropdown lies over the page; /search's list is in it.
    const popup = form.contains(list);
    let dismissed = false;
    let rows = [];
    let at = -1;
    const open = () => list.childElementCount > 0 && !list.hidden;
    const expanded = () => {
      const lb = rows.length > 0 && !list.hidden ? list.querySelector("[role=listbox]") : null;
      box.setAttribute("aria-expanded", lb ? "true" : "false");
      box.setAttribute("aria-controls", lb ? lb.id : list.id);
    };
    const highlight = (i) => {
      if (rows[at]) rows[at].setAttribute("aria-selected", "false");
      at = i;
      const r = rows[at];
      if (r) {
        r.setAttribute("aria-selected", "true");
        box.setAttribute("aria-activedescendant", r.id);
        r.scrollIntoView({ block: "nearest" });
      } else {
        box.removeAttribute("aria-activedescendant");
      }
    };
    const shut = () => {
      if (!popup) return;
      highlight(-1);
      list.hidden = true;
      expanded();
    };
    const show = () => {
      if (!popup) return;
      list.hidden = dismissed || !form.contains(document.activeElement);
      expanded();
    };
    // Each row becomes one option: its link (the home's check, or on the
    // townships page its township), named by the row's text: address, unit,
    // type, size, PIN. Any further link in a row stays for the mouse only,
    // so the count a screen reader gives ("1 of 3") is homes. A row with no
    // link is a disabled option the arrows skip. In the dropdown the options
    // leave the Tab order, as focus stays in the box.
    const adopt = () => {
      at = -1;
      box.removeAttribute("aria-activedescendant");
      const ul = list.querySelector("ul");
      rows = [];
      if (ul) {
        const head = list.querySelector("p");
        ul.id = list.id + "-listbox";
        ul.setAttribute("role", "listbox");
        // The heading is upper case on screen; its text isn't.
        if (head) ul.setAttribute("aria-label", head.textContent.trim());
        ul.querySelectorAll(":scope > li").forEach((li) => {
          li.setAttribute("role", "none");
          const [a, ...more] = li.querySelectorAll("a");
          more.forEach((m) => {
            m.tabIndex = -1;
            m.setAttribute("aria-hidden", "true");
          });
          if (!a) {
            const d = li.firstElementChild;
            if (d) {
              d.setAttribute("role", "option");
              d.setAttribute("aria-disabled", "true");
            }
            return;
          }
          a.id = list.id + "-opt-" + rows.length;
          a.setAttribute("role", "option");
          a.setAttribute("aria-selected", "false");
          if (popup) a.tabIndex = -1;
          rows.push(a);
        });
      }
      expanded();
    };
    box.setAttribute("role", "combobox");
    box.setAttribute("aria-autocomplete", "list");
    adopt();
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
    // A highlight left behind would make Enter, back in the box later, open
    // a row the reader has forgotten, and show two rings at once.
    box.addEventListener("blur", () => highlight(-1));
    box.addEventListener("input", () => {
      dismissed = false;
      highlight(-1);
    });
    list.addEventListener("htmx:afterSwap", () => {
      adopt();
      show();
      // Say only the list's first line (how many match, or why none do),
      // not every row, each time it fills: neither list is a live region
      // (#194).
      if (said && !list.hidden) {
        const first = list.querySelector("p");
        said.textContent = first ? first.textContent.trim() : "";
      }
    });
    // Down stops at the last row; Up from the first leaves the list.
    // Alt+Down only opens it. While a reply is on its way the rows are the
    // last query's, so Down and Enter wait for it.
    box.addEventListener("keydown", (e) => {
      if (e.isComposing || e.ctrlKey || e.metaKey) return;
      if (box.classList.contains("htmx-request") && (e.key === "ArrowDown" || e.key === "Enter")) {
        if (at >= 0) e.preventDefault();
        return;
      }
      if (e.altKey && e.key !== "ArrowDown") return;
      switch (e.key) {
        case "ArrowDown":
          if (rows.length === 0) return;
          e.preventDefault();
          if (list.hidden) {
            dismissed = false;
            list.hidden = false;
            expanded();
            if (!e.altKey) highlight(0);
          } else if (!e.altKey) {
            highlight(Math.min(at + 1, rows.length - 1));
          }
          return;
        case "ArrowUp":
          if (at < 0) return;
          e.preventDefault();
          highlight(at - 1);
          return;
        case "Enter":
          if (at < 0 || list.hidden) return;
          // The row's own link: the same page a click opens.
          e.preventDefault();
          rows[at].click();
          return;
      }
    });
    form.addEventListener("keydown", (e) => {
      if (e.key !== "Escape") return;
      if (popup && open()) {
        // A search field clears itself on Escape; here Escape only closes.
        e.preventDefault();
        dismissed = true;
        shut();
        box.focus();
      } else if (!popup && e.target === box) {
        // The page's list stays; Escape never empties the box (and with it
        // the list, as htmx would fetch the empty query).
        e.preventDefault();
        highlight(-1);
      }
    });
  });
})();
