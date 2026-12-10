import { expect, test } from '@playwright/test';

// El programa de las pruebas es la versión v0.0.1 y busca versiones en un
// GitHub falso (e2e/github-falso.mjs) que publica la v9.9.9 con una
// verificación que no coincide.

test('busca actualizaciones y muestra la versión nueva con sus novedades', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('button', { name: 'Configuración' }).click();
  const panel = page.getByRole('dialog', { name: 'Configuración' });
  await expect(panel.getByTestId('version-actual')).toHaveText('v0.0.1');

  await panel.getByRole('button', { name: 'Buscar actualizaciones' }).click();
  const nueva = panel.getByTestId('actualizacion-nueva');
  await expect(nueva).toContainText('Hay una versión nueva: v9.9.9');
  await expect(nueva).toContainText('Publicada el 10/12/2026');
  const notas = panel.getByTestId('notas-actualizacion');
  await expect(notas.getByRole('heading', { name: 'Agregado' })).toBeVisible();
  await expect(notas).toContainText('Botón para buscar actualizaciones, con las novedades de cada versión.');
});

test('si la descarga llega dañada, avisa y el programa sigue igual', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('button', { name: 'Configuración' }).click();
  const panel = page.getByRole('dialog', { name: 'Configuración' });
  await panel.getByRole('button', { name: 'Buscar actualizaciones' }).click();
  await panel.getByRole('button', { name: 'Actualizar ahora' }).click();

  await expect(page.getByText(/La descarga llegó dañada/)).toBeVisible();
  await expect(page.getByTestId('actualizando')).toBeHidden();
  // Sigue funcionando la misma versión.
  const salud = await (await page.request.get('/api/salud')).json();
  expect(salud.version).toBe('v0.0.1');
  await expect(page.getByRole('searchbox', { name: 'Buscar productos' })).toBeVisible();
});

test('después de actualizar avisa que terminó', async ({ page }) => {
  await page.goto('/');
  await page.evaluate(() => sessionStorage.setItem('cicles-merlone:actualizado', 'v9.9.9'));
  await page.reload();
  await expect(page.getByText('Listo: el programa se actualizó a la versión v9.9.9')).toBeVisible();
  // El aviso sale una sola vez.
  await page.reload();
  await expect(page.getByText('Listo: el programa se actualizó')).toBeHidden();
});
