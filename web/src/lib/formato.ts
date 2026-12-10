// Formato de importes, fechas y porcentajes en castellano (Argentina).

const numero = new Intl.NumberFormat('es-AR', { maximumFractionDigits: 2 });

const NBSP = '\u00a0'; // espacio que no se corta: "$ 1.900" nunca queda partido en dos líneas

/** 1900 → "$ 1.900"; 1300.55 → "$ 1.300,55". */
export function pesos(n: number): string {
  return `$${NBSP}${numero.format(n)}`;
}

/** 40 → "40 %"; 42.5 → "42,5 %". */
export function porcentaje(n: number): string {
  return `${numero.format(n)}${NBSP}%`;
}

/** 7.7 → "+7,7 %"; -3 → "−3 %". */
export function variacion(n: number): string {
  const signo = n > 0 ? '+' : n < 0 ? '−' : '';
  return `${signo}${numero.format(Math.abs(n))}${NBSP}%`;
}

/** "2026-10-05" → "05/10/2026". */
export function fecha(iso: string | null | undefined): string {
  if (!iso) return '';
  const [a, m, d] = iso.slice(0, 10).split('-');
  return `${d}/${m}/${a}`;
}

/** Fecha y hora local: "10/12/2026 14:30". */
export function fechaHora(rfc3339: string): string {
  const f = new Date(rfc3339);
  const dos = (n: number) => String(n).padStart(2, '0');
  return `${dos(f.getDate())}/${dos(f.getMonth() + 1)}/${f.getFullYear()} ${dos(f.getHours())}:${dos(f.getMinutes())}`;
}

/** "hoy", "ayer", "hace 3 días", "hace 2 meses". */
export function haceCuanto(rfc3339: string, ahora: Date = new Date()): string {
  const f = new Date(rfc3339);
  const inicio = (d: Date) => new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
  const dias = Math.round((inicio(ahora) - inicio(f)) / 86_400_000);
  if (dias <= 0) return 'hoy';
  if (dias === 1) return 'ayer';
  if (dias < 31) return `hace ${dias} días`;
  const meses = Math.floor(dias / 30);
  if (meses < 12) return meses === 1 ? 'hace 1 mes' : `hace ${meses} meses`;
  const anios = Math.floor(meses / 12);
  return anios === 1 ? 'hace 1 año' : `hace ${anios} años`;
}

/** 2360 → "2.360". */
export function cantidad(n: number): string {
  return numero.format(n);
}

/** Singular o plural: plural(1, 'producto', 'productos'). */
export function plural(n: number, uno: string, varios: string): string {
  return `${cantidad(n)} ${n === 1 ? uno : varios}`;
}

/**
 * Precio de venta: costo + recargo, redondeado hacia arriba al paso indicado.
 * Es el mismo cálculo que hace el programa (internal/precios); acá se usa
 * solo para el ejemplo de la pantalla de Configuración.
 */
export function precioVenta(costo: number, recargo: number, paso: number): number {
  if (costo <= 0) return 0;
  const p = Math.max(1, paso);
  // Se trabaja en centavos y puntos básicos (enteros) para evitar errores de coma flotante.
  const costoCent = Math.round(costo * 100);
  const bp = Math.round(recargo * 100);
  const numerador = costoCent * (10000 + bp);
  const denominador = 10000 * p * 100;
  return Math.ceil(numerador / denominador) * p;
}
