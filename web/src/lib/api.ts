// Acceso a la API del programa (internal/servidor).

import type {
  Config,
  EstadoActualizacion,
  Importacion,
  Lista,
  Previsualizacion,
  Proveedor,
  Salud,
  Sistema,
} from './tipos';

/** Error devuelto por la API, con un mensaje listo para mostrar. */
export class ErrorApi extends Error {
  constructor(
    message: string,
    readonly codigo: string,
    readonly estado: number,
    readonly detalle?: Record<string, string>,
  ) {
    super(message);
  }
}

async function pedir<T>(metodo: string, ruta: string, cuerpo?: object | FormData): Promise<T> {
  const init: RequestInit = { method: metodo, headers: {} };
  if (metodo !== 'GET') {
    // Sin este encabezado el servidor rechaza los cambios (protege de otras páginas web).
    (init.headers as Record<string, string>)['X-Cicles-Merlone'] = '1';
  }
  if (cuerpo instanceof FormData) {
    init.body = cuerpo;
  } else if (cuerpo !== undefined) {
    (init.headers as Record<string, string>)['Content-Type'] = 'application/json';
    init.body = JSON.stringify(cuerpo);
  }

  let resp: Response;
  try {
    resp = await fetch(ruta, init);
  } catch {
    throw new ErrorApi(
      'No se pudo conectar con el programa. ¿Está abierto? Volvé a abrirlo desde el ícono.',
      'sin_conexion',
      0,
    );
  }
  const datos = await resp.json().catch(() => null);
  if (!resp.ok) {
    throw new ErrorApi(
      datos?.error ?? `Error inesperado (${resp.status}).`,
      datos?.codigo ?? 'desconocido',
      resp.status,
      datos?.detalle,
    );
  }
  return datos as T;
}

export const api = {
  lista: (p: Proveedor) => pedir<Lista>('GET', `/api/listas/${p}`),
  config: () => pedir<Config>('GET', '/api/config'),
  guardarConfig: (c: Config) => pedir<Config>('PUT', '/api/config', c),
  sistema: () => pedir<Sistema>('GET', '/api/sistema'),
  cerrarPrograma: () => pedir<{ ok: boolean }>('POST', '/api/sistema/cerrar'),
  salud: () => pedir<Salud>('GET', '/api/salud'),
  buscarActualizacion: () => pedir<EstadoActualizacion>('POST', '/api/actualizacion/buscar'),
  aplicarActualizacion: () => pedir<{ version: string }>('POST', '/api/actualizacion/aplicar'),
  previsualizar: (p: Proveedor, archivo: File) => {
    const f = new FormData();
    f.append('archivo', archivo);
    return pedir<Previsualizacion>('POST', `/api/listas/${p}/previsualizar`, f);
  },
  confirmar: (p: Proveedor, token: string) =>
    pedir<Importacion>('POST', `/api/listas/${p}/confirmar`, { token }),
  restaurarAnterior: (p: Proveedor) => pedir<Importacion>('POST', `/api/listas/${p}/restaurar-anterior`),
};
