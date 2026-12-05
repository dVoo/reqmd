/* reqmd site — search, theme, copy buttons, mobile nav, focus trap */
(function () {
  "use strict";

  // ---- Theme toggle --------------------------------------------------------
  const themeBtn = document.querySelector("[data-theme-toggle]");
  if (themeBtn) {
    themeBtn.addEventListener("click", () => {
      // Read the user's *intent* from localStorage, not the resolved
      // value on the document (which may have been overwritten by the
      // "system" -> light/dark resolution in head.html).
      let cur;
      try { cur = localStorage.getItem("reqmd-theme") || "system"; } catch (e) { cur = "system"; }
      const next = cur === "system" ? "light" : cur === "light" ? "dark" : "system";
      if (next === "system") {
        const sys = window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
        document.documentElement.dataset.theme = sys;
      } else {
        document.documentElement.dataset.theme = next;
      }
      try { localStorage.setItem("reqmd-theme", next); } catch (e) {}
    });
  }

  // ---- Mobile nav drawer ---------------------------------------------------
  const navToggle = document.querySelector("[data-nav-toggle]");
  const primaryNav = document.querySelector(".primary-nav");
  if (navToggle && primaryNav) {
    navToggle.addEventListener("click", () => {
      const open = primaryNav.classList.toggle("is-open");
      navToggle.setAttribute("aria-expanded", open ? "true" : "false");
    });
    // close on link click
    primaryNav.addEventListener("click", (e) => {
      if (e.target.closest("a")) {
        primaryNav.classList.remove("is-open");
        navToggle.setAttribute("aria-expanded", "false");
      }
    });
  }

  // ---- Copy buttons --------------------------------------------------------
  document.addEventListener("click", (e) => {
    const btn = e.target.closest("[data-copy-target]");
    if (!btn) return;
    const id = btn.getAttribute("data-copy-target");
    const pre = document.getElementById(id);
    if (!pre) return;
    const text = pre.innerText;
    const done = () => {
      btn.classList.add("is-copied");
      const span = btn.querySelector("span");
      if (span) {
        const orig = span.textContent;
        span.textContent = "Copied";
        setTimeout(() => { span.textContent = orig; btn.classList.remove("is-copied"); }, 1200);
      }
    };
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).then(done);
    } else {
      const ta = document.createElement("textarea");
      ta.value = text; document.body.appendChild(ta);
      ta.select();
      try { document.execCommand("copy"); done(); } catch (e) {}
      document.body.removeChild(ta);
    }
  });

  // ---- Mermaid auto-init ---------------------------------------------------
  function initMermaid() {
    if (!window.mermaid) return;
    const dark = document.documentElement.dataset.theme === "dark"
      || (document.documentElement.dataset.theme === "system" && window.matchMedia("(prefers-color-scheme: dark)").matches);
    window.mermaid.initialize({
      startOnLoad: true,
      theme: dark ? "dark" : "neutral",
      securityLevel: "strict",
      themeVariables: {
        fontFamily: 'ui-monospace, "JetBrains Mono", "SF Mono", monospace',
        fontSize: "14px",
      },
    });
  }
  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", initMermaid);
  } else {
    initMermaid();
  }
  setTimeout(initMermaid, 250);

  // ---- TOC active-section highlight via IntersectionObserver --------------
  if ("IntersectionObserver" in window) {
    const tocLinks = document.querySelectorAll("#TableOfContents a[href^='#']");
    if (tocLinks.length > 0) {
      const ids = Array.from(tocLinks).map(a => a.getAttribute("href").slice(1));
      const headings = ids.map(id => document.getElementById(id)).filter(Boolean);
      if (headings.length > 0) {
        const obs = new IntersectionObserver((entries) => {
          for (const entry of entries) {
            if (entry.isIntersecting) {
              tocLinks.forEach((a) => a.classList.remove("active"));
              const active = document.querySelector("#TableOfContents a[href='#" + entry.target.id + "']");
              if (active) active.classList.add("active");
            }
          }
        }, { rootMargin: "-30% 0% -60% 0%" });
        headings.forEach(h => obs.observe(h));
      }
    }
  }

  // ---- FAQ filter (progressive enhancement) --------------------------------
  const faqInput = document.querySelector("[data-faq-filter]");
  if (faqInput) {
    const faqBox = document.querySelector("[data-faq-filter-box]");
    const faqCards = Array.from(document.querySelectorAll(".faq-grid .faq-card"));
    const faqGrids = Array.from(document.querySelectorAll(".faq-grid"));
    const faqCount = document.querySelector("[data-faq-count]");
    const faqEmpty = document.querySelector("[data-faq-empty]");
    if (faqBox) faqBox.hidden = false;

    const applyFaqFilter = () => {
      const q = faqInput.value.trim().toLowerCase();
      let shown = 0;
      for (const card of faqCards) {
        const hit = !q || card.textContent.toLowerCase().includes(q);
        card.hidden = !hit;
        if (hit) shown++;
      }
      for (const grid of faqGrids) {
        const empty = !grid.querySelector(".faq-card:not([hidden])");
        grid.hidden = empty;
        const heading = grid.previousElementSibling;
        if (heading && heading.tagName === "H2") heading.hidden = empty;
      }
      if (faqCount) faqCount.textContent = q ? shown + " of " + faqCards.length + " questions" : "";
      if (faqEmpty) faqEmpty.hidden = !q || shown > 0;
    };

    faqInput.addEventListener("input", applyFaqFilter);
    applyFaqFilter();
  }

  // ---- Search --------------------------------------------------------------
  const modal = document.querySelector("[data-search-modal]");
  if (!modal) return;

  const backdrop = modal.querySelector("[data-search-backdrop]");
  const openBtn = document.querySelector("[data-search-open]");
  const input = modal.querySelector("[data-search-input]");
  const results = modal.querySelector("[data-search-results]");
  const panel = modal.querySelector(".search-panel");

  // Orama is imported lazily from a pinned CDN bundle (nothing is vendored).
  const ORAMA_URL = "https://cdn.jsdelivr.net/npm/@orama/orama@3.1.18/+esm";
  const INDEX_URL = modal.dataset.indexUrl || "/index.json";
  const SEARCH_SCHEMA = {
    id: "string",
    url: "string",
    pageTitle: "string",
    heading: "string",
    section: "enum",
    synonyms: "string",
    body: "string",
  };
  const SEARCH_PROPERTIES = ["heading", "synonyms", "pageTitle", "body"];
  const SEARCH_BOOST = { heading: 4, synonyms: 3, pageTitle: 2.5, body: 1 };
  const STOP_WORDS = (
    "a an and are as at be by can do does for from how i in is it of on or " +
    "that the this to what when where which with"
  ).split(" ");
  const QUERY_LIMIT = 12;
  const MAX_RESULTS = 10;
  const SNIPPET_LEN = 160;
  const DEBOUNCE_MS = 80;

  let orama = null;
  let db = null;
  let dbPromise = null;
  let requestId = 0;
  let debounceTimer = null;
  let activeSection = "";
  let lastTerm = "";
  let focusIdx = -1;
  let currentResults = [];
  let lastFocused = null;

  function escapeHtml(s) {
    return String(s == null ? "" : s).replace(/[&<>"']/g, (c) => ({
      "&": "&amp;", "<": "&lt;", ">": "&gt;", "\"": "&quot;", "'": "&#39;",
    }[c]));
  }

  function escapeRegExp(s) {
    return String(s).replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  }

  // Highlighting runs on the raw text and escapes each slice: terms are never
  // replaced inside already-escaped HTML.
  function buildHighlightedSnippet(text, rawQuery, maxLen) {
    const clean = String(text || "").replace(/\s+/g, " ").trim();
    if (!clean) return "";
    maxLen = maxLen || SNIPPET_LEN;
    const terms = String(rawQuery || "").toLowerCase().split(/\s+/).filter((t) => t.length >= 2);
    const lower = clean.toLowerCase();
    let first = -1;
    for (const t of terms) {
      const i = lower.indexOf(t);
      if (i !== -1 && (first === -1 || i < first)) first = i;
    }
    let start = 0;
    if (first > 40) start = Math.max(0, first - 45);
    const end = Math.min(clean.length, start + maxLen);
    const snippet = clean.slice(start, end);
    const spans = [];
    for (const t of terms) {
      const re = new RegExp(escapeRegExp(t), "gi");
      let m;
      while ((m = re.exec(snippet)) !== null) {
        spans.push([m.index, m.index + m[0].length]);
        re.lastIndex = m.index + 1;
      }
    }
    spans.sort((a, b) => a[0] - b[0]);
    const merged = [];
    for (const s of spans) {
      const prev = merged[merged.length - 1];
      if (prev && s[0] <= prev[1]) prev[1] = Math.max(prev[1], s[1]);
      else merged.push([s[0], s[1]]);
    }
    let out = start > 0 ? "…" : "";
    let pos = 0;
    for (const [s, e] of merged) {
      out += escapeHtml(snippet.slice(pos, s)) + "<mark>" + escapeHtml(snippet.slice(s, e)) + "</mark>";
      pos = e;
    }
    out += escapeHtml(snippet.slice(pos));
    if (end < clean.length) out += "…";
    return out;
  }

  // Single-flight, lazily created database. The promise is cleared on failure
  // so a later call can retry.
  function loadIndex() {
    if (dbPromise) return dbPromise;
    dbPromise = Promise.all([
      import(ORAMA_URL),
      fetch(INDEX_URL, { credentials: "same-origin" }).then((res) => {
        if (!res.ok) throw new Error("index.json " + res.status);
        return res.json();
      }),
    ]).then(([bundle, docs]) => {
      orama = bundle && typeof bundle.create === "function" ? bundle : bundle.default;
      const database = orama.create({
        schema: SEARCH_SCHEMA,
        components: {
          tokenizer: {
            language: "english",
            stemming: true,
            stemmerSkipProperties: ["id", "url"],
            stopWords: STOP_WORDS,
          },
        },
      });
      orama.insertMultiple(database, docs);
      db = database;
      return database;
    }).catch((err) => {
      dbPromise = null;
      db = null;
      throw err;
    });
    return dbPromise;
  }

  // The english tokenizer keeps "-" inside tokens, so strip leading dashes on
  // both the index and the query side ("--disjoint-check" -> "disjoint-check").
  function normalizeTerm(raw) {
    return String(raw == null ? "" : raw).replace(/(^|[^A-Za-z0-9-])--?(?=[A-Za-z])/g, "$1").trim();
  }

  async function runSearch(rawTerm, section) {
    if (!db) await loadIndex();
    const term = normalizeTerm(rawTerm);
    if (!term) return { hits: [], facets: {} };
    const words = term.split(/\s+/).filter(Boolean);
    const tolerance = words.some((w) => w.length >= 4) ? 1 : 0;

    const query = (threshold) => {
      const params = {
        term,
        tolerance,
        limit: QUERY_LIMIT,
        properties: SEARCH_PROPERTIES,
        boost: SEARCH_BOOST,
        facets: { section: {} },
        threshold,
      };
      if (section) params.where = { section: { eq: section } };
      return orama.search(db, params);
    };

    let res = await query(0);
    if (((res && res.hits) || []).length < 3 && words.length > 1) {
      const relaxed = await query(1);
      if (relaxed && relaxed.hits) res = relaxed;
    }

    const facets = (res && res.facets && res.facets.section && res.facets.section.values) || {};
    const seen = new Set();
    const hits = [];
    for (const hit of (res && res.hits) || []) {
      const doc = hit && hit.document;
      if (!doc || seen.has(doc.url)) continue;
      seen.add(doc.url);
      hits.push(hit);
      if (hits.length >= MAX_RESULTS) break;
    }
    return { hits, facets };
  }

  function renderFacets(facets) {
    const names = Object.keys(facets || {});
    // Keep the chips on screen while a section filter is active, otherwise the
    // single remaining facet would leave the user unable to clear it.
    if (names.length <= 1 && !activeSection) return "";
    const chips = [
      '<button type="button" class="search-chip' + (activeSection ? "" : " is-active") +
        '" data-facet="">All</button>',
    ];
    for (const name of names) {
      const count = facets[name];
      if (!count) continue;
      chips.push(
        '<button type="button" class="search-chip' + (name === activeSection ? " is-active" : "") +
          '" data-facet="' + escapeHtml(name) + '">' +
          escapeHtml(name) + " (" + Number(count) + ")</button>"
      );
    }
    return '<div class="search-facets">' + chips.join("") + "</div>";
  }

  function renderResults(hits, facets) {
    currentResults = hits;
    focusIdx = hits.length ? 0 : -1;
    if (!hits.length) {
      results.innerHTML = '<div class="search-empty">No results. Try a different query.</div>';
      return;
    }
    const rows = hits.map((hit, i) => {
      const doc = hit.document;
      const heading = doc.heading || doc.pageTitle || "";
      // Index data is same-origin and generated by Hugo, but keep the only
      // unvalidated sink (an href) from ever being an off-site scheme.
      const href = /^\//.test(doc.url || "") ? doc.url : "/";
      const crumb = doc.heading && doc.heading !== doc.pageTitle
        ? '<div class="search-result-crumb">' + escapeHtml(doc.pageTitle) + "</div>"
        : "";
      return '<a class="search-result' + (i === focusIdx ? " is-focused" : "") +
        '" href="' + escapeHtml(href) + '" data-result-idx="' + i + '">' +
        '<div class="search-result-meta">' +
        '<span class="search-result-badge">' + escapeHtml(doc.section) + "</span>" +
        crumb +
        "</div>" +
        '<div class="search-result-title">' + escapeHtml(heading) + "</div>" +
        '<div class="search-result-summary">' +
        buildHighlightedSnippet(doc.body, lastTerm, SNIPPET_LEN) +
        "</div>" +
        "</a>";
    }).join("");
    results.innerHTML = renderFacets(facets) + rows;
  }

  function showMessage(text) {
    currentResults = [];
    focusIdx = -1;
    results.innerHTML = '<div class="search-empty">' + escapeHtml(text) + "</div>";
  }

  function runQuery(rawQuery) {
    const term = String(rawQuery == null ? "" : rawQuery).trim();
    lastTerm = normalizeTerm(term);
    if (!term) {
      requestId++;
      activeSection = "";
      showMessage("Type to search the docs.");
      return Promise.resolve();
    }
    const id = ++requestId;
    return runSearch(term, activeSection).then(({ hits, facets }) => {
      if (id !== requestId) return;
      renderResults(hits, facets);
    }).catch(() => {
      if (id !== requestId) return;
      showMessage("Search index unavailable. Try again in a moment.");
    });
  }

  function openSearch() {
    lastFocused = document.activeElement;
    modal.hidden = false;
    modal.setAttribute("aria-hidden", "false");
    document.body.style.overflow = "hidden";
    input.focus();
    // Warm the lazy import/fetch; failures are handled per query.
    loadIndex().catch(() => {});
    if (input.value.trim()) {
      runQuery(input.value);
    } else {
      showMessage("Type to search the docs.");
    }
  }

  function closeSearch() {
    modal.hidden = true;
    modal.setAttribute("aria-hidden", "true");
    document.body.style.overflow = "";
    requestId++;
    if (debounceTimer) { clearTimeout(debounceTimer); debounceTimer = null; }
    input.value = "";
    results.innerHTML = "";
    activeSection = "";
    focusIdx = -1;
    currentResults = [];
    if (lastFocused && typeof lastFocused.focus === "function") lastFocused.focus();
  }

  function updateFocus() {
    results.querySelectorAll(".search-result").forEach((el, i) => {
      el.classList.toggle("is-focused", i === focusIdx);
      if (i === focusIdx) el.scrollIntoView({ block: "nearest" });
    });
  }

  if (openBtn) openBtn.addEventListener("click", openSearch);
  if (backdrop) backdrop.addEventListener("click", closeSearch);

  if (input) {
    input.addEventListener("input", () => {
      if (debounceTimer) clearTimeout(debounceTimer);
      const value = input.value;
      debounceTimer = setTimeout(() => {
        debounceTimer = null;
        runQuery(value);
      }, DEBOUNCE_MS);
    });
  }

  // Facet chips are delegated: their markup is rewritten on every render.
  results.addEventListener("click", (e) => {
    const chip = e.target.closest("[data-facet]");
    if (!chip) return;
    e.preventDefault();
    if (debounceTimer) { clearTimeout(debounceTimer); debounceTimer = null; }
    const next = chip.getAttribute("data-facet") || "";
    activeSection = next === activeSection ? "" : next;
    runQuery(input.value);
  });

  document.addEventListener("keydown", (e) => {
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
      e.preventDefault();
      if (e.repeat) return;
      if (modal.hidden) openSearch(); else closeSearch();
      return;
    }
    if (e.key === "Escape" && !modal.hidden) {
      closeSearch();
      return;
    }
    if (!modal.hidden) {
      if (e.key === "ArrowDown") { e.preventDefault(); focusIdx = Math.min(focusIdx + 1, currentResults.length - 1); updateFocus(); }
      if (e.key === "ArrowUp") { e.preventDefault(); focusIdx = Math.max(focusIdx - 1, 0); updateFocus(); }
      // Only when the caret is in the input: Enter on a focused result link or
      // facet chip must keep its native behaviour.
      if (e.key === "Enter" && focusIdx >= 0 && document.activeElement === input) {
        const hit = currentResults[focusIdx];
        if (hit && hit.document && hit.document.url) {
          e.preventDefault();
          window.location.href = hit.document.url;
        }
      }
    }
  });

  // Focus trap inside the search modal
  document.addEventListener("focusin", (e) => {
    if (modal.hidden) return;
    if (!panel.contains(e.target)) {
      // pull focus back to input
      e.stopPropagation();
      input.focus();
    }
  });
})();
