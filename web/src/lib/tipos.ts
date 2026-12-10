// Tipos de los datos que devuelve la API (ver internal/servidor/dto.go).

export type Proveedor = 'clides' | 'daniel';

export const PROVEEDORES: { id: Proveedor; nombre: string }[] = [
  { id: 'clides', nombre: 'Clides' },
  { id: 'daniel', nombre: 'Daniel' },
];

export type Estado = 'disponible' | 'sin_stock' | 'sin_precio';

export interface Producto {
  codigo?: string;
  nombre: string;
  rubro?: string;
  categoria?: string;
  estado: Estado;
  costo?: number; // solo si "mostrar costo" está activado
  precios: number[]; // uno por recargo; vacío si no tiene precio
}

export interface Resumen {
  productos: number;
  disponibles: number;
  sin_stock: number;
  sin_precio: number;
  categorias: number;
  filas_ignoradas: number;
}

export interface Importacion {
  archivo: string;
  hoja: string;
  fecha_lista: string | null; // AAAA-MM-DD
  importada_en: string; // RFC 3339
  resumen: Resumen;
}

export interface Lista {
  proveedor: Proveedor;
  nombre: string;
  importacion: Importacion | null;
  anterior: Importacion | null;
  recargos: number[];
  mostrar_costo: boolean;
  productos: Producto[];
}

export interface Config {
  recargos: number[];
  redondeo: number;
  mostrar_costo: boolean;
}

export interface Cambio {
  nombre: string;
  codigo?: string;
  categoria?: string;
  costo_anterior?: number;
  costo_nuevo?: number;
  variacion?: number;
}

export interface Diferencias {
  hay_anterior: boolean;
  nuevos: number;
  eliminados: number;
  subieron: number;
  bajaron: number;
  sin_cambios: number;
  ejemplos_nuevos: Cambio[];
  ejemplos_eliminados: Cambio[];
  ejemplos_subieron: Cambio[];
  ejemplos_bajaron: Cambio[];
}

export interface Previsualizacion {
  token: string;
  proveedor: Proveedor;
  archivo: string;
  hoja: string;
  fecha_lista: string | null;
  resumen: Resumen;
  diferencias: Diferencias;
  advertencias: string[];
  actual: Importacion | null;
}

export interface Sistema {
  version: string;
  carpeta_datos: string;
}

export interface Salud {
  app: string;
  version: string;
  instancia: string; // cambia cada vez que el programa arranca
}

export interface EstadoActualizacion {
  actual: string;
  ultima?: string;
  notas?: string;
  publicada_en?: string; // RFC 3339
  hay_nueva: boolean;
  puede_actualizar: boolean;
  motivo?: string; // por qué no se puede actualizar
}
