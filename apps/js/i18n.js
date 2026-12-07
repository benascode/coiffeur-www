/**
 * SCHNITT & SEELE – translations at runtime.
 *
 * The build (sitectl build) writes one page per language (/, /en/, /fr/,
 * /it/) with all texts already in the HTML. This script only
 *  - gives main.js the texts it needs at runtime (form messages), read
 *    from the JSON block the build embeds as <script id="i18n-data">,
 *  - remembers the language a visitor picked and opens that language when
 *    they come back to the start page.
 * The texts themselves live in i18n/<lang>.json.
 */

/* exported i18n */
const i18n = (() => {
  'use strict';

  // Only an explicit pick in the switcher is stored. A new key, because the
  // old 'ss_lang' also held languages guessed from the browser.
  const STORAGE_KEY = 'ss_lang_picked';
  const lang = document.documentElement.lang || 'de';

  let dict = {};
  try {
    dict = JSON.parse(document.getElementById('i18n-data')?.textContent || '{}');
  } catch { /* no texts: t() returns the key */ }

  // localStorage throws in some private modes (e.g. iOS Safari).
  function storageSave(value) {
    try { localStorage.setItem(STORAGE_KEY, value); } catch { /* not stored */ }
  }
  function storageLoad() {
    try { return localStorage.getItem(STORAGE_KEY); } catch { return null; }
  }

  function t(key, vars = {}) {
    let text = dict[key] ?? key;
    Object.entries(vars).forEach(([k, v]) => {
      text = text.replaceAll(`{${k}}`, v);
    });
    return text;
  }

  function getLanguage() {
    return lang;
  }

  // A visitor who picked another language earlier gets it again on the
  // default page (only there, so shared /en/ links stay English).
  const xDefault = document.querySelector('link[rel="alternate"][hreflang="x-default"]');
  const stored = storageLoad();
  // Paths only: the links are absolute URLs of the live site.
  const path = location.pathname.replace(/index\.html$/, '');
  if (stored && stored !== lang && xDefault && new URL(xDefault.href).pathname === path) {
    const alt = document.querySelector(`link[rel="alternate"][hreflang="${CSS.escape(stored)}"]`);
    if (alt) location.replace(new URL(alt.href).pathname + location.search + location.hash);
  }

  document.addEventListener('click', (e) => {
    const link = e.target.closest('.lang-btn[data-lang]');
    if (link) storageSave(link.dataset.lang);
  });

  return { getLanguage, t };
})();
