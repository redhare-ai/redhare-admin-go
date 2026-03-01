import type { Linter } from 'eslint';

import { interopDefault } from '../util';

export async function comments(): Promise<Linter.Config[]> {
  const eslintModule = await import('eslint');
  const eslintVersion = eslintModule.ESLint?.version ?? '0.0.0';
  const eslintMajor = Number.parseInt(eslintVersion.split('.')[0] ?? '0', 10);

  // eslint-plugin-eslint-comments@3.x is not compatible with ESLint 10.
  if (eslintMajor >= 10) {
    return [];
  }

  const [pluginComments] = await Promise.all([
    // @ts-expect-error - no types
    interopDefault(import('eslint-plugin-eslint-comments')),
  ] as const);

  return [
    {
      plugins: {
        'eslint-comments': pluginComments,
      },
      rules: {
        'eslint-comments/no-aggregating-enable': 'error',
        'eslint-comments/no-duplicate-disable': 'error',
        'eslint-comments/no-unlimited-disable': 'error',
        'eslint-comments/no-unused-enable': 'error',
      },
    },
  ];
}
