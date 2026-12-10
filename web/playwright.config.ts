import { defineConfig, devices } from '@playwright/test';

// Pruebas de punta a punta: usan el ejecutable real (compilado por `make e2e`
// en e2e/.servidor, como versión v0.0.1) con una carpeta de datos vacía en
// cada corrida. Las versiones nuevas las publica un GitHub falso.
const PUERTO = 8497;
const PUERTO_GITHUB = 8498;

export default defineConfig({
  testDir: './e2e',
  fullyParallel: false,
  workers: 1,
  forbidOnly: !!process.env.CI,
  reporter: process.env.CI ? 'github' : 'list',
  use: {
    baseURL: `http://127.0.0.1:${PUERTO}`,
    locale: 'es-AR',
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  projects: [
    {
      name: 'chrome',
      use: { ...devices['Desktop Chrome'], viewport: { width: 1366, height: 768 } },
    },
  ],
  webServer: [
    {
      command: `node e2e/github-falso.mjs ${PUERTO_GITHUB}`,
      url: `http://127.0.0.1:${PUERTO_GITHUB}/salud`,
      reuseExistingServer: false,
    },
    {
      command:
        `rm -rf e2e/.servidor/datos && ./e2e/.servidor/cicles-merlone --sin-navegador --puerto ${PUERTO}` +
        ` --datos e2e/.servidor/datos --fuente-versiones http://127.0.0.1:${PUERTO_GITHUB}/repos/x/y`,
      url: `http://127.0.0.1:${PUERTO}/api/salud`,
      reuseExistingServer: false,
      timeout: 30_000,
    },
  ],
});
