import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

export default defineConfig({
  plugins: [svelte()],
  server: {
    port: 5173,
    proxy: {
      '/users': 'http://localhost:8080',
      '/conversations': 'http://localhost:8080',
      '/groups': 'http://localhost:8080',
      '/messages': 'http://localhost:8080',
      '/ws': { target: 'http://localhost:8080', ws: true }
    }
  }
});
