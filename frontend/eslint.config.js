import js from '@eslint/js';
import globals from 'globals';
import react from 'eslint-plugin-react';
import reactHooks from 'eslint-plugin-react-hooks';
import reactRefresh from 'eslint-plugin-react-refresh';

export default [
  { ignores: ['dist/**', 'node_modules/**'] },
  {
    files: ['**/*.{js,jsx}'],
    languageOptions: {
      ecmaVersion: 'latest',
      sourceType: 'module',
      globals: { ...globals.browser, ...globals.node },
      parserOptions: {
        ecmaFeatures: { jsx: true },
        jsxPragma: null,
      },
    },
    settings: { react: { version: '18.3' } },
    plugins: {
      react,
      'react-hooks': reactHooks,
      'react-refresh': reactRefresh,
    },
    rules: {
      ...js.configs.recommended.rules,
      ...react.configs.recommended.rules,
      ...reactHooks.configs.recommended.rules,

      // We're on the new JSX transform — no React import needed.
      'react/react-in-jsx-scope': 'off',
      'react/jsx-uses-react': 'off',
      // Project-wide style: PropTypes are not used.
      'react/prop-types': 'off',
      // We have no .ts files; off avoids spurious warnings.
      'react/display-name': 'off',
      // Allow `<>` and `>` in JSX text — too noisy otherwise.
      'react/no-unescaped-entities': 'off',

      // HMR-friendliness: warn (not error) when a file exports more
      // than just components, since some of our context modules
      // legitimately export hooks alongside providers.
      'react-refresh/only-export-components': ['warn', { allowConstantExport: true }],

      // Hygiene rules with sensible exceptions for our coding style.
      'no-unused-vars': [
        'error',
        {
          argsIgnorePattern: '^_',
          varsIgnorePattern: '^_',
          caughtErrorsIgnorePattern: '^_',
        },
      ],
      'no-empty': ['error', { allowEmptyCatch: true }],
    },
  },
  {
    // Context modules deliberately co-locate Provider + useFoo() hook.
    // Splitting them is a big refactor for an HMR-only DX win, so we
    // disable the react-refresh check here.
    files: ['src/context/**/*.{js,jsx}'],
    rules: { 'react-refresh/only-export-components': 'off' },
  },
];
