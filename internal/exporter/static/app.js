// reqmd HTML export client.
//
// The Document view is server-rendered and remains fully readable when this
// script fails or the page is opened offline. This controller adds: one
// filtering pipeline over the shared page model, three analytical views that
// render on demand (table, trace, coverage), authoritative URL state, and the
// palette/shortcut/dialog behaviour.
(function () {
  'use strict';

  // Coverage chip text, filled from the page model so the vocabulary lives in Go.
  var COVERAGE_LABELS = {};
  var VERDICT_ORDER = ['fail', 'inconclusive', 'skipped', 'pass'];

  function readJSON(id) {
    var el = document.getElementById(id);
    if (!el) return null;
    try { return JSON.parse(el.textContent); } catch { return null; }
  }

  function el(tag, props, children) {
    var node = document.createElement(tag);
    if (props) {
      Object.keys(props).forEach(function (k) {
        var v = props[k];
        if (v === null || v === undefined || v === false) return;
        if (k === 'text') { node.textContent = v; return; }
        if (k === 'className') { node.className = v; return; }
        node.setAttribute(k, v === true ? '' : v);
      });
    }
    (children || []).forEach(function (c) {
      if (c === null || c === undefined) return;
      node.appendChild(typeof c === 'string' ? document.createTextNode(c) : c);
    });
    return node;
  }

  function clear(node) { while (node.firstChild) node.removeChild(node.firstChild); }

  // safeHref rejects anything but a same-origin path or a web/mail scheme
  // before it is rendered or used for navigation. Exported links are built from
  // document paths, but a crafted spec can put "javascript:" in a path: the
  // export is an untrusted static artifact, so the sink is guarded rather than
  // trusted.
  //
  // A colon only introduces a scheme while it precedes the first path, query or
  // fragment character, so "sys.html#STD:001" and "#STD:001" stay same-origin
  // links, and "//host" (a network-path reference to another origin) is refused
  // before the path branch can see a leading slash.
  function safeHref(href) {
    if (!href) return '';
    var value = String(href).trim();
    if (/^[\/\\]{2}/.test(value)) return ''; // protocol- or network-relative
    if (/^(?:https?:|mailto:)/i.test(value)) return value;
    var colon = value.indexOf(':');
    if (colon === -1) return value; // a bare relative path
    var edge = value.search(/[\/?#]/);
    return edge !== -1 && colon > edge ? value : '';
  }

  // plainClick reports an unmodified primary click: the only one a link handler
  // may take over. Every other click belongs to the browser, so Ctrl/Cmd-click,
  // Shift-click, Alt-click and middle-click still open a new tab or window.
  function plainClick(e) {
    return e.button === 0 && !e.metaKey && !e.ctrlKey && !e.shiftKey && !e.altKey;
  }

  // navigate follows a link only after safeHref has vetted it, and uses
  // location.assign rather than assigning location.href: the export is an
  // untrusted static artefact, so the sink is explicit and guarded. It is
  // module-scoped because the project home navigates its catalog rows too.
  function navigate(href) {
    var target = safeHref(href);
    if (target) location.assign(target);
  }

  // safeFragment percent-decodes a URL fragment, keeping the raw text when the
  // escape is invalid: a hand-edited "#%zz" must not throw into the caller.
  function safeFragment(fragment) {
    try { return decodeURIComponent(fragment); } catch { return fragment; }
  }

  // findByAttr matches on an attribute value instead of a selector: an ID may
  // carry a quote or a backslash, which a selector would misparse.
  function findByAttr(root, selector, attr, value) {
    var nodes = root.querySelectorAll(selector);
    for (var i = 0; i < nodes.length; i++) {
      if (nodes[i].getAttribute(attr) === value) return nodes[i];
    }
    return null;
  }

  // ── cross-document search ──
  // Serve pages carry a search endpoint on <body>; an export never sets one and
  // references the search-index.js file beside index.html instead. The root
  // prefix is the path that reaches the export/serve root ("" on a page that
  // sits there).
  //
  // The two attribute names are assembled rather than spelled out: this script
  // is inlined into every page, and a literal would make an exported page look
  // like it carries serve chrome that it does not have.
  var BODY_SEARCH_ENDPOINT = 'data-search-' + 'endpoint';
  var BODY_ROOT_PREFIX = 'data-root-' + 'prefix';
  var SEARCH_DEBOUNCE_MS = 80;
  var SEARCH_LIMIT = 30;

  var searchConfigCache = null;
  function searchConfig() {
    if (searchConfigCache) return searchConfigCache;
    var body = document.body;
    var endpoint = body ? (body.getAttribute(BODY_SEARCH_ENDPOINT) || '') : '';
    searchConfigCache = {
      endpoint: endpoint,
      rootPrefix: body ? (body.getAttribute(BODY_ROOT_PREFIX) || '') : '',
      server: endpoint !== ''
    };
    return searchConfigCache;
  }

  // normalize lowercases and drops everything that is not a letter or a
  // digit, so "sys_fmt-1", "SYS.FMT.1" and "sysfm1" compare equal. Non-ASCII
  // letters fall outside a-z, so "Ärger" normalises to "rger".
  function normalize(s) {
    return (s || '').toLowerCase().replace(/[^a-z0-9]/g, '');
  }

  // denseStartsSegment reports whether the separator-free query starts one of
  // the ID's segments after the document prefix: for "SW-GRA-001", "swgra" and
  // "gra" hit and "graph" does not.
  function denseStartsSegment(id, denseQuery) {
    var segments = id.toLowerCase().split(/[^a-z0-9]+/).filter(Boolean);
    for (var i = 1; i < segments.length; i++) {
      if (segments[i].indexOf(denseQuery) === 0) return true;
    }
    return false;
  }

  // idSegmentStart reports whether q starts one of the ID's segments,
  // separators included ("fmt" in "sys-fmt-001").
  function idSegmentStart(id, q) {
    var at = id.indexOf(q);
    while (at !== -1) {
      if (at > 0 && !/[a-z0-9]/.test(id[at - 1])) return true;
      at = id.indexOf(q, at + 1);
    }
    return false;
  }

  function queryTerms(q) {
    return (q || '').toLowerCase().split(/\s+/).filter(function (t) { return t.length > 0; });
  }

  // ── compact cross-document index (export mode) ──
  // An export ships search-index.js beside index.html: one record per
  // requirement carrying metadata and attribute tags only, never a body. The
  // index is built on the first query, so a page nobody searches pays nothing.
  var compactPayload;
  function compactRecords() {
    if (compactPayload === undefined) {
      compactPayload = Array.isArray(window.__REQMD_SEARCH_INDEX__) ? window.__REQMD_SEARCH_INDEX__ : null;
    }
    return compactPayload;
  }

  var compactEntryCache;
  function compactEntries() {
    if (compactEntryCache !== undefined) return compactEntryCache;
    compactEntryCache = null;
    var records = compactRecords();
    if (!records) return null;
    var entries = [];
    records.forEach(function (r) {
      if (!r || !r.id) return;
      var tags = Array.isArray(r.a) ? r.a.map(String) : [];
      var idTokens = fieldTokens(r.id);
      var titleTokens = fieldTokens(r.t);
      var docTokens = fieldTokens(r.dt);
      var tagTokens = fieldTokens(tags.join(' '));
      entries.push({
        rec: r,
        tags: tags,
        idLower: String(r.id).toLowerCase(),
        idDense: normalize(r.id),
        docId: String(r.d || ''),
        status: String(r.s || ''),
        verdict: String(r.v || ''),
        idTokens: idTokens,
        titleTokens: titleTokens,
        docTokens: docTokens,
        tagTokens: tagTokens,
        tokens: idTokens.concat(titleTokens, docTokens, tagTokens)
      });
    });
    compactEntryCache = entries;
    return entries;
  }

  // fieldTokens indexes one field for AND matching: its words plus the
  // separator-free spelling, so "safety.asil" finds the tag "safety.asil=D".
  // Like normalize it is ASCII-only: an accented word keeps its ASCII letters.
  function fieldTokens(text) {
    var tokens = String(text === undefined || text === null ? '' : text)
      .toLowerCase().split(/[^a-z0-9]+/).filter(function (t) { return t.length > 0; });
    if (tokens.length > 1) tokens.push(tokens.join(''));
    return tokens;
  }

  // compactQuery pre-normalises the terms once per keystroke: a trailing "s" on
  // a term of four or more characters is dropped, so "requirements" still
  // finds "requirement". The relaxation gate measures the dense form, because
  // that is the string the typo pass compares: "---z" is four characters raw
  // but one character dense, so it must not loosen to a single-letter token.
  function compactQuery(q) {
    var raw = (q || '').toLowerCase().trim();
    var terms = queryTerms(q).map(function (term) {
      var stem = term.length >= 4 && term.charAt(term.length - 1) === 's' ? term.slice(0, -1) : term;
      var dense = normalize(stem);
      return { token: stem, dense: dense, wide: dense.length >= 4 };
    });
    return {
      raw: raw,
      dense: normalize(raw),
      terms: terms
    };
  }

  // withinOneEdit reports whether one string is at most one insertion,
  // deletion, substitution or transposition away from the other.
  function withinOneEdit(a, b) {
    if (a === b) return true;
    var la = a.length, lb = b.length;
    if (Math.abs(la - lb) > 1) return false;
    var i = 0;
    while (i < la && i < lb && a.charAt(i) === b.charAt(i)) i++;
    if (la === lb) {
      if (a.slice(i + 1) === b.slice(i + 1)) return true;
      return a.charAt(i) === b.charAt(i + 1) && a.charAt(i + 1) === b.charAt(i) &&
        a.slice(i + 2) === b.slice(i + 2);
    }
    return la > lb ? a.slice(i + 1) === b.slice(i) : a.slice(i) === b.slice(i + 1);
  }

  // tokenHit reports whether one token carries a term. The typo pass is only
  // reached from a second attempt, and only for terms the relaxation marked.
  // An empty dense form ("----" normalises to "") is within one edit of any
  // one-character token, so it is guarded like the strict path guards it.
  function tokenHit(tokens, term, fuzzy) {
    for (var i = 0; i < tokens.length; i++) {
      if (tokens[i].indexOf(term.token) !== -1) return true;
      if (term.dense && term.dense !== term.token && tokens[i].indexOf(term.dense) !== -1) return true;
    }
    if (!fuzzy || !term.fuzzy) return false;
    for (var j = 0; j < tokens.length; j++) {
      if (withinOneEdit(term.token, tokens[j])) return true;
      if (term.dense && withinOneEdit(term.dense, tokens[j])) return true;
    }
    return false;
  }

  // allTermsIn applies AND semantics: every query term must hit the field.
  function allTermsIn(tokens, terms, fuzzy) {
    for (var i = 0; i < terms.length; i++) {
      if (!tokenHit(tokens, terms[i], fuzzy)) return false;
    }
    return true;
  }

  // strictTermHit reports whether a term matches any record without the typo
  // pass; the relaxation uses it to leave already-matching terms strict.
  function strictTermHit(entries, term) {
    for (var i = 0; i < entries.length; i++) {
      if (allTermsIn(entries[i].tokens, [term], false)) return true;
    }
    return false;
  }

  // markRelaxedTerms honours the one-edit rule: only terms of four or more
  // characters that strict matching missed everywhere may be forgiven, so one
  // long typo does not loosen the terms that already hit.
  function markRelaxedTerms(entries, query) {
    var relaxed = false;
    query.terms.forEach(function (term) {
      term.fuzzy = term.wide && !strictTermHit(entries, term);
      if (term.fuzzy) relaxed = true;
    });
    return relaxed;
  }

  // compactScore ranks one exported record against a prepared query; -1 means
  // no match. Every tier keeps AND semantics across the terms:
  //   0    the query is the ID
  //   0.5  the ID starts with the query, so a leading segment outranks the same
  //        segment text appearing later in a prefixed ID
  //   1    the query starts an ID segment ("fmt" finds "SYS-FMT-001")
  //   2    every term occurs in the ID's tokens
  //   3    every term occurs in the title; 3.4 in the document title, 3.6 in
  //        the attribute tags, so the field carrying the hit breaks the tie
  //   4    the terms are spread across fields (a title word plus a tag)
  function compactScore(entry, q, fuzzy) {
    if (entry.idLower === q.raw) return 0;
    if (!fuzzy) {
      if (entry.idLower.indexOf(q.raw) === 0) return 0.5;
      if (q.dense && entry.idDense.indexOf(q.dense) === 0) return 0.5;
      if (idSegmentStart(entry.idLower, q.raw)) return 1;
      if (q.dense && denseStartsSegment(entry.idLower, q.dense)) return 1;
    }
    if (allTermsIn(entry.idTokens, q.terms, fuzzy)) return 2;
    if (allTermsIn(entry.titleTokens, q.terms, fuzzy)) return 3;
    if (allTermsIn(entry.docTokens, q.terms, fuzzy)) return 3.4;
    if (allTermsIn(entry.tagTokens, q.terms, fuzzy)) return 3.6;
    if (allTermsIn(entry.tokens, q.terms, fuzzy)) return 4;
    return -1;
  }

  // classToken turns a server value into a class-name suffix. Statuses and
  // verdicts are schema-constrained, but the row is built from JSON.
  function classToken(s) {
    return String(s || '').toLowerCase().replace(/[^a-z0-9_-]+/g, '-').replace(/^-+|-+$/g, '');
  }

  // highlightTerms mirrors the matcher's term normalisation, so a snippet marks
  // the same words the matcher hit ("requirements" marks "requirement"). The
  // separator-free spelling the matcher also tries never appears verbatim in a
  // snippet, so only the stemming is mirrored here.
  function highlightTerms(q) {
    var out = [];
    queryTerms(q).forEach(function (term) {
      out.push(term);
      if (term.length >= 4 && term.charAt(term.length - 1) === 's') out.push(term.slice(0, -1));
    });
    return out;
  }

  // highlightSnippet wraps the matched query terms in <mark>. The snippet is
  // split into text nodes and marks, so it can never inject markup.
  function highlightSnippet(text, terms) {
    var source = String(text || '');
    if (!terms || !terms.length) return [source];
    var lower = source.toLowerCase();
    var ranges = [];
    terms.forEach(function (term) {
      var at = lower.indexOf(term);
      while (at !== -1) {
        ranges.push([at, at + term.length]);
        at = lower.indexOf(term, at + term.length);
      }
    });
    if (!ranges.length) return [source];
    ranges.sort(function (a, b) { return a[0] - b[0] || a[1] - b[1]; });
    var out = [];
    var pos = 0;
    ranges.forEach(function (r) {
      if (r[1] <= pos) return;
      var start = Math.max(r[0], pos);
      if (start > pos) out.push(source.slice(pos, start));
      out.push(el('mark', { text: source.slice(start, r[1]) }));
      pos = r[1];
    });
    if (pos < source.length) out.push(source.slice(pos));
    return out;
  }

  // normalizeSearchHit gives both modes the same row shape; a field the server
  // omits must not reach the DOM as undefined.
  function normalizeSearchHit(h) {
    return {
      id: String(h && h.id ? h.id : ''),
      title: (h && h.title) || '',
      docId: (h && h.docId) || '',
      docTitle: (h && h.docTitle) || '',
      level: (h && h.level) || '',
      status: (h && h.status) || '',
      verdict: (h && h.verdict) || '',
      snippet: (h && h.snippet) || '',
      href: (h && h.href) || '',
      matchKind: (h && h.matchKind) || 'text'
    };
  }

  function normalizeSearchResponse(res, q, filters) {
    var hits = res && res.hits ? res.hits : [];
    return {
      query: (res && res.query) || q || '',
      total: res && typeof res.total === 'number' ? res.total : hits.length,
      hits: hits.map(normalizeSearchHit),
      facets: (res && res.facets) || {},
      semantic: (res && res.semantic) || null,
      filters: filters || {}
    };
  }

  // createSearchProvider is the one cross-document search path: the palette and
  // the project-home input both go through it, so the two never disagree.
  // Server mode fetches the endpoint (debounced, abortable, sequence-guarded);
  // export mode filters the inline payload. onResult receives a normalized
  // response, or null when the query is empty and nothing is filtered.
  function createSearchProvider(onResult, limit) {
    var cfg = searchConfig();
    var max = limit || SEARCH_LIMIT;
    var timer = null;
    var controller = null;
    var seq = 0;

    function deliver(res) {
      onResult(res);
    }

    function emptyResponse(q, filters) {
      return { query: q, total: 0, hits: [], facets: {}, semantic: null, filters: filters };
    }

    // errorResponse marks a failed request, so the palette can say so instead
    // of rendering an empty list that reads as "no match".
    function errorResponse(q, filters) {
      var res = emptyResponse(q, filters);
      res.error = true;
      return res;
    }

    // firstFilterValue reads one kind's chip selection: a kind behaves like a
    // radio group, so only the first value can be active.
    function firstFilterValue(filters, kind) {
      var values = filters && filters[kind];
      return values && values.length ? values[0] : '';
    }

    // compactHit shapes an exported record exactly like a server hit, so one
    // row builder renders both modes. The record carries no body, so the
    // snippet names the attribute tags it does carry.
    function compactHit(entry) {
      var rec = entry.rec;
      return normalizeSearchHit({
        id: rec.id,
        title: rec.t,
        docId: rec.d,
        docTitle: rec.dt,
        level: rec.l,
        status: rec.s,
        verdict: rec.v,
        snippet: entry.tags.length ? entry.tags.join(' - ') : (rec.dt || ''),
        href: rec.h,
        matchKind: 'text'
      });
    }

    function compactMatch(entry, filters) {
      var doc = firstFilterValue(filters, 'doc');
      if (doc && entry.docId !== doc) return false;
      var status = firstFilterValue(filters, 'status');
      if (status && entry.status !== status) return false;
      var verdict = firstFilterValue(filters, 'verdict');
      if (verdict && entry.verdict !== verdict) return false;
      return true;
    }

    // compactFacets counts the matched and filtered set per chip kind, exactly
    // like the Go index: the chips scope the counts, so a selected chip narrows
    // its own facet. The chip universe only grows, so a value whose count drops
    // to zero stays selectable.
    function compactFacets(kept) {
      var facets = { doc: {}, status: {}, verdict: {} };
      function add(kind, value) {
        if (!value) return;
        facets[kind][value] = (facets[kind][value] || 0) + 1;
      }
      kept.forEach(function (entry) {
        add('doc', entry.docId);
        add('status', entry.status);
        add('verdict', entry.verdict);
      });
      return facets;
    }

    // compactResponse answers from the exported index: rank, retry once with
    // one-edit tolerance when nothing matched, then cut to the limit. A page
    // without an index answers null and the palette falls back to this
    // document's own requirements.
    function compactResponse(q, filters) {
      var entries = compactEntries();
      if (!entries) return null;
      var query = compactQuery(q);
      if (!query.terms.length) return emptyResponse(q, filters);
      var matched = [];
      function collect(fuzzy) {
        matched = [];
        entries.forEach(function (entry, i) {
          var score = compactScore(entry, query, fuzzy);
          if (score >= 0) matched.push({ entry: entry, score: score, index: i });
        });
      }
      collect(false);
      if (!matched.length && markRelaxedTerms(entries, query)) collect(true);
      matched.sort(function (a, b) { return a.score - b.score || a.index - b.index; });
      var kept = [];
      matched.forEach(function (m) {
        if (compactMatch(m.entry, filters)) kept.push(m.entry);
      });
      return {
        query: q,
        total: kept.length,
        hits: kept.slice(0, max).map(compactHit),
        facets: compactFacets(kept),
        semantic: null,
        filters: filters || {}
      };
    }

    function searchParams(q, filters) {
      var p = new URLSearchParams();
      p.set('q', q);
      p.set('limit', String(max));
      Object.keys(filters || {}).sort().forEach(function (kind) {
        var values = filters[kind];
        // The endpoint takes one value per filter kind; the chips behave like
        // radios so the client cannot ask for a scope the server cannot read.
        if (values && values.length) p.set(kind, values[0]);
      });
      return p;
    }

    // request runs one server query. The sequence guard keeps a slow response
    // from overwriting the list a newer keystroke already asked for, and the
    // aborted request cannot resolve into the box either.
    function request(q, filters) {
      var mine = ++seq;
      if (controller) controller.abort();
      controller = typeof AbortController !== 'undefined' ? new AbortController() : null;
      var url = cfg.endpoint + (cfg.endpoint.indexOf('?') === -1 ? '?' : '&') +
        searchParams(q, filters).toString();
      var init = { headers: { Accept: 'application/json' }, credentials: 'same-origin' };
      if (controller) init.signal = controller.signal;
      fetch(url, init).then(function (res) {
        if (!res.ok) throw new Error('search ' + res.status);
        return res.json();
      }).then(function (body) {
        if (mine !== seq) return;
        deliver(normalizeSearchResponse(body, q, filters));
      }).catch(function (err) {
        // A superseded or aborted request is not an error worth rendering.
        if (mine !== seq || (err && err.name === 'AbortError')) return;
        deliver(errorResponse(q, filters));
      });
    }

    // Empty query: local commands only, no request. The endpoint would answer
    // the same facets either way, and an empty palette must not cost a call.
    // Both modes answer on the same debounce: an export rescans the whole index
    // per keystroke, and its typo pass is the expensive half.
    function search(q, filters) {
      var query = (q || '').trim();
      var active = filters || {};
      if (timer) { clearTimeout(timer); timer = null; }
      if (!query) {
        if (controller) controller.abort();
        seq++;
        deliver(cfg.server ? emptyResponse(query, active) : compactResponse(query, active));
        return;
      }
      timer = setTimeout(function () {
        timer = null;
        if (cfg.server) request(query, active);
        else deliver(compactResponse(query, active));
      }, SEARCH_DEBOUNCE_MS);
    }

    return {
      server: cfg.server,
      rootPrefix: cfg.rootPrefix,
      crossDoc: cfg.server || !!compactRecords(),
      search: search
    };
  }

  // Attribute search/table limits: deep values stay searchable, but one
  // attribute must never own the search box or a table cell.
  var MAX_ATTR_SEARCH_DEPTH = 8;
  var MAX_CELL_KEYS = 2;
  var MAX_CELL_VAL_LEN = 24;
  var MAX_CELL_LEN = 60;

  // collectSearchTokens flattens an attribute value into searchable text: every
  // key and every leaf both match, depth-bounded as a cycle guard.
  function collectSearchTokens(v, out, depth) {
    if (v === null || v === undefined || depth > MAX_ATTR_SEARCH_DEPTH) return;
    if (Array.isArray(v)) {
      v.forEach(function (item) { collectSearchTokens(item, out, depth + 1); });
      return;
    }
    if (typeof v === 'object') {
      Object.keys(v).forEach(function (k) {
        out.push(k);
        collectSearchTokens(v[k], out, depth + 1);
      });
      return;
    }
    out.push(String(v));
  }

  function attrValues(node) {
    if (!node.attrs) return [];
    var out = [];
    Object.keys(node.attrs).forEach(function (k) {
      collectSearchTokens(node.attrs[k], out, 0);
    });
    return out;
  }

  // ── shareable URL state (pure; mirrors the filter chips the page renders) ──
  // Filters are repeated `f=attr:value` parameters. Only the first colon is
  // structural, so values may contain colons, commas, and any Unicode text.
  function decodeFilters(pairs) {
    var filters = {};
    (pairs || []).forEach(function (pair) {
      var i = pair.indexOf(':');
      if (i <= 0) return;
      var attr = pair.slice(0, i), value = pair.slice(i + 1);
      if (!value) return;
      if (!filters[attr]) filters[attr] = [];
      if (filters[attr].indexOf(value) === -1) filters[attr].push(value);
    });
    return filters;
  }

  function encodeFilters(filters) {
    var pairs = [];
    Object.keys(filters).sort().forEach(function (attr) {
      (filters[attr] || []).forEach(function (value) { pairs.push(attr + ':' + value); });
    });
    return pairs;
  }

  // An explicitly cleared filter set must round-trip as `f=`; otherwise the
  // document default (usually status=approved) would come back on reload.
  function encodeUrlState(s) {
    var p = new URLSearchParams();
    if (s.query) p.set('q', s.query);
    var pairs = encodeFilters(s.filters);
    if (pairs.length) pairs.forEach(function (pair) { p.append('f', pair); });
    else if (s.explicitFilters) p.set('f', '');
    if (s.view && s.view !== 'document') p.set('view', s.view);
    if (s.view === 'trace' && s.selected) p.set('req', s.selected);
    return p.toString();
  }

  function decodeUrlState(search) {
    var p = new URLSearchParams(search || '');
    var out = {
      query: p.get('q') || '',
      filters: {},
      explicitFilters: false,
      view: 'document',
      selected: p.get('req') || null
    };
    if (p.has('f')) {
      out.explicitFilters = true;
      out.filters = decodeFilters(p.getAll('f'));
    }
    var view = p.get('view');
    if (['document', 'table', 'trace', 'coverage'].indexOf(view) !== -1) out.view = view;
    return out;
  }

  // ── platform hint ──
  // The palette is ⌘K on macOS and Ctrl+K elsewhere; label the button the
  // way the reader's keyboard actually spells it.
  var IS_MAC = /Mac|iPhone|iPad|iPod/.test(navigator.platform || '');
  var MOD_LABEL = IS_MAC ? '\u2318K' : 'Ctrl K';

  function setupModHints() {
    Array.prototype.forEach.call(document.querySelectorAll('[data-mod-hint]'), function (b) {
      b.textContent = MOD_LABEL;
      if (b.getAttribute('data-mod-hint') === 'palette') {
        b.title = 'Command palette (' + MOD_LABEL + ')';
      }
    });
    // The shortcuts dialog spells the modifier the way the platform does too.
    Array.prototype.forEach.call(document.querySelectorAll('[data-mod-keys]'), function (dt) {
      dt.textContent = '';
      (IS_MAC ? ['\u2318'] : ['Ctrl']).concat('K').forEach(function (k) {
        var kb = document.createElement('kbd');
        kb.textContent = k;
        dt.appendChild(kb);
      });
    });
  }

  // ── theme ──
  // Mermaid replaces each <pre class="mermaid"> with an <svg>, so the diagram
  // source has to be stashed before that happens. The Mermaid script is
  // emitted before this one in document order, so its DOMContentLoaded
  // listener runs first — the stash must be here, at top level.
  Array.prototype.forEach.call(document.querySelectorAll('pre.mermaid'), function (p) {
    p.setAttribute('data-src', p.textContent);
  });

  // ── diagram enlargement ──
  // Mermaid swaps the stashed source for an <svg> asynchronously after load,
  // and again on every theme change. A child-list observer is the hook: no
  // timer, and the affordance appears only once a diagram has rendered.
  var LIGHTBOX_SUFFIX = '-lb';
  // Set by the document page, which owns the overlay stack.
  var openDiagramLightbox = null;

  function reEscape(s) { return s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'); }

  // A clone keeps every id, and Mermaid ids are page-global: an unsuffixed
  // second copy would steal url(#id) references from the original. Ids get a
  // suffix and references to them are rewritten by walking the DOM — a regex
  // over outerHTML would also rewrite diagram label text that looks like a ref.
  function cloneDiagram(svg) {
    var clone = svg.cloneNode(true);
    var ids = {};
    [clone].concat(Array.prototype.slice.call(clone.querySelectorAll('[id]'))).forEach(function (node) {
      var id = node.getAttribute('id');
      ids[id] = true;
      node.setAttribute('id', id + LIGHTBOX_SUFFIX);
    });
    var names = Object.keys(ids).sort(function (a, b) { return b.length - a.length; });
    if (!names.length) return clone;
    // Longest id first so `a` cannot match inside `a1`.
    var idsPattern = names.map(reEscape).join('|');
    var inRef = new RegExp('#(' + idsPattern + ')', 'g');
    // Bare ids in attribute lists such as aria-labelledby.
    var bareRef = new RegExp('(^|\\s)(' + idsPattern + ')(?=\\s|$)', 'g');
    // Mermaid's own stylesheet addresses nodes by class (`.nodeId`) as well as
    // by id, so class selectors inside the clone need the same suffix.
    var classRef = new RegExp('\\.(' + idsPattern + ')(?![\\w-])', 'g');
    function rewrite(value) {
      return value.replace(inRef, '#$1' + LIGHTBOX_SUFFIX).replace(bareRef, '$1$2' + LIGHTBOX_SUFFIX);
    }
    [clone].concat(Array.prototype.slice.call(clone.querySelectorAll('*'))).forEach(function (node) {
      Array.prototype.forEach.call(node.attributes, function (a) {
        node.setAttribute(a.name, rewrite(a.value));
      });
      if (node.tagName.toLowerCase() === 'style') {
        node.textContent = rewrite(node.textContent).replace(classRef, '.$1' + LIGHTBOX_SUFFIX);
      }
    });
    return clone;
  }

  function wireDiagram(p) {
    if (p.hasAttribute('data-lightbox') || !p.querySelector('svg')) return;
    p.setAttribute('data-lightbox', '');
    p.setAttribute('role', 'button');
    p.setAttribute('tabindex', '0');
    p.setAttribute('aria-label', 'Enlarge diagram');
    function open(e) {
      var svg = p.querySelector('svg');
      if (!openDiagramLightbox || !svg) return;
      e.preventDefault();
      openDiagramLightbox(svg);
    }
    p.addEventListener('click', open);
    p.addEventListener('keydown', function (e) {
      if (e.key === 'Enter' || e.key === ' ') open(e);
    });
  }

  function setupDiagrams() {
    var containers = document.querySelectorAll('pre.mermaid');
    if (!containers.length) return;
    var watch = new MutationObserver(function () {
      Array.prototype.forEach.call(document.querySelectorAll('pre.mermaid'), wireDiagram);
    });
    Array.prototype.forEach.call(containers, function (p) {
      watch.observe(p, { childList: true });
      wireDiagram(p);
    });
  }

  // Re-render the diagrams in the new palette. Restoring the source text and
  // clearing data-processed before mermaid.run() makes a light→dark→light
  // round trip replace the SVG instead of nesting a second one.
  function renderDiagrams(dark) {
    if (!window.mermaid) return;
    var nodes = Array.prototype.slice.call(document.querySelectorAll('pre.mermaid[data-src]'));
    if (!nodes.length) return;
    mermaid.initialize({ startOnLoad: false, theme: dark ? 'dark' : 'default' });
    nodes.forEach(function (p) {
      p.removeAttribute('data-processed');
      p.textContent = p.getAttribute('data-src');
    });
    mermaid.run({ nodes: nodes });
  }

  function setupTheme() {
    var buttons = document.querySelectorAll('[data-action="theme"]');
    function apply() {
      var dark = document.documentElement.classList.contains('dark');
      Array.prototype.forEach.call(buttons, function (b) {
        b.setAttribute('aria-pressed', dark ? 'true' : 'false');
        b.textContent = dark ? '☀' : '☾';
      });
    }
    Array.prototype.forEach.call(buttons, function (b) {
      b.addEventListener('click', function () {
        var dark = !document.documentElement.classList.contains('dark');
        document.documentElement.classList.toggle('dark', dark);
        try { localStorage.setItem('reqmd-theme', dark ? 'dark' : 'light'); } catch { /* private mode */ }
        apply();
        renderDiagrams(dark);
      });
    });
    apply();
  }

  // ── focus trap ──
  var FOCUSABLE = 'a[href],button:not([disabled]),input,select,textarea,[tabindex]:not([tabindex="-1"])';

  function trapFocus(panel, e) {
    if (e.key !== 'Tab') return;
    var items = panel.querySelectorAll(FOCUSABLE);
    if (!items.length) return;
    var first = items[0], last = items[items.length - 1];
    if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus(); }
    else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); }
  }

  // ── document page ──
  function initDocumentPage() {
    var model = readJSON('req-model');
    if (!model) return;
    COVERAGE_LABELS = model.coverageLabels || {};

    var nodes = model.nodes || [];
    var byId = {};
    var reqNodes = [];
    var sectionNodes = [];
    nodes.forEach(function (n) {
      byId[n.id] = n;
      if (!n.type) reqNodes.push(n);
      else if (n.type === 'section' && n.title) sectionNodes.push(n);
    });

    var state = {
      view: 'document',
      query: '',
      filters: {},
      explicitFilters: false,
      selected: null,
      trail: [],
      matrix: false,
      tableSort: { key: 'id', dir: 'asc' },
      tableCols: null,
      openRows: {}
    };
    var visibleSet = new Set();
    var bodyTextCache = {};
    var searchHayCache = {};

    var views = document.querySelectorAll('[data-view-panel]');
    function panel(name) {
      for (var i = 0; i < views.length; i++) {
        if (views[i].getAttribute('data-view-panel') === name) return views[i];
      }
      return null;
    }
    var documentPanel = panel('document');
    var tablePanel = panel('table');
    var tracePanel = panel('trace');
    var coveragePanel = panel('coverage');
    var countEl = document.querySelector('[data-count]');
    var tocCountEl = document.querySelector('[data-toc-count]');
    var searchEl = document.querySelector('[data-search]');
    var chipsEl = document.querySelector('[data-active-filters]');
    var filtersEl = document.querySelector('[data-filters]');
    // The lightbox only ever hosts a clone of a rendered Mermaid <svg>, so it is
    // built here instead of being server-rendered like the other overlays.
    var lightboxWell = el('div', { className: 'lightbox__well' });
    function buildLightbox() {
      var overlay = el('div', {
        className: 'overlay', id: 'lightbox', role: 'dialog',
        'aria-modal': 'true', 'aria-label': 'Diagram', hidden: true
      }, [
        el('div', { className: 'overlay__backdrop', 'data-action': 'close-overlays' }),
        el('div', { className: 'overlay__panel overlay__panel--lightbox' }, [
          el('button', {
            type: 'button', className: 'icon-btn', 'data-action': 'close-overlays',
            'aria-label': 'Close diagram', text: '\u00d7'
          }),
          lightboxWell
        ])
      ]);
      document.body.appendChild(overlay);
      return overlay;
    }

    // The shared page chrome (palette, overlay stack, keyboard model, live
    // reload) is set up below, once state and the command list exist.
    var chrome = null;

    // Diagrams are wired in setupDiagrams; the original stays in the page.
    openDiagramLightbox = function (svg) {
      clear(lightboxWell);
      lightboxWell.appendChild(cloneDiagram(svg));
      chrome.open('lightbox');
    };

    if (filtersEl && filtersEl.getAttribute('data-default-status')) {
      state.defaultStatus = filtersEl.getAttribute('data-default-status');
    } else {
      state.defaultStatus = '';
    }

    // ── filtering ──
    function bodyText(id) {
      if (bodyTextCache[id] !== undefined) return bodyTextCache[id];
      var card = document.getElementById(id);
      var text = card ? (card.textContent || '').toLowerCase() : '';
      bodyTextCache[id] = text;
      return text;
    }

    // searchHay is the cheap half of matches(): id, title, and every attribute
    // key and leaf. Cached because search re-runs on every keystroke.
    function searchHay(node) {
      if (searchHayCache[node.id] !== undefined) return searchHayCache[node.id];
      var text = (node.id + ' ' + (node.title || '') + ' ' + attrValues(node).join(' ')).toLowerCase();
      searchHayCache[node.id] = text;
      return text;
    }

    function matches(node) {
      var q = state.query.trim().toLowerCase();
      if (q) {
        if (searchHay(node).indexOf(q) === -1 && bodyText(node.id).indexOf(q) === -1) return false;
      }
      var names = Object.keys(state.filters);
      for (var i = 0; i < names.length; i++) {
        var attr = names[i];
        var selected = state.filters[attr];
        if (!selected || !selected.length) continue;
        if (attr === 'state.coverage') {
          if (selected.indexOf(node.coverage || '') === -1) return false;
          continue;
        }
        if (attr === 'state.verdict') {
          if (selected.indexOf(node.verdict || 'none') === -1) return false;
          continue;
        }
        var value = node.attrs ? node.attrs[attr] : undefined;
        var hit = false;
        // A compound can never equal a chip or a hand-edited URL filter, so it
        // must not match through String()'s useless default either.
        if (Array.isArray(value)) {
          hit = value.some(function (v) {
            return v !== null && typeof v !== 'object' && selected.indexOf(String(v)) !== -1;
          });
        } else if (value !== null && typeof value !== 'object') {
          hit = selected.indexOf(String(value)) !== -1;
        }
        if (!hit) return false;
      }
      return true;
    }

    function computeVisible() {
      visibleSet = new Set();
      reqNodes.forEach(function (n) { if (matches(n)) visibleSet.add(n.id); });
    }

    function visibleRequirements() {
      return reqNodes.filter(function (n) { return visibleSet.has(n.id); });
    }

    // ── filter controls ──
    function syncFilterInputs() {
      var inputs = document.querySelectorAll('[data-filter-attr]');
      Array.prototype.forEach.call(inputs, function (input) {
        var attr = input.getAttribute('data-filter-attr');
        var values = state.filters[attr] || [];
        input.checked = values.indexOf(input.value) !== -1;
      });
      var counts = document.querySelectorAll('[data-filter-count]');
      Array.prototype.forEach.call(counts, function (span) {
        var attr = span.getAttribute('data-filter-count');
        var n = (state.filters[attr] || []).length;
        span.textContent = n ? '(' + n + ')' : '';
      });
    }

    function toggleFilter(attr, value, on) {
      var values = state.filters[attr] || [];
      var i = values.indexOf(value);
      if (on && i === -1) values.push(value);
      if (!on && i !== -1) values.splice(i, 1);
      if (values.length) state.filters[attr] = values;
      else delete state.filters[attr];
      state.explicitFilters = true;
      apply();
    }

    function filterPairs() {
      return encodeFilters(state.filters);
    }

    function setState(attr, value) {
      // Keep the existing filters: the exception lists are computed over the
      // visible set, so applying a state filter must not widen it.
      state.filters[attr] = [value];
      state.explicitFilters = true;
      state.query = '';
      if (searchEl) searchEl.value = '';
      setView('document');
      apply();
    }

    // ── URL state ──
    function writeState() {
      var qs = encodeUrlState(state);
      try {
        history.replaceState(null, '', location.pathname + (qs ? '?' + qs : '') + location.hash);
      } catch { /* file:// or sandboxed */ }
    }

    function restoreState() {
      var decoded;
      try {
        decoded = decodeUrlState(location.search);
      } catch {
        return;
      }
      state.query = decoded.query;
      state.filters = decoded.filters;
      state.explicitFilters = decoded.explicitFilters;
      state.view = decoded.view;
      if (decoded.selected) state.selected = decoded.selected;
      if (searchEl) searchEl.value = state.query;
      if (!state.explicitFilters && state.defaultStatus && model.filters &&
          model.filters.status && model.filters.status.indexOf(state.defaultStatus) !== -1) {
        state.filters.status = [state.defaultStatus];
      }
    }

    // ── view switching ──
    function setView(name) {
      state.view = name;
      var buttons = document.querySelectorAll('.viewswitch [data-view]');
      Array.prototype.forEach.call(buttons, function (b) {
        var on = b.getAttribute('data-view') === name;
        b.classList.toggle('is-active', on);
        b.setAttribute('aria-pressed', on ? 'true' : 'false');
      });
      Array.prototype.forEach.call(views, function (v) {
        v.hidden = v.getAttribute('data-view-panel') !== name;
      });
      document.body.setAttribute('data-view', name);
      if (name === 'table') renderTable();
      if (name === 'trace') renderTrace();
      if (name === 'coverage') renderCoverage();
      if (name !== 'document') clearScrollSpy();
      syncOutlineSelection();
      if (name === 'document') revealSelectedInDocument();
      writeState();
    }

    function apply() {
      computeVisible();
      syncFilterInputs();
      var cardEls = documentPanel.querySelectorAll('.req');
      Array.prototype.forEach.call(cardEls, function (card) {
        var id = card.getAttribute('data-id');
        card.classList.toggle('is-filtered-out', !visibleSet.has(id));
      });
      syncTOC();
      var visible = visibleSet.size;
      var total = reqNodes.length;
      if (countEl) countEl.textContent = countLabel(visible, total);
      if (tocCountEl) tocCountEl.textContent = visible === total ? String(total) : visible + '/' + total;
      renderChips();
      if (state.view === 'table') renderTable();
      if (state.view === 'trace') renderTrace();
      if (state.view === 'coverage') renderCoverage();
      writeState();
    }

    // countLabel states both the visible and total requirements, and names the
    // default filter when it is the reason some are hidden.
    function countLabel(visible, total) {
      var hidden = total - visible;
      if (!hidden) return visible + ' shown · ' + total + ' total';
      var reason = '';
      if (state.filters.status && state.filters.status.length) {
        reason = 'status: ' + state.filters.status.join(', ');
      }
      return visible + ' shown · ' + total + ' total (' + hidden + ' hidden' +
        (reason ? ' by ' + reason : '') + ')';
    }

    function renderChips() {
      if (!chipsEl) return;
      clear(chipsEl);
      var pairs = filterPairs();
      if (!pairs.length) { chipsEl.hidden = true; return; }
      chipsEl.hidden = false;
      pairs.forEach(function (pair) {
        var i = pair.indexOf(':');
        var attr = pair.slice(0, i), value = pair.slice(i + 1);
        var chip = el('span', { className: 'chip chip--filter' }, [
          el('span', { text: labelFor(attr) + ': ' + value }),
          el('button', { type: 'button', className: 'chip__remove', 'aria-label': 'Remove filter ' + labelFor(attr) + ' ' + value, text: '×' })
        ]);
        chip.querySelector('button').addEventListener('click', function () {
          toggleFilter(attr, value, false);
        });
        chipsEl.appendChild(chip);
      });
      var clearBtn = el('button', { type: 'button', className: 'linkbtn', text: 'Clear all' });
      clearBtn.addEventListener('click', function () {
        state.filters = {};
        state.query = '';
        if (searchEl) searchEl.value = '';
        state.explicitFilters = true;
        apply();
      });
      chipsEl.appendChild(clearBtn);
    }

    function labelFor(attr) {
      if (attr === 'state.coverage') return 'Coverage';
      if (attr === 'state.verdict') return 'Verdict';
      // Same rule as the server-side formatAttrLabel: split on - and _, title-case
      // each part, join with a space (test-cases -> "Test Cases").
      return attr.split(/[-_]+/).filter(function (p) { return p !== ''; }).map(function (p) {
        return p.charAt(0).toUpperCase() + p.slice(1);
      }).join(' ');
    }

    // ── TOC filtering + scroll spy ──
    function syncTOC() {
      var items = document.querySelectorAll('[data-toc-for]');
      function visibleFor(item) {
        var id = item.getAttribute('data-toc-for');
        var nested = item.querySelectorAll('[data-toc-for]');
        var hasRequirements = false;
        var descendantVisible = false;
        for (var i = 0; i < nested.length; i++) {
          var nid = nested[i].getAttribute('data-toc-for');
          if (byId[nid] && !byId[nid].type) {
            hasRequirements = true;
            if (visibleSet.has(nid)) { descendantVisible = true; break; }
          }
        }
        if (byId[id] && !byId[id].type) return visibleSet.has(id) || descendantVisible;
        // Section/prose items follow their requirements; leaf prose blocks are
        // structural and always visible.
        return descendantVisible || !hasRequirements;
      }
      Array.prototype.forEach.call(items, function (item) {
        item.classList.toggle('is-filtered-out', !visibleFor(item));
      });
    }

    // The outline is the requirement list for every view: in the Trace and
    // Coverage views a click selects that requirement, in the reading views it
    // scrolls to it.
    function setupOutlineClicks() {
      document.querySelectorAll('.toc__link').forEach(function (a) {
        a.addEventListener('click', function (e) {
          var id = a.getAttribute('href').slice(1);
          if (!byId[id] || byId[id].type) return; // items keep plain anchors
          if (state.view === 'document') {
            // Plain anchor navigation, but record the selection so it carries
            // over when the reader switches to the analytical views.
            selectQuietly(id);
            return;
          }
          if (state.view === 'trace') {
            e.preventDefault();
            selectNode(id);
            return;
          }
          if (state.view === 'table') {
            // The table already contains the requirement: select it and bring
            // the row into view instead of switching to the reading view.
            e.preventDefault();
            revealInTable(id);
            return;
          }
          if (state.view === 'coverage') {
            e.preventDefault();
            jumpTo(id, true);
          }
        });
      });
    }

    // Mark the outline entry that the active view is centred on.
    // syncOutlineSelection marks the requirement the user selected. It is the
    // same requirement in every view, so switching views keeps the highlight.
    function syncOutlineSelection() {
      var selected = state.selected;
      document.querySelectorAll('.toc__item').forEach(function (item) {
        var id = item.getAttribute('data-toc-for');
        item.classList.toggle('is-selected', !!selected && id === selected && !!(byId[id] && !byId[id].type));
      });
    }

    // The reading views follow the scroll position; the Trace view is driven
    // by the selected requirement instead, so scrolling must not steal the
    // highlight there.
    function scrollSpyActive() {
      return state.view === 'document';
    }

    function setupScrollSpy() {
      if (!window.IntersectionObserver) return;
      var links = {};
      document.querySelectorAll('.toc__link').forEach(function (a) {
        var id = a.getAttribute('href').slice(1);
        links[id] = a;
      });
      var observer = new IntersectionObserver(function (entries) {
        if (!scrollSpyActive() || scrollSpySuspended) return;
        entries.forEach(function (entry) {
          if (!entry.isIntersecting) return;
          Object.keys(links).forEach(function (id) { links[id].classList.remove('is-active'); });
          var link = links[entry.target.id];
          if (!link) return;
          link.classList.add('is-active');
          var item = link.closest('[data-toc-for]');
          while (item) {
            var parent = item.parentElement ? item.parentElement.closest('[data-toc-for]') : null;
            if (parent && parent !== item) parent.querySelector('.toc__link').classList.add('is-active');
            item = parent;
          }
        });
      }, { rootMargin: '-72px 0px -70% 0px' });
      // Only observed elements with a link: an untitled preamble has no outline
      // entry, and observing it would clear the active marker of a real one.
      document.querySelectorAll('.req, .item').forEach(function (n) {
        if (links[n.id]) observer.observe(n);
      });
    }

    // scrollSpySuspended is set while a programmatic reveal is running, so the
    // observer cannot overwrite the highlight of the requirement the reader
    // just selected.
    var scrollSpySuspended = false;

    // clearScrollSpy removes the position highlight when a view stops
    // following the scroll position.
    function clearScrollSpy() {
      document.querySelectorAll('.toc__link.is-active').forEach(function (a) {
        a.classList.remove('is-active');
      });
    }

    // ── table view ──
    function attributeColumns() {
      return model.attributeColumns || [];
    }

    function defaultColumns() {
      var cols = { status: true, coverage: true, verdict: true, up: true, down: true };
      attributeColumns().slice(0, 3).forEach(function (a) { cols['attr:' + a] = true; });
      return cols;
    }

    if (!state.tableCols) state.tableCols = defaultColumns();

    function columnDefs() {
      var defs = [
        { key: 'id', label: 'ID', locked: true },
        { key: 'title', label: 'Title', locked: true, wide: true }
      ];
      if (model.statusEnabled) defs.push({ key: 'status', label: 'Status' });
      defs = defs.concat([
        { key: 'coverage', label: 'Coverage' },
        { key: 'verdict', label: 'Verdict' },
        { key: 'up', label: 'Up', title: 'Upstream trace links', numeric: true },
        { key: 'down', label: 'Down', title: 'Downstream trace links', numeric: true }
      ]);
      attributeColumns().forEach(function (a) {
        defs.push({ key: 'attr:' + a, label: labelFor(a), attr: a });
      });
      return defs;
    }

    // summarizeAttrValue turns any attribute shape into one compact cell: a
    // readable identity for objects, a count for compounds it cannot inline.
    function summarizeAttrValue(v) {
      if (v === null || v === undefined) return '';
      if (typeof v !== 'object') return String(v);
      if (Array.isArray(v)) {
        var items = [], compound = false;
        v.forEach(function (item) {
          if (item === null || item === undefined) return;
          if (typeof item === 'object') { compound = true; return; }
          items.push(String(item));
        });
        if (!compound) return items.join(', ');
        return v.length === 1 ? '1 item' : v.length + ' items';
      }
      var keys = Object.keys(v);
      if (!keys.length) return '{}';
      // Scalar keys read as an identity; compound keys are detail.
      function rank(k) { return v[k] !== null && typeof v[k] === 'object' ? 1 : 0; }
      keys.sort(function (a, b) { return rank(a) - rank(b) || a.localeCompare(b); });
      var parts = keys.slice(0, MAX_CELL_KEYS).map(function (k) {
        var val = v[k];
        if (Array.isArray(val)) return k + ': [' + val.length + ']';
        if (val !== null && typeof val === 'object') return k + ': {' + Object.keys(val).length + '}';
        var text = String(val);
        if (text.length > MAX_CELL_VAL_LEN) text = text.slice(0, MAX_CELL_VAL_LEN - 1) + '\u2026';
        return k + ': ' + text;
      });
      var summary = parts.join(', ');
      if (keys.length > MAX_CELL_KEYS) summary += ' +' + (keys.length - MAX_CELL_KEYS);
      if (summary.length > MAX_CELL_LEN) summary = summary.slice(0, MAX_CELL_LEN - 1) + '\u2026';
      return summary;
    }

    function cellValue(node, key) {
      switch (key) {
        case 'id': return node.id;
        case 'title': return node.title || '';
        case 'status': return node.attrs && node.attrs.status ? String(node.attrs.status) : 'approved';
        case 'coverage': return node.coverage || '';
        case 'verdict': return node.verdict || '';
        case 'up': return (node.up || []).length;
        case 'down': return (node.down || []).length;
        default: {
          var name = key.slice(5);
          return summarizeAttrValue(node.attrs ? node.attrs[name] : undefined);
        }
      }
    }

    // withEmptyColumnsHidden drops optional columns that carry a value in
    // fewer than half the visible rows (for example Verdict when no results
    // were exported, or an attribute set on one requirement out of twenty).
    // A mostly-blank column looks like a bug and costs width; the column
    // chooser still lists such columns, so selecting one brings it back.
    function withEmptyColumnsHidden(defs, nodes) {
      if (!nodes.length) return defs;
      return defs.filter(function (d) {
        if (d.locked) return true;
        var filled = 0;
        nodes.forEach(function (n) {
          var v = cellValue(n, d.key);
          if (v !== '' && v !== null && v !== undefined) filled++;
        });
        return filled * 2 >= nodes.length;
      });
    }

    function renderTable() {
      if (!tablePanel) return;
      clear(tablePanel);
      var visible = visibleRequirements();
      var defs = withEmptyColumnsHidden(columnDefs().filter(function (d) {
        return d.locked || state.tableCols[d.key];
      }), visible);
      var sort = state.tableSort;

      var head = el('div', { className: 'view-head' }, [
        el('h2', { text: 'Table' }),
        el('p', { className: 'view-sub', text: 'Sort by any column, choose columns, expand a row for body and evidence.' + (model.hasResults ? '' : ' No verification results are loaded, so every verdict shows as a dash.') })
      ]);
      var chooser = buildColumnChooser();
      var toolbar = el('div', { className: 'view-tools' }, [chooser]);
      tablePanel.appendChild(head);
      tablePanel.appendChild(toolbar);

      if (!visible.length) {
        tablePanel.appendChild(el('div', { className: 'empty' }, [
          el('p', { className: 'empty__title', text: 'No requirements match the current filters' }),
          el('p', { text: 'Clear the search or filters to see rows.' })
        ]));
        return;
      }

      var table = el('table', { className: 'grid', id: 'req-table' });
      var thead = el('thead', {}, [el('tr', {})]);
      var headRow = thead.firstChild;
      headRow.appendChild(el('th', { scope: 'col', className: 'cell-detail' }, [
        el('span', { className: 'visually-hidden', text: 'Details' })
      ]));
      defs.forEach(function (d) {
        var active = sort.key === d.key;
        var th = el('th', {
          scope: 'col',
          className: 'sortable' + (d.numeric ? ' num' : '') + (active ? ' is-sorted' : ''),
          title: d.title || '',
          'aria-sort': active ? (sort.dir === 'asc' ? 'ascending' : 'descending') : 'none'
        }, [el('span', { text: d.label }), el('span', { className: 'sort-ind', text: active ? (sort.dir === 'asc' ? ' ↑' : ' ↓') : '' })]);
        th.addEventListener('click', function () {
          if (sort.key === d.key) sort.dir = sort.dir === 'asc' ? 'desc' : 'asc';
          else { sort.key = d.key; sort.dir = 'asc'; }
          renderTable();
        });
        headRow.appendChild(th);
      });
      table.appendChild(thead);

      var rows = visible.slice().sort(function (a, b) { return compareRows(a, b, sort); });
      var tbody = el('tbody', {});
      rows.forEach(function (node) {
        var tr = el('tr', { className: 'grid__row', 'data-id': node.id }, [
          el('td', { className: 'cell-detail' }, [el('button', {
            type: 'button', className: 'row-toggle', 'aria-expanded': state.openRows[node.id] ? 'true' : 'false',
            'aria-label': 'Toggle details for ' + node.id, text: state.openRows[node.id] ? '▾ Details' : '▸ Details'
          })])
        ]);
        tr.addEventListener('click', function (e) {
          if (e.target.closest('a')) return;
          revealInTable(node.id);
        });
        tr.firstChild.firstChild.addEventListener('click', function () {
          state.openRows[node.id] = !state.openRows[node.id];
          renderTable();
        });
        defs.forEach(function (d) {
          var value = cellValue(node, d.key);
          var td;
          if (d.key === 'id') {
            td = el('td', { className: 'cell-id' }, [el('a', { href: '#' + node.id, 'data-open-req': node.id }, [el('code', { text: node.id })])]);
          } else if (d.key === 'status' || d.key === 'coverage' || d.key === 'verdict') {
            td = el('td', {}, [stateBadge(d.key, value)]);
          } else {
            td = el('td', { className: d.numeric ? 'num' : '', text: value });
          }
          tr.appendChild(td);
        });
        tbody.appendChild(tr);

        if (state.openRows[node.id]) {
          var detail = detailRow(node, defs.length + 1);
          tbody.appendChild(detail);
        }
      });
      table.appendChild(tbody);
      tablePanel.appendChild(el('div', { className: 'table-scroll' }, [table]));
    }

    function stateBadge(kind, value) {
      if (!value) return el('span', { className: 'muted', text: '—' });
      var label = kind === 'coverage' ? (COVERAGE_LABELS[value] || value) : value;
      // Keep the server-rendered chip vocabulary: coverage problems use the
      // chip--coverage-missing spelling so one CSS rule styles both views.
      var cls = 'chip chip--' + value;
      if (kind === 'status') cls = 'chip chip--status';
      if (kind === 'coverage' && value === 'missing-coverage') cls += ' chip--coverage-missing';
      return el('span', { className: cls, text: label });
    }

    function compareRows(a, b, sort) {
      var va = cellValue(a, sort.key), vb = cellValue(b, sort.key);
      var emptyA = va === '' || va === null, emptyB = vb === '' || vb === null;
      if (emptyA && emptyB) return 0;
      if (emptyA) return 1;
      if (emptyB) return -1;
      var numA = Number(va), numB = Number(vb);
      var cmp;
      if (va !== '' && vb !== '' && !isNaN(numA) && !isNaN(numB)) {
        cmp = numA - numB;
      } else {
        cmp = String(va).localeCompare(String(vb), undefined, { numeric: true, sensitivity: 'base' });
      }
      return sort.dir === 'asc' ? cmp : -cmp;
    }

    function buildColumnChooser() {
      var wrap = el('details', { className: 'columns' }, [el('summary', { className: 'columns__toggle', text: 'Columns' })]);
      var menu = el('div', { className: 'columns__menu' });
      columnDefs().forEach(function (d) {
        if (d.locked) return;
        var on = !!state.tableCols[d.key];
        var box = el('input', { type: 'checkbox' });
        box.checked = on;
        box.addEventListener('change', function () {
          state.tableCols[d.key] = box.checked;
          renderTable();
        });
        menu.appendChild(el('label', { className: 'columns__option' }, [box, el('span', { text: d.label })]));
      });
      wrap.appendChild(menu);
      return wrap;
    }

    function detailRow(node, colspan) {
      var tr = el('tr', { className: 'grid__detail' });
      var td = el('td', { colspan: String(colspan) });
      var card = document.getElementById(node.id);
      if (card) {
        var body = card.querySelector('.req__body');
        if (body) td.appendChild(body.cloneNode(true));
        var detail = card.querySelector('.req__detail');
        if (detail) {
          var clone = detail.cloneNode(true);
          // The row is already expanded: a nested collapsed disclosure would
          // force a second click to see the attributes the reader asked for.
          clone.open = true;
          td.appendChild(clone);
        }
        var flags = card.querySelector('.req__flags');
        if (flags) td.appendChild(flags.cloneNode(true));
      } else {
        td.appendChild(el('p', { className: 'muted', text: 'No server-rendered content for this requirement.' }));
      }
      tr.appendChild(td);
      return tr;
    }

    // revealInTable selects a requirement and scrolls its row into view
    // without leaving the Table view.
    function revealInTable(id) {
      if (!byId[id]) return;
      state.selected = id;
      syncOutlineSelection();
      writeState();
      var row = findByAttr(document, '#req-table tr.grid__row', 'data-id', id);
      if (row) {
        row.scrollIntoView({ block: 'nearest' });
        row.classList.add('is-flash');
        setTimeout(function () { row.classList.remove('is-flash'); }, 1400);
      }
    }

    // ── trace view ──
    // ensureSelection returns the requirement the Trace view is centred on.
    // The selection is kept across view switches; it is only replaced when the
    // selected requirement disappears from the filtered set entirely.
    function ensureSelection() {
      var visible = visibleRequirements();
      var selected = state.selected && byId[state.selected];
      if (selected && visibleSet.has(state.selected)) return selected;
      if (!visible.length) {
        state.selected = null;
        return null;
      }
      if (!selected) state.selected = visible[0].id;
      return byId[state.selected];
    }

    function renderTrace() {
      if (!tracePanel) return;
      clear(tracePanel);
      var node = ensureSelection();
      tracePanel.appendChild(el('div', { className: 'view-head' }, [
        el('h2', { text: 'Trace explorer' }),
        el('p', { className: 'view-sub', text: 'Choose a requirement in the outline (or search), then click any neighbour to recenter. Requirements in other documents open there.' })
      ]));

      if (!node) {
        tracePanel.appendChild(el('div', { className: 'empty' }, [
          el('p', { className: 'empty__title', text: 'No requirements match the current filters' }),
          el('p', { text: 'Clear the search or filters to explore traces.' })
        ]));
        return;
      }
      if (!visibleSet.has(node.id)) {
        tracePanel.appendChild(el('p', { className: 'filter-note' }, [
          'This requirement is hidden by the current filters: ',
          el('button', { type: 'button', className: 'linkbtn', text: 'Clear filters' })
        ]));
        tracePanel.lastChild.lastChild.addEventListener('click', function () {
          state.query = '';
          state.filters = {};
          state.explicitFilters = true;
          if (searchEl) searchEl.value = '';
          apply();
        });
      }

      var nav = el('div', { className: 'view-tools' });
      if (state.trail.length) {
        var back = el('button', { type: 'button', className: 'btn', text: '← Back' });
        back.addEventListener('click', function () {
          state.selected = state.trail.pop();
          renderTrace();
          writeState();
        });
        nav.appendChild(back);
      }
      var openDoc = el('a', { className: 'btn', href: '#' + node.id, text: 'Open in document' });
      openDoc.addEventListener('click', function (e) {
        e.preventDefault();
        jumpTo(node.id);
      });
      var showTable = el('button', { type: 'button', className: 'btn', text: 'Show in table' });
      showTable.addEventListener('click', function () { setView('table'); });
      var matrixBtn = el('button', { type: 'button', className: 'btn' + (state.matrix ? ' is-active' : ''), text: state.matrix ? 'Hide matrix' : 'Full matrix' });
      matrixBtn.addEventListener('click', function () { state.matrix = !state.matrix; renderTrace(); });
      nav.appendChild(openDoc);
      nav.appendChild(showTable);
      nav.appendChild(matrixBtn);
      tracePanel.appendChild(nav);

      var grid = el('div', { className: 'trace' }, [
        traceColumn('Upstream', node.up || [], node, 'up'),
        traceCenter(node),
        traceColumn('Downstream', node.down || [], node, 'down')
      ]);
      tracePanel.appendChild(grid);

      if (state.matrix) tracePanel.appendChild(buildMatrix());
    }

    // selectQuietly records the selection without re-rendering a view; used by
    // the reading view, where the outline follows the scroll position.
    function selectQuietly(id) {
      if (!byId[id]) return;
      state.selected = id;
      state.trail = [];
      syncOutlineSelection();
      writeState();
    }

    function selectNode(id, href) {
      if (!byId[id]) {
        navigate(href);
        return;
      }
      if (state.selected && state.selected !== id) state.trail.push(state.selected);
      state.selected = id;
      state.matrix = false;
      renderTrace();
      syncOutlineSelection();
      writeState();
    }

    function traceColumn(title, links, node, dir) {
      var col = el('div', { className: 'trace__col' }, [
        el('div', { className: 'trace__head' }, [
          el('span', { text: title }),
          el('span', { className: 'trace__count', text: String(links.length) })
        ])
      ]);
      if (!links.length) {
        col.appendChild(el('p', { className: 'muted', text: 'None declared.' }));
        return col;
      }
      links.forEach(function (link) {
        if (!link.resolved) {
          col.appendChild(el('div', { className: 'trace__node trace__node--broken' }, [
            el('code', { text: link.ref }),
            el('span', { className: 'trace__meta', text: 'unresolved reference' })
          ]));
          return;
        }
        if (link.filteredOut) {
          // The target is real but outside the export, so it has no anchor to
          // open: show it as excluded rather than as a dead link.
          col.appendChild(el('div', { className: 'trace__node is-muted', title: link.id + ' is excluded by the export filter' }, [
            el('code', { text: link.id }),
            el('span', { className: 'trace__meta', text: 'excluded by filter' })
          ]));
          return;
        }
        var inDocument = !!byId[link.id];
        var filteredOut = inDocument && !visibleSet.has(link.id);
        var tag = inDocument ? 'button' : 'a';
        // A cross-document target's href is untrusted: vet it for the rendered
        // link as well as for the click.
        var target = inDocument ? '' : safeHref(link.href);
        var attrs = {
          className: 'trace__node' + (inDocument ? '' : ' trace__node--external') + (filteredOut ? ' is-muted' : ''),
          'data-link-id': link.id,
          title: (dir === 'up' ? node.id + ' → ' + link.id : link.id + ' → ' + node.id)
        };
        if (inDocument) attrs.type = 'button';
        else if (target) attrs.href = target;
        var button = el(tag, attrs, [
          el('code', { text: link.id }),
          el('span', { className: 'trace__title', text: link.title || '' }),
          traceMeta(link, dir, inDocument, filteredOut)
        ]);
        button.addEventListener('click', function (e) {
          // The handler navigates the vetted href; only a plain primary click is
          // the view's own, so a modified or non-primary click reaches the
          // browser and still opens a new tab.
          if (!inDocument && plainClick(e)) e.preventDefault();
          selectNode(link.id, target);
        });
        col.appendChild(button);
      });
      return col;
    }

    function traceMeta(link, dir, inDocument, filteredOut) {
      var parts = [];
      parts.push(dir === 'up' ? 'this → ' + link.id : link.id + ' → this');
      if (link.pinned) {
        parts.push('pin ~' + link.pin + (link.version ? ' (v' + link.version + ')' : ''));
      }
      if (link.direction === 'outdated') parts.push('outdated pin');
      if (link.direction === 'predated') parts.push('predated pin');
      if (!inDocument) parts.push('other document');
      else if (filteredOut) parts.push('filtered out');
      return el('span', { className: 'trace__meta', text: parts.join(' · ') });
    }

    function traceCenter(node) {
      var center = el('div', { className: 'trace__center' }, [
        el('div', { className: 'trace__head', text: 'Selected requirement' }),
        el('div', { className: 'trace__card' }, [
          el('code', { className: 'trace__id', text: node.id }),
          el('div', { className: 'trace__title', text: node.title || '' }),
          el('div', { className: 'trace__badges' }, traceBadges(node))
        ])
      ]);
      return center;
    }

    function traceBadges(node) {
      var cov = node.coverage || '';
      var covClass = 'chip chip--' + (cov || 'none');
      if (cov === 'missing-coverage') covClass += ' chip--coverage-missing';
      var badges = [
        el('span', { className: covClass, text: COVERAGE_LABELS[cov] || 'no coverage data' })
      ];
      if (node.verdict) {
        badges.push(el('span', { className: 'chip chip--' + node.verdict, text: node.verdict }));
      } else if (node.eligible && model.hasResults) {
        badges.push(el('span', { className: 'chip chip--no-verdict', text: 'no verdict' }));
      }
      return badges;
    }

    function buildMatrix() {
      var visible = visibleRequirements();
      var wrap = el('section', { className: 'matrix' });
      var blocks = 0;
      wrap.appendChild(el('h3', { className: 'matrix__title', text: 'Full matrix' }));
      wrap.appendChild(el('p', { className: 'view-sub', text: 'Rows are requirements in this document; columns are the requirements they link to. Cell tooltips name the link direction.' }));
      [['up', 'Traces to'], ['down', 'Traced from']].forEach(function (pair) {
        var dir = pair[0];
        var cols = [];
        var seen = {};
        visible.forEach(function (n) {
          (n[dir] || []).forEach(function (l) {
            var key = l.resolved ? l.id : 'ref:' + l.ref;
            if (!seen[key]) { seen[key] = true; cols.push(l); }
          });
        });
        cols.sort(function (a, b) { return (a.id || a.ref).localeCompare(b.id || b.ref); });
        if (!cols.length) return;

        blocks++;
        var block = el('div', { className: 'matrix__block' }, [
          el('h4', { text: pair[1] + ' ' + cols.length })
        ]);
        var cells = cols.length * visible.length;
        if (cells > 20000) {
          block.appendChild(el('div', { className: 'empty' }, [
            el('p', { className: 'empty__title', text: 'Matrix too large to draw' }),
            el('p', { text: cells + ' cells would exceed the ' + '20000-cell limit. Narrow the filters, or use the trace neighbourhood above.' })
          ]));
          wrap.appendChild(block);
          return;
        }

        var table = el('table', { className: 'matrix__table' }, [
          el('thead', {}, [el('tr', {}, [el('th', { scope: 'col', className: 'matrix__corner' })].concat(cols.map(function (col) {
            var head = el('code', { text: col.id || col.ref });
          if (col.resolved && safeHref(col.href)) return el('th', { scope: 'col', className: 'matrix__col', title: col.title || col.ref }, [el('a', { href: safeHref(col.href) }, [head])]);
          if (col.resolved && byId[col.id]) return el('th', { scope: 'col', className: 'matrix__col', title: col.title || col.ref }, [el('a', { href: '#' + col.id, 'data-open-req': col.id }, [head])]);
          return el('th', { scope: 'col', className: 'matrix__col', title: col.title || col.ref }, [head]);
          })))])
        ]);
        var tbody = el('tbody');
        visible.forEach(function (n) {
          var row = el('tr', {}, [el('th', { scope: 'row', className: 'matrix__row' }, [el('a', { href: '#' + n.id, 'data-open-req': n.id }, [el('code', { text: n.id })])])]);
          cols.forEach(function (col) {
            var on = (n[dir] || []).some(function (l) {
              return l.resolved && col.resolved ? l.id === col.id : l.ref === col.ref;
            });
            if (!on) { row.appendChild(el('td', { className: 'matrix__cell' })); return; }
            // Direction-specific tooltip: in the downstream matrix the link
            // runs column → row.
            var label = dir === 'up' ? n.id + ' → ' + (col.id || col.ref) : (col.id || col.ref) + ' → ' + n.id;
            row.appendChild(el('td', { className: 'matrix__cell matrix__cell--on', title: label, 'data-open-req': dir === 'up' ? (col.id || '') : n.id, tabindex: '0' }, [
              el('span', { className: 'matrix__dot', 'aria-hidden': 'true', text: '●' }),
              el('span', { className: 'visually-hidden', text: label })
            ]));
          });
          tbody.appendChild(row);
        });
        table.appendChild(tbody);
        block.appendChild(el('div', { className: 'table-scroll' }, [table]));
        wrap.appendChild(block);
      });
      if (blocks === 0) {
        wrap.appendChild(el('p', { className: 'muted', text: 'No trace links among the filtered requirements.' }));
      }
      return wrap;
    }

    // ── coverage view ──
    function summarizeCoverage(list) {
      var s = { expected: 0, covered: 0, missing: 0, unresolved: 0, notRequired: 0, drafts: 0 };
      list.forEach(function (n) {
        s.drafts += n.drafts || 0;
        switch (n.coverage) {
          case 'covered': s.covered++; s.expected++; break;
          case 'missing-coverage': s.missing++; s.expected++; break;
          case 'unresolved': s.unresolved++; s.expected++; break;
          default: s.notRequired++;
        }
      });
      return s;
    }

    function summarizeVerdicts(list) {
      var s = { eligible: 0, pass: 0, fail: 0, skipped: 0, inconclusive: 0, none: 0 };
      list.forEach(function (n) {
        // Eligibility comes from the graph's missing-verdict gate, so the
        // denominator includes unverified measures and excludes draft,
        // deferred, and rejected ones.
        if (!n.eligible) return;
        s.eligible++;
        if (n.verdict === 'pass') s.pass++;
        else if (n.verdict === 'fail') s.fail++;
        else if (n.verdict === 'skipped') s.skipped++;
        else if (n.verdict === 'inconclusive') s.inconclusive++;
        else s.none++;
      });
      return s;
    }

    function summarizeLinks(list) {
      var s = { links: 0, unresolved: 0, outdated: 0, predated: 0 };
      list.forEach(function (n) {
        (n.up || []).forEach(function (l) {
          s.links++;
          if (!l.resolved) s.unresolved++;
          if (l.direction === 'outdated') s.outdated++;
          if (l.direction === 'predated') s.predated++;
        });
      });
      return s;
    }

    function renderCoverage() {
      if (!coveragePanel) return;
      clear(coveragePanel);
      var visible = visibleRequirements();
      var cov = summarizeCoverage(visible);
      var ver = summarizeVerdicts(visible);
      var links = summarizeLinks(visible);

      coveragePanel.appendChild(el('div', { className: 'view-head' }, [
        el('h2', { text: 'Coverage' }),
        el('p', { className: 'view-sub', text: 'Coverage, verification, and link health agree with reqmd check. Every number below covers the filtered requirement set.' })
      ]));
      if (visible.length !== reqNodes.length) {
        coveragePanel.appendChild(el('p', { className: 'filter-note', text: 'Filtered view: ' + visible.length + ' of ' + reqNodes.length + ' requirements.' }));
      }

      var tiles = el('div', { className: 'tiles' });
      tiles.appendChild(tile('Expected coverage', cov.expected ? cov.covered + ' of ' + cov.expected : 'not required',
        cov.missing + ' missing · ' + cov.unresolved + ' unresolved · ' + cov.drafts + ' draft downstreams ignored',
        cov.missing > 0 || cov.unresolved > 0));
      var verDetail = ver.eligible
        ? ver.fail + ' fail · ' + ver.none + ' no verdict · ' + ver.inconclusive + ' inconclusive · ' + ver.skipped + ' skipped'
        : 'No requirement here declares itself a measure for verification';
      tiles.appendChild(tile('Verification', ver.eligible ? ver.pass + ' of ' + ver.eligible + ' pass' : 'not applicable',
        verDetail, ver.fail > 0 || ver.none > 0));
      tiles.appendChild(tile('Trace links', String(links.links),
        links.unresolved + ' unresolved · ' + (links.outdated + links.predated) + ' stale pins', links.unresolved > 0 || links.outdated + links.predated > 0));
      coveragePanel.appendChild(tiles);

      var queueSpecs = (model.queues || []).map(function (q) {
        var members = visible.filter(function (n) {
          return n.queues && Object.prototype.hasOwnProperty.call(n.queues, q.id);
        });
        return {
          title: q.title,
          body: q.body,
          filterAttr: q.filterAttr || null,
          filterValue: q.filterValue || null,
          list: members,
          noteFor: function (n) { return n.queues[q.id]; }
        };
      });
      var pending = queueSpecs.filter(function (spec) { return spec.list.length > 0; });
      if (pending.length) {
        var queues = el('div', { className: 'queues' });
        pending.forEach(function (spec) {
          queues.appendChild(queue(spec.title, spec.body, spec.filterAttr || null, spec.filterValue || null, spec.list, spec.noteFor));
        });
        coveragePanel.appendChild(queues);
      } else {
        coveragePanel.appendChild(el('div', { className: 'empty' }, [
          el('p', { className: 'empty__title', text: 'No coverage or verification exceptions in this view' }),
          el('p', { text: 'Every expected requirement is covered, every eligible measure has a verdict, and every declared trace link resolves.' })
        ]));
      }

      // Verification breakdown in worst-first order, with no-verdict in the
      // denominator.
      if (ver.eligible) {
        var bars = el('div', { className: 'dash-bars' });
        var order = VERDICT_ORDER.concat(['none']);
        order.forEach(function (outcome) {
          var n = outcome === 'none' ? ver.none : ver[outcome];
          if (!n) return;
          var label = outcome === 'none' ? 'no verdict' : outcome;
          var pct = n * 100 / ver.eligible;
          bars.appendChild(el('div', { className: 'dash-bar dash-bar--' + label.replace(' ', '-') }, [
            el('span', { className: 'dash-bar__label', text: label }),
            el('span', { className: 'dash-bar__track' }, [el('span', { className: 'dash-bar__fill', style: 'width:' + pct.toFixed(1) + '%' })]),
            el('span', { className: 'dash-bar__val', text: String(n) })
          ]));
        });
        coveragePanel.appendChild(el('div', { className: 'dash' }, [el('h3', { text: 'Verification breakdown' }), bars]));
      }
    }

    function tile(label, value, detail, attention) {
      return el('div', { className: 'tile' + (attention ? ' tile--attention' : '') }, [
        el('span', { className: 'tile__label', text: label }),
        el('span', { className: 'tile__value', text: value }),
        el('span', { className: 'tile__detail', text: detail })
      ]);
    }

    function queue(title, body, filterAttr, filterValue, list, noteFor) {
      var wrap = el('div', { className: 'queue' });
      wrap.appendChild(el('h3', { className: 'queue__title' }, [el('span', { text: title }), el('span', { className: 'queue__count', text: String(list.length) })]));
      wrap.appendChild(el('p', { className: 'queue__body', text: body }));
      if (!list.length) {
        wrap.appendChild(el('p', { className: 'muted', text: 'None.' }));
        return wrap;
      }
      var ul = el('ul', { className: 'queue__list' });
      list.slice(0, 100).forEach(function (n) {
        var note = noteFor ? noteFor(n) : '';
        var link = el('a', { href: '#' + n.id }, [el('code', { text: n.id }), el('span', { className: 'queue__req-title', text: n.title || '' })]);
        link.addEventListener('click', function (e) {
          e.preventDefault();
          jumpTo(n.id, true);
        });
        ul.appendChild(el('li', {}, [link, note ? el('span', { className: 'queue__note', text: note }) : null]));
      });
      wrap.appendChild(ul);
      if (list.length > 100) {
        wrap.appendChild(el('p', { className: 'queue__more', text: 'Showing the first 100 of ' + list.length + '.' }));
      }
      if (filterAttr) {
        var btn = el('button', { type: 'button', className: 'linkbtn', text: 'Show only these requirements' });
        btn.addEventListener('click', function () { setState(filterAttr, filterValue); });
        wrap.appendChild(btn);
      }
      return wrap;
    }

    // stickyChromeHeight returns the height of the sticky app bar plus, when it
    // is currently pinned, the sticky toolbar. Jumps must clear both or the
    // requirement heading ends up hidden underneath them.
    function stickyChromeHeight() {
      var bar = document.querySelector('.app-bar');
      var height = bar ? bar.offsetHeight : 0;
      var toolbar = document.querySelector('.toolbar');
      if (toolbar) height += toolbar.offsetHeight;
      return height;
    }

    // revealSelectedInDocument scrolls the reading view to the selected
    // requirement, so switching from Trace/Table/Coverage continues where the
    // reader was instead of jumping to the top of the document.
    //
    // The document is server-rendered, but positions shift while the hidden
    // panel is laid out again, so the scroll is repeated on the next frames.
    function revealSelectedInDocument() {
      var id = state.selected;
      if (!id) return;
      var target = document.getElementById(id);
      if (!target) return;
      openAncestorDetails(target);

      var html = document.documentElement;
      var smooth = html.style.scrollBehavior;
      html.style.scrollBehavior = 'auto';
      var offset = stickyChromeHeight() + 8;

      // Scrolling to a position derived from getBoundingClientRect would
      // compound earlier scrolls; use the absolute document offset instead.
      function jump() {
        var top = target.getBoundingClientRect().top + window.scrollY - offset;
        window.scrollTo(0, Math.max(0, top));
      }
      function highlight() {
        document.querySelectorAll('.toc__link.is-active').forEach(function (a) { a.classList.remove('is-active'); });
        var link = findByAttr(document, '.toc__link', 'href', '#' + id);
        if (link) link.classList.add('is-active');
      }

      scrollSpySuspended = true;
      jump();
      highlight();
      setTimeout(function () {
        jump();
        highlight();
        html.style.scrollBehavior = smooth;
        // Let the observer settle on the final position before it resumes,
        // and re-assert the selection highlight afterwards.
        setTimeout(function () {
          scrollSpySuspended = false;
          highlight();
        }, 60);
      }, 0);
    }

    // ── navigation helpers ──
    // jumpTo reveals a requirement without discarding the reviewer's context.
    // keepFilters keeps search and attribute filters; the target may be hidden
    // by them, in which case the filters are cleared as a last resort.
    // focusSection scrolls to a section anchor and opens every collapsed
    // <details> above it. Sections are not selectable requirements, so the
    // selection is cleared instead of set.
    function openAncestorDetails(el) {
      var opener = el.parentElement;
      while (opener) {
        if (opener.tagName === 'DETAILS') opener.open = true;
        opener = opener.parentElement;
      }
    }

    function focusSection(anchor) {
      var target = document.getElementById(anchor);
      if (!target) return;
      state.selected = null;
      computeVisible();
      openAncestorDetails(target);
      if (target.scrollIntoView) target.scrollIntoView({ block: 'start', behavior: 'smooth' });
      target.classList.add('is-flash');
      setTimeout(function () { target.classList.remove('is-flash'); }, 1200);
      if (location.hash !== '#' + anchor) history.replaceState(null, '', '#' + anchor);
    }

    function jumpTo(id, keepFilters) {
      state.view = 'document';
      state.selected = id;
      if (!keepFilters) {
        state.query = '';
        state.filters = {};
        state.explicitFilters = true;
        if (searchEl) searchEl.value = '';
      }
      computeVisible();
      if (keepFilters && !visibleSet.has(id)) {
        state.query = '';
        state.filters = {};
        state.explicitFilters = true;
        if (searchEl) searchEl.value = '';
      }
      apply();
      setView('document');
      var target = document.getElementById(id);
      if (target) {
        openAncestorDetails(target);
        window.scrollTo(0, Math.max(0, target.getBoundingClientRect().top + window.scrollY - stickyChromeHeight() - 8));
        target.classList.add('is-flash');
        setTimeout(function () { target.classList.remove('is-flash'); }, 1400);
        try { history.replaceState(null, '', location.pathname + location.search + '#' + id); } catch { /* file:// */ }
      }
    }

    var commands = [
      { key: 'view:document', glyph: '▤', label: 'View: Document', hint: 'reading view', run: function () { setView('document'); } },
      { key: 'view:table', glyph: '▦', label: 'View: Table', hint: 'dense sortable grid', run: function () { setView('table'); } },
      { key: 'view:trace', glyph: '⌘', label: 'View: Trace', hint: 'trace explorer', run: function () { setView('trace'); } },
      { key: 'view:coverage', glyph: '◔', label: 'View: Coverage', hint: 'coverage and verification', run: function () { setView('coverage'); } },
      { key: 'filters:clear', glyph: '×', label: 'Clear search and filters', hint: 'reset the current view', run: function () {
        state.filters = {}; state.query = ''; state.explicitFilters = true; if (searchEl) searchEl.value = ''; apply();
      } },
      { key: 'help:shortcuts', glyph: '?', label: 'Keyboard shortcuts', hint: 'show all shortcuts', run: function () { chrome.open('shortcuts'); } }
    ];

    // ── page chrome ──
    // The palette, its overlay stack and the keyboard model are shared with
    // the project home; this page supplies its own rows, keys and lightbox.
    chrome = setupChrome({
      commands: commands,
      items: paletteItems,
      jumpTo: jumpTo,
      searchEl: searchEl,
      searchDocId: (model.doc && model.doc.searchDocId) || '',
      localOnly: reqNodes.length > 0 && reqNodes.every(function (n) {
        var v = n.attrs && n.attrs['x-reqmd.imported'];
        return v === true || v === 'true';
      }),
      overlays: { lightbox: buildLightbox() },
      onClose: function () { clear(lightboxWell); },
      runRow: runPaletteRow,
      onKey: documentKeys
    });

    // runPaletteRow runs a row this page owns: a requirement of this
    // document, or a section anchor. Cross-document hits carry an href and
    // are followed by the chrome itself.
    function runPaletteRow(glyph, label) {
      if (glyph === '§') { jumpTo(label); return true; }
      if (glyph === '#') { focusSection(label); return true; }
      return false;
    }

    // documentKeys is this page's own half of the keyboard model: the two-key
    // view switcher. Everything else is page chrome.
    var pendingG = 0;
    function documentKeys(e) {
      var now = Date.now();
      if (pendingG && now - pendingG < 900) {
        pendingG = 0;
        var map = { d: 'document', t: 'table', r: 'trace', c: 'coverage' };
        if (map[e.key]) { e.preventDefault(); setView(map[e.key]); }
        return;
      }
      if (e.key === 'g') pendingG = now;
    }

    // paletteItems returns the results for a query in reading order: local
    // commands, then this document's sections, then cross-document hits. A
    // requirement hit replaces the current-document requirement list; that
    // local list stays as the fallback for a page carrying no shared index.
    function paletteItems(q, hits, crossDoc) {
      var out = [];
      var commandHits = [];
      commands.forEach(function (c) {
        if (!q || c.label.toLowerCase().indexOf(q) !== -1) commandHits.push(c);
      });
      if (!q) return commandHits.slice(0, 40);
      out = out.concat(commandHits.slice(0, 4));

      // Normalized query: punctuation and case are ignored so "sysfm1" finds
      // SYS-FMT-001. Fuzzy matches are only considered from 2 characters on,
      // otherwise a single letter would match almost every requirement.
      var needle = normalize(q);
      var fuzzy = needle.length >= 2;

      // Sections are navigation targets only: they have no ID and are never
      // counted, but a folder you cannot jump to is not navigable.
      var sections = [];
      for (var j = 0; j < sectionNodes.length; j++) {
        var sec = sectionNodes[j];
        var secTitle = (sec.title || '').toLowerCase();
        var secScore = -1;
        if (secTitle === q || secTitle.indexOf(q) === 0) secScore = 3;
        else if (secTitle.indexOf(q) !== -1) secScore = 4;
        else if (fuzzy && fuzzyScore(sec.title, needle) >= 0) secScore = 5;
        if (secScore < 0) continue;
        sections.push({ key: 'sec:' + sec.id, glyph: '#', label: sec.id, hint: sec.title || '', sectionAnchor: sec.id });
      }
      out = out.concat(sections.slice(0, 5));

      if (crossDoc) {
        hits.forEach(function (hit) {
          out.push({ key: 'hit:' + hit.href + ':' + hit.id, glyph: '§', label: hit.id, hint: hit.title || '', href: hit.href, hit: hit });
        });
        return out.slice(0, 40);
      }

      // Export fallback (no shared index on this page): rank this document's
      // own requirements.
      var reqHits = [];
      for (var i = 0; i < reqNodes.length; i++) {
        var node = reqNodes[i];
        var score = matchScore(node, q, needle, fuzzy);
        if (score < 0) continue;
        reqHits.push({ node: node, score: score, index: i });
      }
      reqHits.sort(function (a, b) {
        if (a.score !== b.score) return a.score - b.score;
        return a.index - b.index;
      });
      var limit = fuzzy ? 30 : 40;
      reqHits.slice(0, limit).forEach(function (hit) {
        var node = hit.node;
        out.push({ key: 'req:' + node.id, glyph: '§', label: node.id, hint: node.title || '', reqId: node.id });
      });
      return out.slice(0, 40);
    }

    // matchScore ranks a requirement against the palette query; -1 means "no
    // match". Lower is better:
    //   0  ID equals the query
    //   1  query is an ID prefix / starts an ID segment ("sysfmt1", "fmt")
    //   2  ID contains the query
    //   3  title starts with the query
    //   4  title contains the query
    //   5+ fuzzy: the query's characters appear in order
    //
    // A query that spells an ID segment prefix ("graph" → SW-GRA-001) is
    // treated like an ID hit rather than a title hit; otherwise a title that
    // merely starts with the word would outrank it.
    function matchScore(node, q, needle, fuzzy) {
      var id = node.id.toLowerCase();
      var title = (node.title || '').toLowerCase();
      var dense = normalize(q);
      if (id === q) return 0;
      if (dense.length >= 2 && denseStartsSegment(node.id, dense)) return 1;
      if (id.indexOf(q) === 0) return 1;
      if (idSegmentStart(id, q)) return 1;
      if (id.indexOf(q) !== -1) return 2;
      if (title.indexOf(q) === 0) return 3;
      if (title.indexOf(q) !== -1) return 4;
      if (!fuzzy) return -1;

      var idScore = fuzzyScore(node.id, needle);
      var titleScore = fuzzyScore(node.title || '', needle);
      if (idScore < 0 && titleScore < 0) return -1;
      var best = idScore;
      // An ID match always beats a title match of the same quality.
      if (titleScore >= 0 && (best < 0 || titleScore + 8 < best)) best = titleScore + 8;
      return 5 + best;
    }

    // fuzzyScore scores how well needle matches hay. Two readings are tried
    // and the better one wins:
    //   literal — the needle appears contiguously (cheap, prefers the start of
    //             a segment: "graph" → "…/graph");
    //   dense   — the needle matches the separator-free haystack, so "sysfm1"
    //             finds "SYS-FMT-001" (leading characters must be a prefix of
    //             a segment);
    //   sparse  — the needle's characters appear in order anywhere.
    function fuzzyScore(hay, needle) {
      if (!needle) return 0;
      var lower = hay.toLowerCase();
      var best = literalScore(lower, needle);
      var dense = denseScore(normalize(lower), needle);
      if (dense >= 0 && (best < 0 || dense < best)) best = dense;
      var sparse = sparseScore(lower, needle);
      if (sparse >= 0 && (best < 0 || sparse < best)) best = sparse;
      return best;
    }

    // literalScore rewards a contiguous match and matches starting a segment.
    function literalScore(lower, needle) {
      var at = lower.indexOf(needle);
      if (at < 0) return -1;
      var boundary = at === 0 || !/[a-z0-9]/.test(lower[at - 1]);
      return at * 0.2 + (boundary ? 0 : 4);
    }

    // denseScore matches against the separator-free haystack. The first two
    // needle characters must occur contiguously (normally as a segment
    // prefix, e.g. "fm" in "…fmt001"), which keeps unrelated hits out; the
    // rest may only be skimmed over a short distance.
    function denseScore(dense, needle) {
      var head = needle.slice(0, 2);
      var at = dense.lastIndexOf(head);
      if (at < 0) return -1;
      var pos = at + head.length;
      var skim = 0;
      for (var i = head.length; i < needle.length; i++) {
        var next = dense.indexOf(needle[i], pos);
        if (next < 0) return -1;
        skim += next - pos;
        pos = next + 1;
      }
      return at * 0.2 + skim * 0.15;
    }

    // sparseScore is a plain subsequence walk; consecutive characters and
    // segment starts are cheap, scattered characters are expensive.
    function sparseScore(hay, needle) {
      var hi = 0;
      var score = 0;
      var prev = -2;
      for (var i = 0; i < needle.length; i++) {
        var found = hay.indexOf(needle[i], hi);
        if (found < 0) return -1;
        var gap = found - (prev + 1);
        if (gap === 0) score -= 2;
        else if (gap <= 2) score -= 1;
        else score += gap;
        if (found === 0 || !/[a-z0-9]/.test(hay[found - 1])) score -= 1.5;
        prev = found;
        hi = found + 1;
      }
      return score + 6;
    }

    // Requirement references rendered inside an analytical view open the
    // Document view, where the anchor actually lives.
    document.addEventListener('click', function (e) {
      var hit = e.target.closest ? e.target.closest('[data-open-req]') : null;
      if (!hit) return;
      var id = hit.getAttribute('data-open-req');
      if (!id || !byId[id]) return;
      e.preventDefault();
      jumpTo(id, true);
    });
    document.addEventListener('keydown', function (e) {
      if (e.key !== 'Enter' && e.key !== ' ') return;
      var hit = e.target.closest ? e.target.closest('[data-open-req]') : null;
      if (!hit || hit.tagName === 'A') return;
      var id = hit.getAttribute('data-open-req');
      if (!id || !byId[id]) return;
      e.preventDefault();
      jumpTo(id, true);
    });

    Array.prototype.forEach.call(document.querySelectorAll('.viewswitch__btn'), function (btn) {
      btn.addEventListener('click', function () { setView(btn.getAttribute('data-view')); });
    });

    if (searchEl) {
      var debounce;
      searchEl.addEventListener('input', function () {
        clearTimeout(debounce);
        debounce = setTimeout(function () {
          state.query = searchEl.value;
          apply();
        }, 120);
      });
    }

    Array.prototype.forEach.call(document.querySelectorAll('[data-filter-attr]'), function (input) {
      input.addEventListener('change', function () {
        toggleFilter(input.getAttribute('data-filter-attr'), input.value, input.checked);
      });
    });

    // Filter and column menus are native <details>; a popover should also close
    // when the reader clicks elsewhere or presses Escape.
    document.addEventListener('click', function (e) {
      if (e.target.closest && e.target.closest('details.filter, details.columns')) return;
      closeMenus();
    });

    // ── outline width ──
    // The outline defaults to 25% of the viewport and is one CSS variable.
    // Drag the handle (or use the arrow keys) to set a fixed width; the value
    // is remembered per export origin. Double-click clears it back to 25%.
    var TOC_MIN = 200, TOC_MAX = 520;
    function tocWidth() {
      var el = document.querySelector('.toc');
      return el ? Math.round(el.getBoundingClientRect().width) : 0;
    }
    function syncTocHandle(width) {
      var handle = document.querySelector('[data-action="resize-toc"]');
      if (handle) handle.setAttribute('aria-valuenow', String(width));
    }
    function setTocWidth(px) {
      var w = Math.max(TOC_MIN, Math.min(TOC_MAX, Math.round(px)));
      document.documentElement.style.setProperty('--toc-w', w + 'px');
      syncTocHandle(w);
      try { localStorage.setItem('reqmd-toc-w', String(w)); } catch { /* private mode */ }
    }
    function resetTocWidth() {
      document.documentElement.style.removeProperty('--toc-w');
      syncTocHandle(tocWidth());
      try { localStorage.removeItem('reqmd-toc-w'); } catch { /* private mode */ }
    }

    function setupTocResizer() {
      var handle = document.querySelector('[data-action="resize-toc"]');
      if (!handle) return;
      try {
        var saved = parseInt(localStorage.getItem('reqmd-toc-w'), 10);
        if (saved) setTocWidth(saved);
        else syncTocHandle(tocWidth());
      } catch { /* private mode */ }

      handle.addEventListener('pointerdown', function (e) {
        e.preventDefault();
        handle.setPointerCapture(e.pointerId);
        document.body.classList.add('toc-resizing');
        function move(ev) { setTocWidth(ev.clientX); }
        function stop() {
          document.body.classList.remove('toc-resizing');
          handle.removeEventListener('pointermove', move);
          handle.removeEventListener('pointerup', stop);
        }
        handle.addEventListener('pointermove', move);
        handle.addEventListener('pointerup', stop);
      });
      handle.addEventListener('dblclick', resetTocWidth);
      handle.addEventListener('keydown', function (e) {
        if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return;
        e.preventDefault();
        setTocWidth(tocWidth() + (e.key === 'ArrowRight' ? 16 : -16));
      });
    }

    // ── init ──
    restoreState();
    setView(state.view);

    // A #REQ-ID deep link selects Document mode and reveals the target.
    if (location.hash.length > 1) {
      var hashId = safeFragment(location.hash.slice(1));
      if (byId[hashId] || document.getElementById(hashId)) {
        jumpTo(hashId);
      }
    }

    setupTocResizer();
    setupOutlineClicks();
    setupScrollSpy();
    apply();

    // Expose a tiny surface for tests and same-page integrations.
    window.reqmd = {
      setView: setView,
      setFilter: setState,
      setSearch: function (q) {
        state.query = q;
        if (searchEl) searchEl.value = q;
        apply();
      },
      jumpTo: jumpTo,
      state: state,
      visibleIDs: function () { return Array.from(visibleSet); }
    };
  }

  // closeMenus closes the native <details> filter and column popovers.
  function closeMenus() {
    Array.prototype.forEach.call(document.querySelectorAll('details.filter[open], details.columns[open]'), function (d) {
      d.removeAttribute('open');
    });
  }

  // ── page chrome ──
  // setupChrome owns what both pages share: the overlay stack, the command
  // palette, the shortcut dialog, the keyboard model and the cancelable live
  // reload. A page supplies the rows it lists (items), the ones it runs itself
  // (runRow), the keys it adds (onKey), and any extra overlay it owns.
  function setupChrome(cfg) {
    cfg = cfg || {};
    var commands = cfg.commands || [];
    var overlays = {
      palette: document.getElementById('palette'),
      shortcuts: document.getElementById('shortcuts')
    };
    Object.keys(cfg.overlays || {}).forEach(function (name) {
      if (cfg.overlays[name]) overlays[name] = cfg.overlays[name];
    });

    // ── overlays ──
    var overlayOpen = null;
    var paletteInput = document.querySelector('[data-palette-input]');
    var paletteList = document.querySelector('[data-palette-list]');
    var paletteEmpty = document.querySelector('[data-palette-empty]');
    var paletteIndex = 0;
    var lastFocus = null;
    // paletteResult is the response the current query rendered; paletteFilters
    // is the chip state, kept across query changes.
    var paletteResult = null;
    var paletteFilters = {};
    // paletteScope is the palette's local/global switch ('all' | 'doc'). It is
    // separate from paletteFilters so a "This doc" scope does not fight the
    // facet-chip state: the doc filter is injected at query time, not stored as
    // a chip.
    var paletteScope = 'all';
    var scopeEl = document.querySelector('[data-palette-scope]');
    // The facet universe is palette-scoped and only ever grows: the response
    // facets are counts over the filtered set, so a value can disappear from a
    // later response while its chip is still selected.
    var PALETTE_FACET_KINDS = ['doc', 'status', 'verdict'];
    var paletteFacetUniverse = { doc: {}, status: {}, verdict: {} };
    var paletteFacetSig = '';

    // One provider feeds the palette. A late response repaints only while the
    // palette is open, so it cannot rewrite a closed box.
    var searchProvider = createSearchProvider(function (res) {
      paletteResult = res;
      if (overlayOpen === 'palette') paintPalette(paletteQuery());
    }, SEARCH_LIMIT);

    // A live reload would throw away an open result list: cancel it, re-run the
    // search in place, and reload once the palette closes.
    var reloadPending = false;
    document.addEventListener('reqmd:reload', function (e) {
      if (overlayOpen !== 'palette' || !paletteQuery()) return;
      e.preventDefault();
      reloadPending = true;
      renderPalette(paletteQuery());
    });

    function openOverlay(name) {
      var overlay = overlays[name];
      if (!overlay) return;
      lastFocus = document.activeElement;
      overlayOpen = name;
      overlay.hidden = false;
      document.body.classList.add('overlay-open');
      if (name === 'palette') {
        paletteIndex = 0;
        if (paletteInput) { paletteInput.value = ''; }
        renderPalette('');
        if (paletteInput) paletteInput.focus();
      } else {
        // The panel itself is the first tab stop when it has no controls.
        var focusable = overlay.querySelector(FOCUSABLE) || overlay.querySelector('[tabindex="-1"]');
        if (focusable) focusable.focus();
      }
    }

    function closeOverlays() {
      Object.keys(overlays).forEach(function (k) {
        if (overlays[k]) overlays[k].hidden = true;
      });
      if (cfg.onClose) cfg.onClose();
      overlayOpen = null;
      document.body.classList.remove('overlay-open');
      if (lastFocus && lastFocus.focus) lastFocus.focus();
      // A reload that was held back by an open search runs now. Selecting a row
      // navigates after this, so the click still wins over the reload.
      if (reloadPending) {
        reloadPending = false;
        location.reload();
      }
    }
    function paletteQuery() {
      return (paletteInput ? paletteInput.value : '').toLowerCase().trim();
    }

    // scopedFilters returns the filters for the current scope. "This doc" is
    // the doc facet narrowed to the current document's search identity; the
    // existing chips (status, verdict) ride along untouched.
    function scopedFilters() {
      if (paletteScope !== 'doc' || !cfg.searchDocId) return paletteFilters;
      var f = {};
      Object.keys(paletteFilters).forEach(function (k) { f[k] = paletteFilters[k]; });
      f.doc = [cfg.searchDocId];
      return f;
    }

    // paletteActive returns the index of the row marked active, which is the
    // single source of truth for "what will Enter run".
    function paletteActive() {
      if (!paletteList) return -1;
      var active = paletteList.querySelector('.palette__item.is-active');
      if (!active) return -1;
      return Number(active.getAttribute('data-index'));
    }

    function setPaletteActive(i) {
      if (!paletteList) return;
      var buttons = paletteList.querySelectorAll('.palette__item');
      if (!buttons.length) return;
      i = Math.max(0, Math.min(i, buttons.length - 1));
      Array.prototype.forEach.call(buttons, function (b, n) {
        var on = n === i;
        b.classList.toggle('is-active', on);
        var li = b.parentElement;
        if (li) li.setAttribute('aria-selected', on ? 'true' : 'false');
      });
      paletteIndex = i;
      var active = buttons[i];
      if (active && active.scrollIntoView) active.scrollIntoView({ block: 'nearest' });
    }

    // paletteAttrs carries everything a row needs to run itself, so a stale
    // list cannot run the wrong item.
    function paletteAttrs(item, i, active, extraClass) {
      var attrs = {
        type: 'button',
        className: 'palette__item' + (extraClass || '') + (i === active ? ' is-active' : ''),
        'data-index': i,
        'data-glyph': item.glyph,
        'data-label': item.label,
        'data-hint': item.hint || ''
      };
      if (item.href) attrs['data-href'] = item.href;
      return attrs;
    }

    function wirePaletteButton(button, i) {
      button.addEventListener('click', function () { runPaletteIndex(Number(button.getAttribute('data-index'))); });
      button.addEventListener('mousemove', function () {
        if (paletteActive() !== i) setPaletteActive(i);
      });
      return button;
    }

    function plainPaletteButton(item, i, active) {
      var button = el('button', paletteAttrs(item, i, active), [
        el('span', { className: 'palette__glyph', 'aria-hidden': 'true', text: item.glyph }),
        el('span', { className: 'palette__text' }, [
          el('span', { className: 'palette__label', text: item.label }),
          el('span', { className: 'palette__hint', text: item.hint || '' })
        ])
      ]);
      return wirePaletteButton(button, i);
    }

    // hitButton renders one cross-document hit: monospace ID, title, document
    // badge, status and verdict pills, and the snippet with the query terms
    // marked. Every part is a DOM node, never snippet HTML.
    function hitButton(item, i, active, terms) {
      var hit = item.hit;
      var meta = [];
      if (hit.docTitle) meta.push(el('span', { className: 'palette__doc', text: hit.docTitle }));
      if (hit.status) {
        meta.push(el('span', { className: 'palette__chip-status chip is-' + classToken(hit.status), text: hit.status }));
      }
      if (hit.verdict) {
        meta.push(el('span', { className: 'palette__verdict chip chip--' + classToken(hit.verdict), text: hit.verdict }));
      }
      var button = el('button', paletteAttrs(item, i, active, ' palette__item--hit'), [
        el('span', { className: 'palette__glyph', 'aria-hidden': 'true', text: item.glyph }),
        el('span', { className: 'palette__text' }, [
          el('span', { className: 'palette__label' }, [
            el('code', { className: 'palette__id', text: hit.id }),
            hit.title ? el('span', { className: 'palette__hittitle', text: hit.title }) : null,
            hit.matchKind === 'semantic' ? el('span', { className: 'palette__match', text: 'semantic' }) : null
          ]),
          hit.snippet ? el('span', { className: 'palette__snippet' }, highlightSnippet(hit.snippet, terms)) : null,
          meta.length ? el('span', { className: 'palette__meta' }, meta) : null
        ])
      ]);
      return wirePaletteButton(button, i);
    }

    // renderPalette asks the provider for the current query and paints the
    // rows. Painting is separate (paintPalette) so a late response can repaint
    // without starting another request.
    function renderPalette(q) {
      if (!paletteList) return;
      if (searchProvider) searchProvider.search(q, scopedFilters());
      paintPalette(q);
    }

    // paletteRows builds the rows the palette lists: a page with local rows
    // supplies them, and one without (the project home) shows only what the
    // shared cross-document index answers.
    function paletteRows(hits, crossDoc) {
      if (cfg.items) return cfg.items(paletteQuery(), hits, crossDoc) || [];
      return hits.map(function (hit) {
        return { key: 'hit:' + hit.href + ':' + hit.id, glyph: '§', label: hit.id, hint: hit.title || '', href: hit.href, hit: hit };
      });
    }

    function paintPalette(q) {
      if (!paletteList) return;
      clear(paletteList);
      var hits = paletteResult && paletteResult.hits ? paletteResult.hits : [];
      // A code-proxy document's own symbols are never indexed, so a "This doc"
      // scope must fall back to the local ranker there; every other page keeps
      // the cross-document index (which also spans paginated documents).
      var crossDoc = !!searchProvider.crossDoc;
      if (paletteScope === 'doc' && cfg.localOnly) crossDoc = false;
      var items = paletteRows(hits, crossDoc);
      var active = paletteIndex;
      if (active >= items.length) active = 0;
      var terms = highlightTerms(q);
      items.forEach(function (item, i) {
        var button = item.hit ? hitButton(item, i, active, terms) : plainPaletteButton(item, i, active);
        paletteList.appendChild(el('li', { role: 'option', 'aria-selected': i === active ? 'true' : 'false' }, [button]));
      });
      paletteIndex = active;
      if (paletteEmpty) paletteEmpty.hidden = items.length > 0;
      ensurePaletteFilters();
      paintPaletteFacets();
      paintPaletteSub();
      paintPaletteStatus();
      var activeButton = paletteList.querySelector('.palette__item.is-active');
      if (activeButton && activeButton.scrollIntoView) activeButton.scrollIntoView({ block: 'nearest' });
    }

    // chipFilterSpec reads a filter chip's kind and value. The canonical
    // markup is data-filter="status:approved"; the split attributes are
    // accepted too so the server-side markup can pick either spelling.
    function chipFilterSpec(chip) {
      var spec = chip.getAttribute('data-filter') || chip.getAttribute('data-palette-filter') || '';
      var value = chip.getAttribute('data-filter-value') || '';
      var kindAttr = chip.getAttribute('data-filter-kind') || '';
      var cut = spec.indexOf(':');
      if (cut > 0) return { kind: spec.slice(0, cut), value: spec.slice(cut + 1) };
      if (!spec && kindAttr && value) return { kind: kindAttr, value: value };
      if (spec && value) return { kind: spec, value: value };
      return null;
    }

    // mergePaletteFacets grows the palette universe from one response; anything
    // that is not an object of counts is ignored rather than trusted.
    function mergePaletteFacets(facets) {
      if (!facets || typeof facets !== 'object') return;
      PALETTE_FACET_KINDS.forEach(function (kind) {
        var counts = facets[kind];
        if (!counts || typeof counts !== 'object') return;
        Object.keys(counts).forEach(function (value) {
          if (value) paletteFacetUniverse[kind][value] = true;
        });
      });
    }

    // paletteFacetValues lists a kind's chips: everything the responses have
    // reported plus anything currently selected, sorted so a rebuild is stable
    // and a click never reshuffles the row it sits in.
    function paletteFacetValues(kind) {
      var values = {};
      Object.keys(paletteFacetUniverse[kind]).forEach(function (v) { values[v] = true; });
      ((paletteFilters && paletteFilters[kind]) || []).forEach(function (v) { if (v) values[v] = true; });
      return Object.keys(values).sort();
    }

    // paletteChipState records what a rebuild is about to throw away: whether a
    // chip is selected and the count it last showed.
    function paletteChipState(wrap) {
      var state = {};
      if (!wrap) return state;
      Array.prototype.forEach.call(wrap.querySelectorAll('[data-filter]'), function (chip) {
        var spec = chipFilterSpec(chip);
        if (!spec) return;
        var count = chip.querySelector('.palette__chip-count');
        state[spec.kind + ':' + spec.value] = {
          on: chip.classList.contains('is-on'),
          count: count ? count.textContent : ''
        };
      });
      return state;
    }

    // ensurePaletteFilters builds the facet chips: the templates do not know
    // the facet universe, so the client owns this markup. It rebuilds only when
    // a new value appears, carrying the selection and counts across.
    function ensurePaletteFilters() {
      if (!paletteList || !paletteList.parentNode) return null;
      mergePaletteFacets(paletteResult ? paletteResult.facets : null);
      var panel = paletteList.parentNode;
      var wrap = panel.querySelector('.palette__filters');
      var groups = [];
      PALETTE_FACET_KINDS.forEach(function (kind) {
        // A "This doc" scope is the doc facet itself: a doc chip would show one
        // unselected value and fight the scope toggle.
        if (paletteScope === 'doc' && kind === 'doc') return;
        var values = paletteFacetValues(kind);
        if (values.length) groups.push({ kind: kind, values: values });
      });
      if (!groups.length) return wrap;
      var sig = groups.map(function (g) { return g.kind + '=' + g.values.join(','); }).join(';');
      if (wrap && sig === paletteFacetSig) return wrap;
      var state = paletteChipState(wrap);
      if (!wrap) {
        wrap = el('div', { className: 'palette__filters', role: 'group', 'aria-label': 'Search filters' });
        panel.insertBefore(wrap, paletteList);
      }
      clear(wrap);
      groups.forEach(function (group) {
        group.values.forEach(function (value) {
          var key = group.kind + ':' + value;
          var prev = state[key] || {};
          wrap.appendChild(el('button', {
            type: 'button',
            className: 'palette__chip' + (prev.on ? ' is-on' : ''),
            'data-filter': key
          }, [
            el('span', { className: 'palette__chip-label', text: value }),
            el('span', { className: 'palette__chip-count', text: prev.count || '' })
          ]));
        });
      });
      paletteFacetSig = sig;
      setupPaletteFilters();
      return wrap;
    }

    // paintPaletteFacets writes the response counts onto the chips the palette
    // renders. The chip state itself lives on the elements, so it survives
    // every query change.
    function paintPaletteFacets() {
      var wrap = document.querySelector('.palette__filters');
      if (!wrap) return;
      var facets = (paletteResult && paletteResult.facets) || {};
      Array.prototype.forEach.call(wrap.querySelectorAll('[data-filter],[data-palette-filter]'), function (chip) {
        var spec = chipFilterSpec(chip);
        if (!spec) return;
        var counts = facets[spec.kind];
        var n = counts && typeof counts[spec.value] === 'number' ? counts[spec.value] : null;
        var label = chip.querySelector('.palette__chip-count');
        // The response counts only the values it matched: a value it does not
        // name has no matches now. The chip keeps its selection and its place
        // (the universe only grows) but loses the stale count.
        if (!label) {
          if (n === null) return;
          label = el('span', { className: 'palette__chip-count' });
          chip.appendChild(label);
        }
        label.textContent = n === null ? '' : String(n);
      });
    }

    // paintPaletteSub names the search scope and how much it matched, so an
    // empty list reads as "nothing matched" rather than "still loading".
    function paintPaletteSub() {
      if (!paletteList || !paletteList.parentNode) return;
      var panel = paletteList.parentNode;
      var sub = panel.querySelector('.palette__sub');
      var query = paletteQuery();
      var text = '';
      if (searchProvider && searchProvider.server && query) {
        if (paletteResult && paletteResult.error) text = 'Search failed - the endpoint did not answer';
        else if (paletteResult) text = paletteResult.total + (paletteResult.total === 1 ? ' match across all documents' : ' matches across all documents');
        else text = 'Searching all documents…';
      } else if (searchProvider && searchProvider.crossDoc && query) {
        // The exported index carries metadata only; the page toolbar stays the
        // way into full body text.
        text = 'Cross-document title & attribute search - use the page toolbar for full body text';
      }
      if (!text) { if (sub) sub.hidden = true; return; }
      if (!sub) {
        sub = el('p', { className: 'palette__sub' });
        panel.insertBefore(sub, paletteList);
      }
      sub.hidden = false;
      sub.textContent = text;
    }

    // semanticNote is the tooltip of a degraded pill: the statuses are the
    // server's own spellings, and each names what the reader can do about it.
    function semanticNote(status) {
      if (status === 'disabled_limit') return 'Too many requirements for the vector index (see --semantic-max-reqs)';
      if (status === 'disabled_memory') return 'Not enough memory for the vector index';
      if (status === 'error') return 'The embedding model could not be loaded';
      return 'Semantic search is not answering';
    }

    // ensurePaletteStatus creates the footer pill the semantic status is painted
    // into. Like the filter chips, the client owns this markup because the
    // templates cannot know the status; a page without a palette footer answers
    // null instead of throwing.
    function ensurePaletteStatus() {
      if (!paletteList || !paletteList.parentNode) return null;
      var panel = paletteList.parentNode;
      var pill = panel.querySelector('.palette__status');
      if (pill) return pill;
      var foot = panel.querySelector('.palette__foot');
      if (!foot) return null;
      pill = el('span', { className: 'palette__status' });
      foot.appendChild(pill);
      return pill;
    }

    // paintPaletteStatus reads resp.semantic from the last search response: a
    // ready engine names its model, indexing says the build is running, and
    // every degraded state reads as full-text only with the reason in the
    // tooltip. Off (or no response yet) shows nothing at all.
    function paintPaletteStatus() {
      var pill = ensurePaletteStatus();
      if (!pill) return;
      var semantic = (paletteResult && paletteResult.semantic) || null;
      var status = (semantic && semantic.status) || 'off';
      var text = '';
      var note = '';
      if (status === 'ready') {
        text = 'Semantic: ' + ((semantic && semantic.model) || 'model');
      } else if (status === 'indexing') {
        text = 'Semantic: indexing...';
      } else if (status === 'disabled_limit' || status === 'disabled_memory' || status === 'error') {
        text = 'Semantic off (full-text active)';
        note = semanticNote(status);
      }
      if (!text) {
        pill.hidden = true;
        pill.textContent = '';
        pill.removeAttribute('title');
        return;
      }
      pill.hidden = false;
      pill.textContent = text;
      if (note) pill.setAttribute('title', note);
      else pill.removeAttribute('title');
    }

    // setupPaletteFilters wires the chips the palette renders. It runs again
    // after a rebuild, and a rebuild replaces the elements, so a chip never
    // carries two click handlers.
    function setupPaletteFilters() {
      var wrap = document.querySelector('.palette__filters');
      if (!wrap) return;
      Array.prototype.forEach.call(wrap.querySelectorAll('[data-filter],[data-palette-filter]'), function (chip) {
        var spec = chipFilterSpec(chip);
        if (!spec) return;
        chip.addEventListener('click', function () { togglePaletteFilter(spec.kind, spec.value, chip); });
      });
    }

    // togglePaletteFilter re-runs the current query with the chip applied and
    // keeps the chips of the other kinds as they are. A kind is a radio group:
    // the endpoint filters on one value per kind.
    function togglePaletteFilter(kind, value, chip) {
      var on = !chip.classList.contains('is-on');
      Array.prototype.forEach.call(document.querySelectorAll('.palette__filters .is-on'), function (other) {
        var spec = chipFilterSpec(other);
        if (spec && spec.kind === kind) other.classList.remove('is-on');
      });
      chip.classList.toggle('is-on', on);
      if (on) paletteFilters[kind] = [value];
      else delete paletteFilters[kind];
      renderPalette(paletteQuery());
    }

    // samePageHref reports whether an href resolves to this very page (search
    // included), so a hit here is revealed instead of reloaded.
    function samePageHref(href) {
      var url;
      try { url = new URL(href, location.href); } catch { return false; }
      return url.pathname === location.pathname && url.search === location.search;
    }

    // openHit navigates to a cross-document hit: root prefix first, then a
    // same-page fragment jumps in place rather than reloading the document.
    function openHit(href) {
      var target = safeHref(searchProvider.rootPrefix + (href || ''));
      if (!target) return;
      var cut = target.indexOf('#');
      var fragment = cut === -1 ? '' : safeFragment(target.slice(cut + 1));
      if (fragment && cfg.jumpTo && samePageHref(target)) { cfg.jumpTo(fragment); return; }
      navigate(target);
    }

    // runPaletteIndex runs the row at index i. The row carries everything it
    // needs, so a stale list cannot run the wrong item. A row without an href
    // belongs to the page (a requirement or a section anchor) and is offered to
    // cfg.runRow before the command list.
    function runPaletteIndex(i) {
      var buttons = paletteList ? paletteList.querySelectorAll('.palette__item') : [];
      var button = buttons[i];
      if (!button) return;
      var href = button.getAttribute('data-href');
      var glyph = button.getAttribute('data-glyph');
      var label = button.getAttribute('data-label');
      var command = commands.filter(function (c) { return c.label === label; })[0];
      closeOverlays();
      if (href) {
        openHit(href);
      } else if (cfg.runRow && cfg.runRow(glyph, label)) {
        return;
      } else if (command && typeof command.run === 'function') {
        command.run();
      }
    }

    function movePalette(delta) {
      var buttons = paletteList ? paletteList.querySelectorAll('.palette__item') : [];
      if (!buttons.length) return;
      var current = paletteActive();
      if (current < 0) current = 0;
      setPaletteActive((current + delta + buttons.length) % buttons.length);
    }
    // ── wiring ──
    function onKey(e) {
      var t = e.target;
      var typing = t && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.tagName === 'SELECT' || t.isContentEditable);

      if (overlayOpen) {
        if (e.key === 'Escape') { closeOverlays(); return; }
        if (overlayOpen === 'palette') {
          if (e.key === 'ArrowDown') { e.preventDefault(); movePalette(1); return; }
          if (e.key === 'ArrowUp') { e.preventDefault(); movePalette(-1); return; }
          if (e.key === 'Enter') { e.preventDefault(); runPaletteIndex(paletteActive()); return; }
          trapFocus(overlays.palette.querySelector('.overlay__panel'), e);
          return;
        }
        trapFocus(overlays[overlayOpen].querySelector('.overlay__panel'), e);
        return;
      }

      if ((e.metaKey || e.ctrlKey) && !e.altKey && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        openOverlay('palette');
        return;
      }
      // Ignore modified keys for single-letter shortcuts.
      if (e.metaKey || e.ctrlKey || e.altKey) return;
      if (typing) {
        if (e.key === 'Escape') {
          if (t.blur) t.blur();
          closeMenus();
        }
        return;
      }

      if (e.key === 'Escape') {
        if (document.body.classList.contains('toc-open')) {
          document.body.classList.remove('toc-open');
        }
        closeMenus();
        return;
      }
      if (e.key === '/') {
        e.preventDefault();
        if (cfg.searchEl) cfg.searchEl.focus();
        else openOverlay('palette');
        return;
      }
      if (e.key === '?') { e.preventDefault(); openOverlay('shortcuts'); return; }
      if (e.key === 't') { toggleThemeButton(); return; }
      // Keys this page adds on top of the shared model.
      if (cfg.onKey) cfg.onKey(e);
    }

    function toggleThemeButton() {
      var b = document.querySelector('[data-action="theme"]');
      if (b) b.click();
    }

    document.addEventListener('keydown', onKey);

    Array.prototype.forEach.call(document.querySelectorAll('[data-action]'), function (btn) {
      var action = btn.getAttribute('data-action');
      btn.addEventListener('click', function () {
        switch (action) {
          case 'palette': openOverlay('palette'); break;
          case 'toggle-toc': {
            var open = document.body.classList.toggle('toc-open');
            btn.setAttribute('aria-expanded', open ? 'true' : 'false');
            break;
          }
          case 'close-overlays': closeOverlays(); break;
        }
      });
    });

    if (paletteInput) {
      paletteInput.addEventListener('input', function () {
        paletteIndex = 0;
        renderPalette(paletteQuery());
      });
    }

    // The scope toggle appears only on a document page (where the current
    // document's search identity is known); the project home always searches
    // globally.
    if (scopeEl && cfg.searchDocId) {
      scopeEl.hidden = false;
      scopeEl.addEventListener('click', function (e) {
        var btn = e.target.closest('[data-scope]');
        if (!btn) return;
        paletteScope = btn.getAttribute('data-scope');
        // "This doc" owns the doc filter: drop any doc chip selected in "All
        // docs" so it cannot come back invisible-but-still-applied.
        delete paletteFilters.doc;
        paletteFacetSig = '';
        Array.prototype.forEach.call(scopeEl.querySelectorAll('[data-scope]'), function (b) {
          b.classList.toggle('is-on', b === btn);
        });
        paletteIndex = 0;
        renderPalette(paletteQuery());
      });
    }

    return { open: openOverlay, close: closeOverlays };
  }

  // ── project page ──
  function initProjectPage() {
    // The palette is page chrome, not a document-page feature: the project home
    // opens it with Ctrl K (or "/") and searches the shared cross-document
    // index, so the same overlay, keyboard model and reload listener are wired
    // here. It needs no row source of its own: the cross-document hits are the
    // rows.
    setupChrome();

    // The catalog tables (authored plus the folded imported groups) are the
    // primary way into a document: make the whole row clickable, not just its
    // title link.
    var catalog = document.querySelector('.catalog');
    if (catalog) {
      catalog.addEventListener('click', function (e) {
        if (e.target.closest('a')) return;
        var row = e.target.closest('tr[data-href]');
        if (row) navigate(row.getAttribute('data-href'));
      });
    }

    initHideImported();
  }

  // initHideImported wires the "Hide imported" toggle on the project home: it
  // folds away the imported catalog groups and the imported queue rows, and
  // keeps each queue's count and "showing X of Y" line truthful. The choice is
  // remembered in localStorage and overridable via ?imported=0.
  function initHideImported() {
    var input = document.querySelector('[data-hide-imported]');
    if (!input) return;
    var KEY = 'reqmd-hide-imported';

    function apply(hide) {
      input.checked = hide;
      document.querySelectorAll('.catalog-group').forEach(function (g) { g.hidden = hide; });
      document.querySelectorAll('.queue').forEach(function (q) {
        var at = Number(q.getAttribute('data-authored-total') || 0);
        var it = Number(q.getAttribute('data-imported-total') || 0);
        var as = Number(q.getAttribute('data-authored-shown') || 0);
        var is = Number(q.getAttribute('data-imported-shown') || 0);
        q.querySelectorAll('li[data-imported]').forEach(function (li) { li.hidden = hide; });
        var count = q.querySelector('.queue__count');
        if (count) count.textContent = String(hide ? at : at + it);
        var more = q.querySelector('.queue__more');
        if (more) {
          var shown = hide ? as : as + is;
          var total = hide ? at : at + it;
          if (shown < total) { more.hidden = false; more.textContent = 'Showing ' + shown + ' of ' + total + '.'; }
          else more.hidden = true;
        }
        q.hidden = hide && at === 0;
      });
    }

    var hide = false;
    try {
      if (new URLSearchParams(location.search).get('imported') === '0') hide = true;
      else hide = localStorage.getItem(KEY) === '1';
    } catch (e) { /* storage unavailable */ }
    apply(hide);

    input.addEventListener('change', function () {
      try { localStorage.setItem(KEY, input.checked ? '1' : '0'); } catch (e) { /* ignore */ }
      apply(input.checked);
    });
  }

  if (typeof document !== 'undefined') {
    document.addEventListener('DOMContentLoaded', function () {
      setupTheme();
      setupModHints();
      setupDiagrams();
      if (document.body.getAttribute('data-page') === 'project') initProjectPage();
      else initDocumentPage();
    });
  }
})();
