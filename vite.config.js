import { defineConfig } from 'vite';
import vue from '@vitejs/plugin-vue';
import tailwind from '@tailwindcss/vite';
import pkg from './package.json';

const version = process.env.VITE_LOCALWEBS_VERSION || pkg.version;

export default defineConfig({
  plugins: [vue(), tailwind()],
  define: {
    'import.meta.env.VITE_LOCALWEBS_VERSION': JSON.stringify(`v${version.replace(/^v/, '')}`)
  },
  server: {
    proxy: {
      '/api': 'http://127.0.0.1:8080',
      '/ws': { target: 'ws://127.0.0.1:8080', ws: true }
    }
  }
});
