// @ts-check

import { defineConfig } from '@vben/eslint-config';

export default defineConfig([
  {
    ignores: [
      'apps/admin/public/static/UEditorPlus/**',
      'apps/admin/src/generated/**',
      'playwright-report/**',
      'test-results/**',
    ],
  },
]);
