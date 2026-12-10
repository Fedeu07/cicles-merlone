// Avisos breves que aparecen abajo de la pantalla ("Copiado", "Lista actualizada").

export interface Aviso {
  id: number;
  texto: string;
  tipo: 'ok' | 'error';
}

export const avisos: Aviso[] = $state([]);

let siguiente = 1;

export function avisar(texto: string, tipo: Aviso['tipo'] = 'ok', duracionMs = 2800): void {
  const id = siguiente++;
  avisos.push({ id, texto, tipo });
  if (avisos.length > 3) avisos.shift();
  setTimeout(() => {
    const i = avisos.findIndex((a) => a.id === id);
    if (i >= 0) avisos.splice(i, 1);
  }, duracionMs);
}
