import { defineConfig } from 'astro/config';
import vue      from '@astrojs/vue';
import tailwind from '@astrojs/tailwind';
import adapter  from './src/lib/node-adapter.ts';

export default defineConfig({
  output: 'hybrid',
  adapter,
  integrations: [
    vue(),
    tailwind({ applyBaseStyles: false }),
  ],
  vite: {
    server: {
      proxy: {
        '/api': { target: 'http://localhost:8080', changeOrigin: true },
      },
    },
  },
});
