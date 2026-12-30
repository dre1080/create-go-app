// @ts-check
import { defineConfig } from 'eslint/config';
import js from '@eslint/js';
import globals from 'globals';
import stylistic from '@stylistic/eslint-plugin';
import eslintConfigPrettier from 'eslint-config-prettier';
import html from '@html-eslint/eslint-plugin';
import templ from 'eslint-plugin-templ';
import betterTailwindcss from 'eslint-plugin-better-tailwindcss';

const tailwindSettings = {
  entryPoint: './assets/css/input.css',
  rootFontSize: 16,
  detectComponentClasses: true,
};

const tailwindRules = {
  'better-tailwindcss/enforce-canonical-classes': 'error',
  'better-tailwindcss/no-deprecated-classes': 'error',
  'better-tailwindcss/no-conflicting-classes': 'error',
  'better-tailwindcss/no-duplicate-classes': 'warn',
  'better-tailwindcss/no-unnecessary-whitespace': 'warn',
  'better-tailwindcss/enforce-consistent-class-order': 'warn',
  'better-tailwindcss/enforce-consistent-line-wrapping': 'off',
  'better-tailwindcss/no-unknown-classes': 'off',
};

export default defineConfig([
  {
    ignores: [
      'eslint.config.mjs',
      'node_modules/**',
      'vendor/**',
      'static/**',
      'tmp/**',
      'bin/**',
      '**/*_templ.go',
    ],
  },
  {
    files: ['assets/js/**/*.{js,mjs,cjs}'],
    plugins: {
      'better-tailwindcss': betterTailwindcss,
    },
    extends: [
      js.configs.recommended,
      stylistic.configs.customize({
        indent: 2,
        quotes: 'single',
        semi: true,
        jsx: false,
      }),
      eslintConfigPrettier,
    ],
    languageOptions: {
      ecmaVersion: 'latest',
      sourceType: 'module',
      globals: {
        ...globals.browser,
        ...globals.node,
      },
    },
    settings: {
      'better-tailwindcss': {
        ...tailwindSettings,
        selectors: {
          extends: [
            {
              kind: 'callee',
              path: '^.*\\.classList\\.(add|remove|toggle|contains)$',
            },
          ],
        },
      },
    },
    rules: {
      'no-console': 'warn',
      'no-underscore-dangle': 'off',
      'no-param-reassign': ['error', { props: false }],
      'no-unused-vars': [
        'error',
        {
          argsIgnorePattern: '^_',
          varsIgnorePattern: '^_',
          caughtErrorsIgnorePattern: '^_',
        },
      ],
      ...tailwindRules,
    },
  },
  {
    files: ['assets/js/**/*.test.js'],
    rules: {
      'no-console': 'off',
    },
  },
  {
    files: ['ui/**/*.templ'],
    plugins: {
      html,
      templ,
      'better-tailwindcss': betterTailwindcss,
    },
    extends: ['html/recommended', 'templ/recommended'],
    language: 'templ/templ',
    settings: {
      'better-tailwindcss': tailwindSettings,
    },
    rules: {
      ...tailwindRules,
      'html/indent': 'off',
      'html/attrs-newline': 'off',
      'html/element-newline': 'off',
      'html/require-closing-tags': 'off',
      'html/require-li-container': 'off',
      'html/require-title': 'off',
      'html/use-baseline': 'off',
      'html/no-duplicate-id': 'off',
      'html/no-multiple-h1': 'off',
    },
  },
]);
