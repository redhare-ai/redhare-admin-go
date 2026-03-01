import type { Linter } from 'eslint';

import perfectionistPlugin from 'eslint-plugin-perfectionist';

export async function perfectionist(): Promise<Linter.Config[]> {
  const rules = Object.fromEntries(
    Object.keys(perfectionistPlugin.rules ?? {}).map((ruleName) => [
      `perfectionist/${ruleName}`,
      'off',
    ]),
  );

  return [
    {
      plugins: {
        perfectionist: perfectionistPlugin,
      },
      rules: {
        ...rules,
      },
    },
  ];
}
