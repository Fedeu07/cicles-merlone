import { expect, test, type Page } from '@playwright/test';

// Recorre el uso real del programa, en orden: cada prueba parte del estado
// que dejó la anterior (por eso corren en serie).
test.describe.configure({ mode: 'serial' });

const LISTAS = '../testdata/listas/';
const CLIDES_OCT = LISTAS + 'LISTA DISTRIBUIDORES CLIDES 05 DE OCTUBRE DE 2026.xlsx';
const CLIDES_NOV = LISTAS + 'LISTA DISTRIBUIDORES CLIDES 02 DE NOVIEMBRE DE 2026.xlsx';
const DANIEL = LISTAS + 'DANIEL MOLINA 2026-11.xlsx';

let page: Page;

test.beforeAll(async ({ browser }) => {
  const contexto = await browser.newContext({ permissions: ['clipboard-read', 'clipboard-write'] });
  page = await contexto.newPage();
  await page.goto('/');
});

const buscador = () => page.getByRole('searchbox', { name: 'Buscar productos' });
const filas = () => page.locator('.tabla .fila:not(.cabecera)');
const pestana = (nombre: string) => page.getByRole('tab', { name: new RegExp(`^${nombre}`) });

async function elegirArchivo(ruta: string) {
  await page.getByTestId('elegir-archivo').setInputFiles(ruta);
}

test('sin listas cargadas muestra cómo empezar', async () => {
  await expect(page.getByRole('heading', { name: 'Todavía no hay una lista de Clides' })).toBeVisible();
  await pestana('Daniel').click();
  await expect(page.getByRole('heading', { name: 'Todavía no hay una lista de Daniel' })).toBeVisible();
  await pestana('Clides').click();
});

test('carga la primera lista de Clides', async () => {
  await page.getByRole('button', { name: 'Cargar lista', exact: true }).click();
  const dialogo = page.getByRole('dialog', { name: 'Cargar lista de Clides' });
  await expect(dialogo).toBeVisible();
  await elegirArchivo(CLIDES_OCT);

  await expect(dialogo.getByText('Lista del 05/10/2026')).toBeVisible();
  await expect(dialogo.getByText('11 con precio · 1 sin stock')).toBeVisible();
  await expect(dialogo.getByText('Es la primera lista de Clides que se carga.')).toBeVisible();
  await dialogo.getByRole('button', { name: 'Cargar lista' }).click();

  await expect(dialogo).toBeHidden();
  await expect(page.getByText('Lista de Clides actualizada: 12 productos')).toBeVisible();
  await expect(page.getByText('Lista del 05/10/2026')).toBeVisible();
  await expect(filas()).toHaveCount(12);
});

test('busca sin importar tildes, mayúsculas ni orden de las palabras', async () => {
  await buscador().fill('VALVULA camara 29');
  await expect(page.getByTestId('cantidad-resultados')).toHaveText('1 resultado');
  const fila = filas().first();
  await expect(fila).toContainText('Cámara 29x2.10 válvula americana 48mm EN CAJA');
  // 4500 + 40 % = 6300; 4500 + 50 % = 6750 → 6800 (centena hacia arriba).
  await expect(fila.getByRole('button', { name: /6\.300/ })).toBeVisible();
  await expect(fila.getByRole('button', { name: /6\.800/ })).toBeVisible();
  // El costo está oculto por defecto.
  await expect(page.getByRole('columnheader', { name: 'Costo' })).toHaveCount(0);
});

test('marca los productos sin stock', async () => {
  await buscador().fill('20x1.75');
  await expect(filas().first().getByText('Sin stock')).toBeVisible();
});

test('Esc borra la búsqueda y escribir en cualquier lado busca', async () => {
  await page.keyboard.press('Escape');
  await expect(buscador()).toHaveValue('');
  await expect(filas()).toHaveCount(12);
  await page.locator('.info').click(); // saca el foco del buscador
  await page.keyboard.type('cuero');
  await expect(buscador()).toBeFocused();
  await expect(buscador()).toHaveValue('cuero');
  await expect(filas()).toHaveCount(2);
});

test('Enter va bajando por los resultados, como en Excel', async () => {
  const seleccionada = page.locator('.fila.seleccionada');
  await buscador().focus();
  await expect(page.getByText('Enter para ir bajando')).toBeVisible();

  await page.keyboard.press('Enter');
  await expect(page.getByTestId('posicion-seleccion')).toContainText('1 de 2');
  await expect(seleccionada).toContainText('Cuero 28mm');

  await page.keyboard.press('Enter');
  await expect(page.getByTestId('posicion-seleccion')).toContainText('2 de 2');
  await expect(seleccionada).toContainText('Cuero 30mm');

  await page.keyboard.press('Enter'); // al final vuelve al principio
  await expect(seleccionada).toContainText('Cuero 28mm');

  await page.keyboard.press('Shift+Enter'); // hacia atrás
  await expect(seleccionada).toContainText('Cuero 30mm');
  await page.keyboard.press('ArrowUp');
  await expect(seleccionada).toContainText('Cuero 28mm');

  // Una búsqueda nueva empieza de cero; sin búsqueda recorre toda la lista y la desplaza.
  await page.keyboard.press('Escape');
  await expect(seleccionada).toHaveCount(0);
  for (let i = 0; i < 12; i++) await page.keyboard.press('Enter');
  await expect(page.getByTestId('posicion-seleccion')).toContainText('12 de 12');
  await expect(seleccionada).toBeInViewport();

  await buscador().fill('cuero');
});

test('copia un precio con un clic', async () => {
  await filas()
    .first()
    .getByRole('button', { name: /1\.900/ })
    .click();
  await expect(page.getByText('Copiado: $ 1.900')).toBeVisible();
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe('1900');
});

test('avisa si el archivo es del otro proveedor y permite cargarlo donde corresponde', async () => {
  await page.getByRole('button', { name: 'Cargar lista', exact: true }).click();
  await elegirArchivo(DANIEL);
  const dialogo = page.getByRole('dialog');
  await expect(dialogo.getByText('Este archivo parece ser una lista de Daniel, no de Clides.')).toBeVisible();
  await dialogo.getByRole('button', { name: 'Cargarla en Daniel' }).click();

  const dialogoDaniel = page.getByRole('dialog', { name: 'Cargar lista de Daniel' });
  await expect(dialogoDaniel.getByText('Lista del 23/11/2026')).toBeVisible();
  await dialogoDaniel.getByRole('button', { name: 'Cargar lista' }).click();
  await expect(page.getByText('Lista de Daniel actualizada: 12 productos')).toBeVisible();
  await expect(pestana('Daniel')).toHaveAttribute('aria-selected', 'true');
});

test('las listas no se mezclan', async () => {
  await buscador().fill('cuero');
  await expect(page.getByRole('heading', { name: 'No se encontró “cuero” en Daniel' })).toBeVisible();
  // Las pestañas muestran cuántos resultados hay en cada lista.
  await expect(pestana('Clides')).toContainText('2');
  await page.getByRole('button', { name: 'Ver 2 resultados en Clides' }).click();
  await expect(pestana('Clides')).toHaveAttribute('aria-selected', 'true');
  await expect(filas()).toHaveCount(2);
});

test('una lista nueva muestra qué cambió antes de reemplazar', async () => {
  await page.getByRole('button', { name: 'Cargar lista', exact: true }).click();
  await elegirArchivo(CLIDES_NOV);
  const dialogo = page.getByRole('dialog', { name: 'Cargar lista de Clides' });
  await expect(dialogo.getByText('Lista del 02/11/2026')).toBeVisible();
  await expect(dialogo.locator('.tarjeta.sube .numero')).toHaveText('4');
  await expect(dialogo.locator('.tarjeta.baja .numero')).toHaveText('1');
  await expect(dialogo.getByText(/Va a reemplazar la lista del 05\/10\/2026/)).toBeVisible();

  await dialogo.getByText('Subieron (4)').click();
  await expect(dialogo.getByText('+7,7 %').first()).toBeVisible(); // Cuero 28mm: 1300 → 1400

  await dialogo.getByRole('button', { name: 'Reemplazar lista' }).click();
  await expect(page.getByText('Lista del 02/11/2026')).toBeVisible();
});

test('la configuración cambia recargos, redondeo y muestra el costo', async () => {
  await page.getByRole('button', { name: 'Configuración' }).click();
  const panel = page.getByRole('dialog', { name: 'Configuración' });
  await panel.getByTestId('recargo-1').fill('10');
  await panel.getByTestId('redondeo').selectOption('1');
  await panel.getByTestId('mostrar-costo').check();
  await expect(
    panel.getByText(/Ejemplo: un costo de \$\s1\.790 queda en \$\s1\.969 y \$\s2\.685/),
  ).toBeVisible();
  await panel.getByRole('button', { name: 'Guardar cambios' }).click();
  await expect(page.getByText('Configuración guardada')).toBeVisible();
  await panel.getByRole('button', { name: 'Cerrar', exact: true }).click();

  await buscador().fill('cuero 28');
  const fila = filas().first();
  await expect(page.getByRole('columnheader', { name: 'Costo' })).toBeVisible();
  await expect(page.getByRole('columnheader', { name: '+10 %' })).toBeVisible();
  await expect(fila).toContainText('$ 1.400'); // costo
  await expect(fila.getByRole('button', { name: /1\.540/ })).toBeVisible(); // + 10 %, sin redondeo
  await expect(fila.getByRole('button', { name: /2\.100/ })).toBeVisible(); // + 50 %
});

test('se puede volver a la lista anterior', async () => {
  await page.getByRole('button', { name: 'Configuración' }).click();
  const panel = page.getByRole('dialog', { name: 'Configuración' });
  await panel.getByRole('button', { name: /Volver a la lista anterior \(del 05\/10\/2026\)/ }).click();
  await panel.getByRole('button', { name: 'Sí, volver' }).click();
  await expect(page.getByText('Se volvió a la lista anterior de Clides')).toBeVisible();
  await panel.getByRole('button', { name: 'Cerrar', exact: true }).click();
  await expect(page.getByText('Lista del 05/10/2026')).toBeVisible();
});

test('recuerda la pestaña elegida al volver a abrir', async () => {
  await pestana('Daniel').click();
  await page.reload();
  await expect(pestana('Daniel')).toHaveAttribute('aria-selected', 'true');
});
