import rawData from "../data/gentilicis.json" with { type: "json" };
import { createAutocomplete, normalizeSearchText } from "./autocomplete.js";

const entries = rawData.entries;

const llocIndex = entries.map((e, i) => ({
  id: `entry-${i}`,
  display: e.name,
  search: normalizeSearchText(e.name),
}));

const malnomsIndex = entries.flatMap((e, i) =>
  [...(e["malnoms (gentilici)"] || []), ...(e["malnoms (població)"] || [])].map((m) => ({
    id: `entry-${i}`,
    val: m,
    display: `${m} <small>(${e.name})</small>`,
    search: normalizeSearchText(m.replace(/\s*\([^)]*\)/g, "")),
  })),
);

const ditesIndex = entries.flatMap((e, i) =>
  (e.dites || []).map((dita) => ({
    id: `entry-${i}`,
    val: dita,
    display: dita,
    search: normalizeSearchText(dita),
  })),
);

const isMobile = /Android|iPad|iPhone/i.test(navigator.userAgent);

let lastUsedInput = null;
let highlightedEl = null;

function highlightEntry(id, val) {
  const entryEl = document.getElementById(id);
  if (!entryEl) {
    return;
  }
  let lis;
  if (entryEl.classList.contains("malnoms-region")) {
    lis = [];
    let sibling = entryEl.nextElementSibling;
    while (sibling && !sibling.id) {
      lis.push(...sibling.querySelectorAll("li"));
      sibling = sibling.nextElementSibling;
    }
  } else {
    lis = [...entryEl.querySelectorAll("li")];
  }
  const target = val ? (lis.find((li) => li.textContent.trim() === val.trim()) ?? entryEl) : entryEl;
  if (highlightedEl) {
    highlightedEl.classList.remove("search-highlight");
  }
  highlightedEl = target;
  if (!target.classList.contains("malnoms-region") && !target.classList.contains("malnoms-entry")) {
    requestAnimationFrame(() => target.classList.add("search-highlight"));
  }
}

function createSearch(containerEl, data) {
  const inputEl = containerEl.querySelector("input[type=search]");
  inputEl.addEventListener("focus", () => {
    lastUsedInput = inputEl;
  });
  const instance = createAutocomplete({
    containerElement: containerEl,
    inputElement: inputEl,
    data,
    displayKey: "display",
    searchKey: "search",
    onSelect: (entry) => {
      inputEl.value = "";
      highlightEntry(entry.id, entry.val);
      // On Android Chrome, scrollIntoView fires while the keyboard is still open,
      // landing the element in the middle of the screen. Blur first to dismiss the
      // keyboard, then delay the scroll until the viewport has resized.
      if (isMobile) {
        inputEl.blur();
      }
      setTimeout(
        () => {
          document.getElementById(entry.id)?.scrollIntoView({ behavior: "instant", block: "start" });
        },
        isMobile ? 300 : 0,
      );
    },
    enableTextSelect: isMobile,
  });

  window.addEventListener("pageshow", () => {
    inputEl.value = "";
    instance.close();
  });
}

for (const [selector, data] of [
  ['[data-search="lloc"]', llocIndex],
  ['[data-search="malnom"]', malnomsIndex],
  ['[data-search="dita"]', ditesIndex],
]) {
  const el = document.querySelector(selector);
  if (el) {
    createSearch(el, data);
  }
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
    (lastUsedInput ?? document.querySelector('[data-search="lloc"] input')).focus();
  }
});
