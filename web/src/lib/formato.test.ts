import { describe, expect, it } from 'vitest';
import {
  cantidad,
  fecha,
  fechaHora,
  haceCuanto,
  pesos,
  plural,
  porcentaje,
  precioVenta,
  variacion,
} from './formato';

describe('pesos', () => {
  it('usa punto de miles y coma decimal', () => {
    expect(pesos(1900)).toBe('$\u00a01.900');
    expect(pesos(1300.55)).toBe('$\u00a01.300,55');
    expect(pesos(0)).toBe('$\u00a00');
    expect(pesos(1250000)).toBe('$\u00a01.250.000');
  });
});

describe('porcentajes', () => {
  it('formatea recargos', () => {
    expect(porcentaje(40)).toBe('40\u00a0%');
    expect(porcentaje(42.5)).toBe('42,5\u00a0%');
  });
  it('formatea variaciones con signo', () => {
    expect(variacion(7.7)).toBe('+7,7\u00a0%');
    expect(variacion(-3)).toBe('−3\u00a0%');
    expect(variacion(0)).toBe('0\u00a0%');
  });
});

describe('fechas', () => {
  it('convierte AAAA-MM-DD a DD/MM/AAAA', () => {
    expect(fecha('2026-10-05')).toBe('05/10/2026');
    expect(fecha(null)).toBe('');
  });
  it('muestra fecha y hora local', () => {
    const f = new Date(2026, 11, 10, 9, 5);
    expect(fechaHora(f.toISOString())).toBe('10/12/2026 09:05');
  });
  it('dice hace cuánto', () => {
    const ahora = new Date(2026, 11, 10, 12, 0);
    const dias = (n: number) => new Date(2026, 11, 10 - n, 18, 0).toISOString();
    expect(haceCuanto(dias(0), ahora)).toBe('hoy');
    expect(haceCuanto(dias(1), ahora)).toBe('ayer');
    expect(haceCuanto(dias(5), ahora)).toBe('hace 5 días');
    expect(haceCuanto(dias(40), ahora)).toBe('hace 1 mes');
    expect(haceCuanto(dias(100), ahora)).toBe('hace 3 meses');
    expect(haceCuanto(dias(400), ahora)).toBe('hace 1 año');
  });
});

describe('cantidades', () => {
  it('usa punto de miles y singular/plural', () => {
    expect(cantidad(2360)).toBe('2.360');
    expect(plural(1, 'producto', 'productos')).toBe('1 producto');
    expect(plural(2360, 'producto', 'productos')).toBe('2.360 productos');
  });
});

describe('precioVenta (igual que internal/precios en Go)', () => {
  // Mismos casos que internal/precios/precios_test.go, en pesos.
  it.each([
    [1790, 40, 100, 2600],
    [1790, 50, 100, 2700],
    [2000, 50, 100, 3000],
    [4500, 40, 100, 6300],
    [1790, 40, 1, 2506],
    [1000.5, 0, 1, 1001],
    [1790, 40, 10, 2510],
    [1790, 40, 50, 2550],
    [1790, 40, 500, 3000],
    [1790, 40, 1000, 3000],
    [1000, 42.5, 1, 1425],
    [1234, 0, 100, 1300],
    [0, 40, 100, 0],
  ])('costo %d + %d %% al paso %d = %d', (costo, recargo, paso, quiero) => {
    expect(precioVenta(costo, recargo, paso)).toBe(quiero);
  });
});
