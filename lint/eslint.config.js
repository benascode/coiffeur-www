import js from '@eslint/js';
import globals from 'globals';

// Lints the website scripts in apps/. Paths are relative to the repository
// root: run via `npm run lint:js` (which calls ESLint from there).
export default [
  js.configs.recommended,
  {
    files: ['apps/js/**/*.js'],
    ignores: ['apps/js/i18n.js'],
    languageOptions: {
      ecmaVersion: 2022,
      sourceType: 'script',
      globals: { ...globals.browser, i18n: 'readonly' },
    },
  },
  {
    // i18n.js defines the i18n module itself.
    files: ['apps/js/i18n.js'],
    languageOptions: { ecmaVersion: 2022, sourceType: 'script', globals: { ...globals.browser } },
  },
];
