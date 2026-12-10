import { svelte } from '@sveltejs/vite-plugin-svelte';
import { defineConfig } from 'vitest/config';

export default defineConfig({
  plugins: [svelte()],
  build: {
    // La interfaz compilada se incluye dentro del ejecutable de Go.
    outDir: '../internal/web/dist',
    emptyOutDir: false, // lo limpia scripts/limpiar-dist.mjs (conserva .gitkeep)
    target: 'es2020',
  },
  server: {
    // En desarrollo, la API la atiende el programa en Go.
    proxy: { '/api': 'http://127.0.0.1:8423' },
  },
  test: {
    include: ['src/**/*.test.ts'],
  },
});
