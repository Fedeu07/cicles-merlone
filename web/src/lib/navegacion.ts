// Recorrer los resultados con el teclado, como "Buscar siguiente" de Excel:
// cada Enter pasa al siguiente y, al llegar al final, vuelve al principio.

/**
 * Devuelve la nueva posición seleccionada.
 * @param actual posición actual (-1 = ninguna)
 * @param total cantidad de resultados
 * @param paso 1 = siguiente (Enter, ↓); -1 = anterior (Shift+Enter, ↑)
 */
export function moverSeleccion(actual: number, total: number, paso: 1 | -1): number {
  if (total <= 0) return -1;
  if (actual < 0 || actual >= total) return paso > 0 ? 0 : total - 1;
  return (actual + paso + total) % total;
}

/** Qué paso corresponde a una tecla en el buscador (0 = ninguna). */
export function pasoDeTecla(e: Pick<KeyboardEvent, 'key' | 'shiftKey'>): 1 | -1 | 0 {
  if (e.key === 'Enter') return e.shiftKey ? -1 : 1;
  if (e.key === 'ArrowDown') return 1;
  if (e.key === 'ArrowUp') return -1;
  return 0;
}
