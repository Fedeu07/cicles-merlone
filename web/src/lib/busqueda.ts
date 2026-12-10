// Búsqueda de productos: sin importar tildes ni mayúsculas, con las palabras
// en cualquier orden. Se hace en el navegador porque es instantánea (unos
// pocos miles de productos).

import type { Producto } from './tipos';

/** Pasa a minúsculas y quita tildes: "Cámara  ÑANDÚ" → "camara  nandu". */
export function normalizar(s: string): string {
  return s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase();
}

/** Quita todo lo que no sea letra o número: "29x2.10" → "29x210". */
export function compactar(s: string): string {
  return s.replace(/[^\p{L}\p{N}]/gu, '');
}

/** Separa la búsqueda en palabras normalizadas. */
export function palabras(consulta: string): string[] {
  return normalizar(consulta).split(/\s+/).filter(Boolean);
}

export interface Indexado {
  producto: Producto;
  posicion: number;
  nombre: string; // normalizado
  nombreCompacto: string;
  extra: string; // categoría y rubro normalizados
  extraCompacto: string;
  codigo: string;
}

/** Prepara los productos para buscar rápido (se hace una vez por lista). */
export function indexar(productos: Producto[]): Indexado[] {
  return productos.map((producto, posicion) => {
    const nombre = normalizar(producto.nombre);
    const extra = normalizar([producto.categoria, producto.rubro].filter(Boolean).join(' '));
    return {
      producto,
      posicion,
      nombre,
      nombreCompacto: compactar(nombre),
      extra,
      extraCompacto: compactar(extra),
      codigo: producto.codigo ?? '',
    };
  });
}

const reInicioPalabra = (p: string) => new RegExp(`(^|[^\\p{L}\\p{N}])${escapar(p)}`, 'u');

function escapar(s: string): string {
  return s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

/**
 * Devuelve los productos que contienen todas las palabras (en el nombre o la
 * categoría, o el comienzo del código), ordenados por relevancia y, a igual relevancia, en
 * el orden de la lista original.
 */
export function buscar(indice: Indexado[], consulta: string): Producto[] {
  const ps = palabras(consulta);
  if (ps.length === 0) return indice.map((i) => i.producto);

  const compactas = ps.map(compactar);
  const inicios = ps.map(reInicioPalabra);
  const encontrados: { i: Indexado; puntos: number }[] = [];

  for (const i of indice) {
    let puntos = 0;
    let todas = true;
    for (let k = 0; k < ps.length; k++) {
      const p = ps[k];
      const c = compactas[k];
      if (i.nombre.includes(p)) {
        puntos += inicios[k].test(i.nombre) ? 3 : 2;
      } else if (c && i.nombreCompacto.includes(c)) {
        puntos += 2;
      } else if (i.extra.includes(p) || (c && i.extraCompacto.includes(c))) {
        puntos += 1;
      } else if (p.length >= 3 && i.codigo.startsWith(p)) {
        // El código solo coincide desde el principio: "29" no tiene que encontrar el código 238029.
        puntos += 1;
      } else {
        todas = false;
        break;
      }
    }
    if (!todas) continue;
    if (i.nombre.startsWith(ps[0])) puntos += 5;
    if (i.producto.codigo && i.producto.codigo === consulta.trim()) puntos += 20;
    encontrados.push({ i, puntos });
  }

  encontrados.sort((a, b) => b.puntos - a.puntos || a.i.posicion - b.i.posicion);
  return encontrados.map((e) => e.i.producto);
}

export interface Tramo {
  texto: string;
  marcado: boolean;
}

/**
 * Divide el nombre en tramos marcando las partes que coinciden con la
 * búsqueda, respetando el texto original (con tildes y mayúsculas).
 */
export function resaltar(nombre: string, consulta: string): Tramo[] {
  const ps = palabras(consulta);
  if (ps.length === 0 || !nombre) return [{ texto: nombre, marcado: false }];

  // Texto normalizado y, para cada carácter normalizado, su posición en el original.
  const caracteres = Array.from(nombre);
  let normal = '';
  const origen: number[] = [];
  let pos = 0;
  for (const ch of caracteres) {
    const n = normalizar(ch);
    for (let k = 0; k < n.length; k++) origen.push(pos);
    normal += n;
    pos += ch.length;
  }

  const marcas = new Array<boolean>(nombre.length).fill(false);
  for (const p of ps) {
    let desde = 0;
    for (;;) {
      const i = normal.indexOf(p, desde);
      if (i < 0) break;
      const inicio = origen[i];
      const ultimo = origen[i + p.length - 1];
      const fin = ultimo + (nombre.codePointAt(ultimo)! > 0xffff ? 2 : 1);
      for (let k = inicio; k < fin; k++) marcas[k] = true;
      desde = i + p.length;
    }
  }

  const tramos: Tramo[] = [];
  for (let k = 0; k < nombre.length; k++) {
    const ultimo = tramos[tramos.length - 1];
    if (ultimo && ultimo.marcado === marcas[k]) ultimo.texto += nombre[k];
    else tramos.push({ texto: nombre[k], marcado: marcas[k] });
  }
  return tramos;
}
