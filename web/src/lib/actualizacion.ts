// Lógica de la actualización del programa desde la interfaz.

import type { Salud } from './tipos';

/** Se guarda al terminar de actualizar, para avisar después de recargar. */
export const CLAVE_ACTUALIZADO = 'cicles-merlone:actualizado';

export type ResultadoReinicio =
  | { resultado: 'actualizado'; version: string }
  | { resultado: 'revertido'; version: string }
  | { resultado: 'sin_respuesta' };

export interface OpcionesReinicio {
  instanciaAnterior: string; // la de /api/salud antes de actualizar
  versionNueva: string;
  consultar: () => Promise<Salud>; // api.salud
  intervaloMs?: number;
  limiteMs?: number;
  dormir?: (ms: number) => Promise<void>;
  ahora?: () => number;
}

/**
 * Espera a que el programa vuelva a arrancar después de pedir la
 * actualización. Se sabe que arrancó otro porque cambia la «instancia»: si
 * responde con la versión nueva, salió bien; si responde con otra (la
 * anterior), la nueva no funcionó y el programa volvió solo a la anterior.
 */
export async function esperarReinicio(o: OpcionesReinicio): Promise<ResultadoReinicio> {
  const intervalo = o.intervaloMs ?? 1000;
  const limite = o.limiteMs ?? 4 * 60_000;
  const dormir = o.dormir ?? ((ms: number) => new Promise<void>((r) => setTimeout(r, ms)));
  const ahora = o.ahora ?? Date.now;
  const fin = ahora() + limite;
  while (ahora() < fin) {
    try {
      const s = await o.consultar();
      if (s.instancia && s.instancia !== o.instanciaAnterior) {
        return mismaVersion(s.version, o.versionNueva)
          ? { resultado: 'actualizado', version: s.version }
          : { resultado: 'revertido', version: s.version };
      }
    } catch {
      // Mientras se reinicia no responde: es lo esperado.
    }
    await dormir(intervalo);
  }
  return { resultado: 'sin_respuesta' };
}

function mismaVersion(a: string, b: string): boolean {
  return a.replace(/^v/, '') === b.replace(/^v/, '');
}

export type BloqueNotas = { tipo: 'titulo' | 'item' | 'texto'; texto: string };

/**
 * Convierte las novedades de una versión (Markdown simple, sale del
 * CHANGELOG) en bloques para mostrar: títulos («### Agregado»), ítems
 * («- algo», que pueden seguir en la línea de abajo) y párrafos.
 */
export function bloquesDeNotas(notas: string): BloqueNotas[] {
  const bloques: BloqueNotas[] = [];
  let anterior: BloqueNotas | null = null;
  for (const cruda of notas.replace(/\r/g, '').split('\n')) {
    const linea = cruda.trim();
    if (linea === '') {
      anterior = null;
      continue;
    }
    const titulo = /^#{1,6}\s+(.*)$/.exec(linea);
    const item = /^[-*]\s+(.*)$/.exec(linea);
    if (titulo) {
      bloques.push({ tipo: 'titulo', texto: sinMarcas(titulo[1]) });
      anterior = null;
    } else if (item) {
      anterior = { tipo: 'item', texto: sinMarcas(item[1]) };
      bloques.push(anterior);
    } else if (anterior && /^\s/.test(cruda)) {
      anterior.texto += ' ' + sinMarcas(linea);
    } else if (anterior?.tipo === 'texto') {
      anterior.texto += ' ' + sinMarcas(linea);
    } else {
      anterior = { tipo: 'texto', texto: sinMarcas(linea) };
      bloques.push(anterior);
    }
  }
  return bloques;
}

// Saca negritas, código y enlaces de Markdown (se muestra como texto común).
function sinMarcas(s: string): string {
  return s
    .replace(/\[([^\]]+)\]\([^)]*\)/g, '$1')
    .replace(/\*\*([^*]+)\*\*/g, '$1')
    .replace(/`([^`]+)`/g, '$1');
}
