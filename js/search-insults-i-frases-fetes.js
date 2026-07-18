import rawData from "../data/insults.json" with { type: "json" };
import { createAutocomplete, normalizeSearchText } from "./autocomplete.js";

const entries = rawData.entries;

const motsFields = [
  "mots",
  "locucions",
  "mots i locucions",
  "frases fetes amb el verb agafar", // it's short, so include it here.
  "adjectius sovint usats en frases fetes amb el verb anar (o estar)",
];

const frasesFetesFields = ["frases fetes", "frases fetes amb el verb agafar", "refranys"];

const motsIndex = entries.flatMap((e, i) =>
  motsFields.flatMap((field) =>
    (e[field] || []).map((val) => ({
      id: `entry-${i}`,
      val,
      display: `${val} <small>(${e.name})</small>`,
      search: normalizeSearchText(val.replace(/\s*(?:\([^)]*\)|\[[^\]]*\])/g, "")),
      searchParent: normalizeSearchText(e.name),
    })),
  ),
);

const frasesFetesIndex = entries.flatMap((e, i) =>
  frasesFetesFields.flatMap((field) =>
    (e[field] || []).map((val) => ({
      id: `entry-${i}`,
      val,
      display: val,
      search: normalizeSearchText(val.replace(/\s*(?:\([^)]*\)|\[[^\]]*\])/g, "")),
    })),
  ),
);

const isMobile = /Android|iPad|iPhone/i.test(navigator.userAgent);

let lastUsedInput = null;
let highlightedEl = null;

function highlightEntry(id, val) {
  const entryEl = document.getElementById(id);
  if (!entryEl) {
    return entryEl;
  }
  const li = val
    ? ([...entryEl.querySelectorAll("li")].find((li) => li.textContent.trim() === val.trim()) ?? null)
    : null;
  const target = li ?? entryEl;
  if (highlightedEl) {
    highlightedEl.classList.remove("search-highlight");
  }
  highlightedEl = target;
  requestAnimationFrame(() => target.classList.add("search-highlight"));
  const field = li?.closest(".entry-field");
  const isFirstField = field && field === entryEl.querySelector(".entry-field");
  return isFirstField ? entryEl : (field ?? entryEl);
}

function createSearch(inputEl, extraOptions = {}) {
  const el = inputEl.closest(".search-form");
  inputEl.addEventListener("focus", () => {
    lastUsedInput = inputEl;
  });
  const instance = createAutocomplete({
    containerElement: el,
    inputElement: inputEl,
    displayKey: "display",
    searchKey: "search",
    onSelect: (entry) => {
      inputEl.value = "";
      const target = highlightEntry(entry.id, entry.val);
      // On Android Chrome, scrollIntoView fires while the keyboard is still open,
      // landing the element in the middle of the screen. Blur first to dismiss the
      // keyboard, then delay the scroll until the viewport has resized.
      if (isMobile) {
        inputEl.blur();
      }
      setTimeout(
        () => {
          target?.scrollIntoView({ behavior: "instant", block: "start" });
        },
        isMobile ? 300 : 0,
      );
    },
    enableTextSelect: isMobile,
    ...extraOptions,
  });

  window.addEventListener("pageshow", () => {
    inputEl.value = "";
    instance.close();
  });
}

function rankMatch(s, term) {
  if (s === term) {
    return 0;
  }
  if (s.startsWith(term)) {
    return 1;
  }
  if (s.split(/[\s-]+/).some((w) => w.startsWith(term))) {
    return 2;
  }
  if (s.includes(term)) {
    return 3;
  }
  return Number.POSITIVE_INFINITY;
}

const motsOptions = {
  data: motsIndex,
  filterFunction: (items, _searchTerm, searchTermNormalized) =>
    items.filter(
      (entry) => entry.search.includes(searchTermNormalized) || entry.searchParent.includes(searchTermNormalized),
    ),
  sortFunction: (items, _searchTerm, searchTermNormalized) => {
    // 0: content+parent exact
    // 1: content exact
    // 2: content (any) + parent exact  ← beats parent-exact-alone
    // 3: parent exact only
    // 4: content starts-with
    // 5: content word-starts
    // 6: parent word-starts
    // 7: content contains
    // 8: parent starts-with
    // 9: parent contains
    const rank = (item) => {
      const r = rankMatch(item.search, searchTermNormalized);
      const pr = rankMatch(item.searchParent, searchTermNormalized);
      if (r === 0 && pr === 0) {
        return 0;
      }
      if (r === 0) {
        return 1;
      }
      if (r < Number.POSITIVE_INFINITY && pr === 0) {
        return 2;
      }
      if (pr === 0) {
        return 3;
      }
      if (r === 1) {
        return 4;
      }
      if (r === 2) {
        return 5;
      }
      if (pr === 2) {
        return 6;
      }
      if (r === 3) {
        return 7;
      }
      if (pr === 1) {
        return 8;
      }
      if (pr === 3) {
        return 9;
      }
      return Number.POSITIVE_INFINITY;
    };
    return items.sort((a, b) => {
      const rankDiff = rank(a) - rank(b);
      if (rankDiff !== 0) {
        return rankDiff;
      }
      return a.search.localeCompare(b.search, "ca");
    });
  },
};

const motsInput = document.getElementById("search-mots");
if (motsInput) {
  createSearch(motsInput, motsOptions);
}

const frasesFetesInput = document.getElementById("search-frases");
if (frasesFetesInput) {
  createSearch(frasesFetesInput, { data: frasesFetesIndex });
}

const backToTop = document.getElementById("back-to-top");
const scrollThreshold = 300;

setInterval(() => {
  backToTop.classList.toggle("visible", window.scrollY > scrollThreshold);
}, 250);

backToTop.addEventListener("click", (e) => {
  e.preventDefault();
  document.querySelector("section.content").scrollIntoView({ behavior: "instant" });
  if (!isMobile) {
    (lastUsedInput ?? document.getElementById("search-mots")).focus();
  }
});
