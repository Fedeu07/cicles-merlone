import { describe, expect, it } from 'vitest';
import { bloquesDeNotas, esperarReinicio } from './actualizacion';
import type { Salud } from './tipos';

// Reloj falso: cada "dormir" avanza el tiempo sin esperar de verdad.
function reloj() {
  let t = 0;
  return { ahora: () => t, dormir: async (ms: number) => void (t += ms) };
}

function respuestas(...seq: (Salud | 'caido')[]) {
  let i = 0;
  return async () => {
    const r = seq[Math.min(i++, seq.length - 1)];
    if (r === 'caido') throw new Error('sin conexión');
    return r;
  };
}

const salud = (version: string, instancia: string): Salud => ({ app: 'cicles-merlone', version, instancia });

describe('esperarReinicio', () => {
  it('detecta que arrancó la versión nueva', async () => {
    const r = await esperarReinicio({
      instanciaAnterior: 'a',
      versionNueva: 'v1.0.1',
      consultar: respuestas(salud('v1.0.0', 'a'), 'caido', 'caido', salud('v1.0.1', 'b')),
      ...reloj(),
    });
    expect(r).toEqual({ resultado: 'actualizado', version: 'v1.0.1' });
  });

  it('detecta que volvió a la versión anterior', async () => {
    const r = await esperarReinicio({
      instanciaAnterior: 'a',
      versionNueva: 'v1.0.1',
      consultar: respuestas('caido', salud('v1.0.0', 'c')),
      ...reloj(),
    });
    expect(r).toEqual({ resultado: 'revertido', version: 'v1.0.0' });
  });

  it('se rinde si el programa no vuelve', async () => {
    const r = await esperarReinicio({
      instanciaAnterior: 'a',
      versionNueva: 'v1.0.1',
      consultar: respuestas('caido'),
      limiteMs: 10_000,
      ...reloj(),
    });
    expect(r).toEqual({ resultado: 'sin_respuesta' });
  });

  it('compara versiones con o sin "v"', async () => {
    const r = await esperarReinicio({
      instanciaAnterior: 'a',
      versionNueva: '1.0.1',
      consultar: respuestas(salud('v1.0.1', 'b')),
      ...reloj(),
    });
    expect(r.resultado).toBe('actualizado');
  });
});

describe('bloquesDeNotas', () => {
  it('arma títulos e ítems, juntando las líneas que siguen', () => {
    const notas = [
      '### Agregado',
      '',
      '- Botón para **buscar** actualizaciones,',
      '  que muestra la versión nueva.',
      '- Ícono junto al reloj ([ver](https://x)).',
      '',
      '### Corregido',
      '',
      '* Un `error`.',
    ].join('\n');
    expect(bloquesDeNotas(notas)).toEqual([
      { tipo: 'titulo', texto: 'Agregado' },
      { tipo: 'item', texto: 'Botón para buscar actualizaciones, que muestra la versión nueva.' },
      { tipo: 'item', texto: 'Ícono junto al reloj (ver).' },
      { tipo: 'titulo', texto: 'Corregido' },
      { tipo: 'item', texto: 'Un error.' },
    ]);
  });

  it('acepta párrafos sueltos y finales de línea de Windows', () => {
    expect(bloquesDeNotas('Primera versión\r\nde prueba.\r\n\r\nOtra.')).toEqual([
      { tipo: 'texto', texto: 'Primera versión de prueba.' },
      { tipo: 'texto', texto: 'Otra.' },
    ]);
  });

  it('sin notas no hay bloques', () => {
    expect(bloquesDeNotas('')).toEqual([]);
  });
});
