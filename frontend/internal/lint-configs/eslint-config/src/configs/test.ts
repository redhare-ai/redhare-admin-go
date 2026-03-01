import type { Linter } from 'eslint';

import { interopDefault } from '../util';

export async function test(): Promise<Linter.Config[]> {
  let pluginTest: any | null = null;
  try {
    pluginTest = await interopDefault(import('eslint-plugin-vitest'));
  } catch {
    pluginTest = null;
  }
  const pluginNoOnlyTests =
    // @ts-expect-error - no types
    await interopDefault(import('eslint-plugin-no-only-tests'));

  const baseTestRules: Record<string, Linter.RuleEntry> = {
    'no-console': 'off',
    'node/prefer-global/process': 'off',
    'test/no-only-tests': 'error',
  };
  const vitestRules: Record<string, Linter.RuleEntry> = pluginTest
    ? {
        'test/consistent-test-it': [
          'error',
          { fn: 'it', withinDescribe: 'it' },
        ],
        'test/no-identical-title': 'error',
        'test/no-import-node-test': 'error',
        'test/prefer-hooks-in-order': 'error',
        'test/prefer-lowercase-title': 'error',
      }
    : {};

  return [
    {
      files: [
        `**/__tests__/**/*.?([cm])[jt]s?(x)`,
        `**/*.spec.?([cm])[jt]s?(x)`,
        `**/*.test.?([cm])[jt]s?(x)`,
        `**/*.bench.?([cm])[jt]s?(x)`,
        `**/*.benchmark.?([cm])[jt]s?(x)`,
      ],
      plugins: {
        test: {
          ...(pluginTest ?? {}),
          rules: {
            ...(pluginTest?.rules ?? {}),
            ...pluginNoOnlyTests.rules,
          },
        },
      },
      rules: {
        ...baseTestRules,
        ...vitestRules,
      },
    },
  ];
}
