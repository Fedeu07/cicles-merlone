import { describe, expect, it } from 'vitest';
import { buscar, compactar, indexar, normalizar, palabras, resaltar } from './busqueda';
import type { Producto } from './tipos';

const p = (nombre: string, extra: Partial<Producto> = {}): Producto => ({
  nombre,
  estado: 'disponible',
  precios: [100, 200],
  ...extra,
});

const productos: Producto[] = [
  p('Cubierta 29x2.20 con alambre', { categoria: 'CUBIERTAS', codigo: '221001' }),
  p('Cámara 29x2.10 válvula americana 48mm', { categoria: 'CÁMARAS', codigo: '102001' }),
  p('Cámara 26x1.95 válvula auto', { categoria: 'CÁMARAS', codigo: '102002' }),
  p('PIÑON 18 DIENTES', { categoria: 'PIÑONES' }),
  p('Pastillas de freno a disco', { categoria: 'FRENOS', rubro: 'REPUESTOS', codigo: '217001' }),
  p('Inflador de taller', { categoria: 'INFLADORES' }),
  p('Ojo de gato trasero', { categoria: 'ACCESORIOS' }),
];
const indice = indexar(productos);
const nombres = (consulta: string) => buscar(indice, consulta).map((x) => x.nombre);

describe('normalizar', () => {
  it('quita tildes y pasa a minúsculas', () => {
    expect(normalizar('Cámara VÁLVULA Piñón')).toBe('camara valvula pinon');
  });
  it('compacta y separa palabras', () => {
    expect(compactar('29x2.10')).toBe('29x210');
    expect(palabras('  Cámara   29 ')).toEqual(['camara', '29']);
  });
});

describe('buscar', () => {
  it('sin búsqueda devuelve todo en el orden original', () => {
    expect(nombres('')).toHaveLength(productos.length);
    expect(nombres('   ')[0]).toBe(productos[0].nombre);
  });

  it('ignora tildes y mayúsculas', () => {
    expect(nombres('camara')).toEqual([productos[1].nombre, productos[2].nombre]);
    expect(nombres('CÁMARA')).toEqual(nombres('camara'));
    expect(nombres('valvula')).toHaveLength(2);
    expect(nombres('pinon')).toEqual(['PIÑON 18 DIENTES']);
  });

  it('acepta las palabras en cualquier orden y exige todas', () => {
    expect(nombres('29 camara')).toEqual([productos[1].nombre]);
    expect(nombres('valvula 29 camara')).toEqual([productos[1].nombre]);
    expect(nombres('camara 27')).toEqual([]);
  });

  it('encuentra medidas con o sin puntuación', () => {
    expect(nombres('2.20')).toEqual([productos[0].nombre]);
    expect(nombres('29x2.10')).toEqual([productos[1].nombre]);
    expect(nombres('29x210')).toEqual([productos[1].nombre]);
  });

  it('busca también por categoría, rubro y código', () => {
    expect(nombres('frenos')).toEqual([productos[4].nombre]);
    expect(nombres('repuestos')).toEqual([productos[4].nombre]);
    expect(nombres('102002')).toEqual([productos[2].nombre]);
    expect(nombres('1020')).toEqual([productos[1].nombre, productos[2].nombre]);
  });

  it('el código solo coincide desde el principio', () => {
    // "29" está dentro del código 238029, pero no tiene que encontrarlo.
    const lista = [p('Cámara 26', { codigo: '238029' }), p('Cámara 29', { codigo: '238030' })];
    expect(buscar(indexar(lista), 'camara 29').map((x) => x.nombre)).toEqual(['Cámara 29']);
    expect(buscar(indexar(lista), '02').map((x) => x.nombre)).toEqual([]);
  });

  it('prioriza coincidencias en el nombre y al principio', () => {
    const lista = [p('Soporte para cámara'), p('Cámara 20'), p('Cámaras varias', { categoria: 'X' })];
    const r = buscar(indexar(lista), 'camara').map((x) => x.nombre);
    expect(r[0]).toBe('Cámara 20');
    expect(r[1]).toBe('Cámaras varias');
    expect(r[2]).toBe('Soporte para cámara');
  });

  it('el código exacto va primero', () => {
    const lista = [p('Producto 217001 parecido'), p('Otro', { codigo: '217001' })];
    expect(buscar(indexar(lista), '217001')[0].nombre).toBe('Otro');
  });

  it('no se rompe con caracteres especiales', () => {
    expect(() => nombres('(29) [x] *+?')).not.toThrow();
  });
});

describe('resaltar', () => {
  const marcado = (nombre: string, consulta: string) =>
    resaltar(nombre, consulta)
      .filter((t) => t.marcado)
      .map((t) => t.texto);

  it('marca las coincidencias respetando el texto original', () => {
    expect(marcado('Cámara 29x2.10 válvula', 'camara valvula')).toEqual(['Cámara', 'válvula']);
    expect(marcado('PIÑON 18', 'pinon')).toEqual(['PIÑON']);
  });

  it('reconstruye el texto completo', () => {
    const nombre = 'Cámara 29x2.10 válvula americana';
    expect(
      resaltar(nombre, 'ame 29')
        .map((t) => t.texto)
        .join(''),
    ).toBe(nombre);
  });

  it('sin búsqueda no marca nada', () => {
    expect(resaltar('Cámara', '')).toEqual([{ texto: 'Cámara', marcado: false }]);
  });

  it('marca todas las apariciones', () => {
    expect(marcado('aa ba aa', 'aa')).toEqual(['aa', 'aa']);
  });
});
