import { defineConfig } from '@vben/vite-config';
import type { Plugin } from 'vite';

const suppressPostcssFromWarning = (): Plugin => ({
  name: 'suppress-postcss-from-warning',
  configResolved(config) {
    const warnOnce = config.logger.warnOnce;
    config.logger.warnOnce = (msg, options) => {
      if (
        typeof msg === 'string' &&
        msg.includes('A PostCSS plugin did not pass the `from` option')
      ) {
        return;
      }
      warnOnce(msg, options);
    };
  },
});

export default defineConfig(async () => {
  return {
    application: {},
    vite: {
      plugins: [suppressPostcssFromWarning()],
      server: {
        proxy: {
          '/api': {
            changeOrigin: true,
            rewrite: (path) => path.replace(/^\/api/, ''),
            // mock代理目标地址
            target: 'http://localhost:5320/api',
            ws: true,
          },
        },
      },
    },
  };
});
