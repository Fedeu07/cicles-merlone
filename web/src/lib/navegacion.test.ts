import { describe, expect, it } from 'vitest';
import { moverSeleccion, pasoDeTecla } from './navegacion';

describe('moverSeleccion', () => {
  it('el primer Enter va al primer resultado', () => {
    expect(moverSeleccion(-1, 5, 1)).toBe(0);
  });
  it('cada Enter baja uno', () => {
    expect(moverSeleccion(0, 5, 1)).toBe(1);
    expect(moverSeleccion(3, 5, 1)).toBe(4);
  });
  it('al llegar al final vuelve al principio (como Excel)', () => {
    expect(moverSeleccion(4, 5, 1)).toBe(0);
  });
  it('hacia arriba desde el principio va al último', () => {
    expect(moverSeleccion(-1, 5, -1)).toBe(4);
    expect(moverSeleccion(0, 5, -1)).toBe(4);
    expect(moverSeleccion(3, 5, -1)).toBe(2);
  });
  it('sin resultados no selecciona nada', () => {
    expect(moverSeleccion(-1, 0, 1)).toBe(-1);
    expect(moverSeleccion(2, 0, -1)).toBe(-1);
  });
  it('si la selección quedó fuera de rango, reinicia', () => {
    expect(moverSeleccion(10, 3, 1)).toBe(0);
  });
});

describe('pasoDeTecla', () => {
  it('Enter y ↓ bajan; Shift+Enter y ↑ suben', () => {
    expect(pasoDeTecla({ key: 'Enter', shiftKey: false })).toBe(1);
    expect(pasoDeTecla({ key: 'Enter', shiftKey: true })).toBe(-1);
    expect(pasoDeTecla({ key: 'ArrowDown', shiftKey: false })).toBe(1);
    expect(pasoDeTecla({ key: 'ArrowUp', shiftKey: false })).toBe(-1);
    expect(pasoDeTecla({ key: 'a', shiftKey: false })).toBe(0);
  });
});
