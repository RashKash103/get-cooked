// The top-left back control on recipe and list pages. By default it leads to
// the recipe index in the page's language. It goes back in history instead
// when the previous page was:
//   - that same index, so the reader's search, filters and scroll are kept;
//   - another recipe (one opened from an ingredient, say), so the reader
//     returns to it. The label then names that recipe.

const TITLES = "gc:titles"; // this tab's recipe pages: path → title

function titles(): Record<string, string> {
  try {
    return JSON.parse(sessionStorage.getItem(TITLES) ?? "{}") as Record<string, string>;
  } catch {
    return {};
  }
}

// Remember this recipe's title, for a page opened from it to name it.
function remember(): void {
  if (!document.body.classList.contains("page-recipe")) return;
  const title = document.querySelector(".recipe-title")?.textContent?.trim();
  if (!title) return;
  try {
    const all = titles();
    all[location.pathname] = title;
    sessionStorage.setItem(TITLES, JSON.stringify(all));
  } catch {
    // storage unavailable: the control just leads to the index
  }
}

export function initBack(): void {
  remember();
  const link = document.getElementById("back") as HTMLAnchorElement | null;
  // The PDF viewer runs its own control (back to the recipe it shows).
  if (!link || document.body.classList.contains("page-pdf")) return;
  let ref: URL | null = null;
  try {
    ref = document.referrer ? new URL(document.referrer) : null;
  } catch {
    ref = null;
  }
  if (ref === null || ref.origin !== location.origin || history.length <= 1) return;
  if (ref.pathname === location.pathname) return; // a reload or a self-link

  const index = new URL(link.href, location.href);
  if (ref.pathname !== index.pathname) {
    // Another recipe, but not this one in another language (the language
    // picker is not a step the reader means to undo).
    const title = titles()[ref.pathname];
    const alternates = [...document.querySelectorAll<HTMLOptionElement>("#lang-picker option")].map(
      (o) => new URL(o.value, location.href).pathname,
    );
    if (title === undefined || alternates.includes(ref.pathname)) return;
    const label = link.querySelector("span");
    if (label) label.textContent = title;
    link.href = ref.href;
  }
  link.addEventListener("click", (e) => {
    if (e.metaKey || e.ctrlKey || e.shiftKey || e.button !== 0) return;
    e.preventDefault();
    history.back();
  });
}
