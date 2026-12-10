# Arquitectura

## Visión general

El programa es **un único ejecutable** que, al abrirse, levanta un servidor web pequeño en la propia
computadora (`127.0.0.1:8423`) y abre la interfaz como una pestaña de Chrome. Solo usa internet para buscar
e instalar versiones nuevas, cuando el usuario lo pide.

```
┌──────────────────────── Ejecutable (Go) ────────────────────────┐
│                                                                  │
│  bandeja ── ícono junto al reloj (Windows) · aviso ── errores     │
│   │                                                              │
│  app ── arranque, registro, respaldos, una sola instancia         │
│   │                                                              │
│   ├── servidor ── API HTTP (/api/…) + interfaz compilada (web)    │
│   │      │                                                       │
│   │      ├── importacion ── previsualizar / confirmar / comparar  │
│   │      │        └── listas ── lee los Excel (Clides, Daniel)    │
│   │      ├── precios ── recargos y redondeo                        │
│   │      ├── almacen ── SQLite: listas, configuración, respaldos  │
│   │      └── actualizacion ── GitHub Releases: buscar, descargar, │
│   │                            reemplazar, reiniciar, revertir    │
│   │                                                              │
│   └── navegador ── abre Chrome (pestaña nueva)                    │
└──────────────────────────────────────────────────────────────────┘
            ▲  HTTP local
            │
┌───────────┴──── Chrome: interfaz (Svelte) ────┐
│ buscador · pestañas · carga · configuración   │
└───────────────────────────────────────────────┘
```

### Por qué así

- **Go** produce un solo archivo sin dependencias, liviano y que se compila para Windows desde Linux.
- **SQLite** (en Go puro, sin CGO) guarda todo en un archivo, con transacciones: una carga fallida nunca deja
  la lista a medias.
- **Svelte** genera una interfaz chica y rápida. La búsqueda corre en el navegador (miles de productos, en
  milisegundos).
- La interfaz se **incluye dentro del ejecutable** (`internal/web`), así que no hay archivos sueltos.

Las decisiones con más detalle están en [decisiones/](decisiones/).

## Paquetes de Go (`internal/`)

| Paquete       | Responsabilidad                                                                 |
| ------------- | ------------------------------------------------------------------------------- |
| `listas`      | Leer el Excel de cada proveedor y devolver productos normalizados. Detecta el proveedor por la estructura del archivo. Ver [formato-listas.md](formato-listas.md). |
| `listastest`  | Arma Excel de prueba con el mismo formato que los reales (datos inventados).     |
| `precios`     | Calcular precios de venta: `costo × (1 + recargo)` redondeado **hacia arriba** al paso configurado. Aritmética entera (centavos y puntos básicos). |
| `almacen`     | Base SQLite: migraciones, importaciones (historial), productos, configuración y respaldos. |
| `importacion` | Carga en dos pasos: *previsualizar* (lee y compara, no modifica nada) y *confirmar* (reemplaza). Guarda una copia del Excel original. |
| `servidor`    | API HTTP, seguridad, conversión a JSON y entrega de la interfaz.                 |
| `navegador`   | Elegir el comando para abrir Chrome según el sistema operativo.                  |
| `app`         | Arranque completo: carpeta de datos, registro, respaldos, una sola instancia, apagado ordenado e instalación de la versión nueva al cerrar. |
| `actualizacion` | Buscar la última versión en GitHub, descargarla verificando el SHA-256, reemplazar el programa en uso, arrancarlo y volver a la anterior si no funciona. Ver [instalacion-y-actualizaciones.md](instalacion-y-actualizaciones.md). |
| `bandeja`     | Ícono junto al reloj de Windows con «Abrir» y «Cerrar el programa» (en otros sistemas no hace nada). |
| `aviso`       | Mostrar un error a quien usa el programa: ventana de Windows o, en otros sistemas, la terminal. |
| `web`         | Interfaz compilada embebida (`dist/`, generada por `web/`).                      |

## Interfaz (`web/`)

- `src/App.svelte`: pantalla principal (pestañas, buscador, resultados, atajos, arrastrar y soltar).
- `src/componentes/`: `Encabezado`, `Resultados`, `DialogoCarga`, `PanelConfiguracion`, `Actualizando`,
  `Modal`, `Avisos`, `Icono`.
- `src/lib/`: `api.ts` (acceso a la API), `busqueda.ts` (búsqueda y resaltado), `navegacion.ts`
  (recorrer resultados con Enter y flechas), `formato.ts` (pesos, fechas, porcentajes), `actualizacion.ts`
  (esperar el reinicio después de actualizar y mostrar las novedades), `tipos.ts`.
- Las listas completas se piden una vez y se buscan en memoria. Los resultados se dibujan de a tandas
  mientras se baja, para que sea fluido en computadoras modestas.

## API

Todas las respuestas son JSON. Los errores tienen la forma `{"error": "mensaje legible", "codigo": "…"}`.

| Método y ruta                                     | Descripción                                          |
| ------------------------------------------------- | ---------------------------------------------------- |
| `GET /api/salud`                                  | `{"app":"cicles-merlone","version":"…","instancia":"…"}` (la instancia cambia en cada arranque) |
| `GET /api/sistema`                                | Versión y carpeta de datos                           |
| `POST /api/sistema/cerrar`                        | Cierra el programa                                   |
| `POST /api/actualizacion/buscar`                  | Consulta GitHub: versión actual, última, novedades, si se puede actualizar o por qué no |
| `POST /api/actualizacion/aplicar`                 | Descarga y verifica la versión nueva, hace un respaldo y reinicia el programa con ella (`202`) |
| `GET /api/config` · `PUT /api/config`             | Recargos, redondeo y «mostrar costo»                 |
| `GET /api/listas/{proveedor}`                     | Lista activa con precios calculados (y la anterior, si hay) |
| `POST /api/listas/{proveedor}/previsualizar`      | Recibe el Excel (`archivo`, multipart) y devuelve resumen, cambios, advertencias y un `token` |
| `POST /api/listas/{proveedor}/confirmar`          | `{"token":"…"}`: reemplaza la lista activa           |
| `POST /api/listas/{proveedor}/restaurar-anterior` | Descarta la lista activa y vuelve a la anterior      |

`{proveedor}` es `clides` o `daniel`. El costo **solo** viaja si «mostrar costo» está activado.

## Seguridad

Aunque solo escucha en la propia computadora, el navegador también tiene abiertas otras páginas. Por eso:

- Escucha únicamente en `127.0.0.1`.
- Rechaza peticiones cuyo `Host` no sea `127.0.0.1`, `localhost` o `::1` (evita *DNS rebinding*).
- Toda petición que modifica datos debe traer el encabezado `X-Cicles-Merlone: 1`. Otra página web no puede
  agregarlo sin permiso del servidor (CORS), y el servidor nunca lo da.
- Los archivos subidos tienen un tamaño máximo (25 MB) y el nombre se limpia antes de guardarlo.

## Datos

Todo vive en la carpeta `datos/`, al lado del ejecutable (se puede cambiar con `--datos`). En Windows el
instalador pone el programa en `%LOCALAPPDATA%\CiclesMerlone`:

```
CiclesMerlone.exe            el programa
CiclesMerlone.anterior.exe   la versión previa (queda después de actualizar)
datos/
├── cicles-merlone.db        base de datos (SQLite)
├── respaldos/               copia automática cada ~20 h y antes de actualizar (se guardan las últimas 10)
├── originales/{proveedor}/  últimos 5 Excel cargados, tal cual llegaron
└── registros/               registro de eventos y errores (se rota a los 5 MB)
```

### Esquema

- `importaciones`: cada carga de una lista (proveedor, archivo, fecha de la lista, resumen, si está activa).
  Hay **una sola activa por proveedor** (índice único). Se conservan las últimas 5 por proveedor.
- `productos`: productos de cada importación, en el orden del Excel.
- `configuracion`: pares clave/valor (`recargos`, `redondeo`, `mostrar_costo`).
- `schema_migraciones`: migraciones aplicadas.

**Migraciones**: archivos `internal/almacen/migraciones/000N_descripcion.sql`, aplicados en orden y en
transacción al abrir el programa. Una migración publicada **no se edita nunca**: los cambios van en una nueva.
Así una versión nueva del programa actualiza sola los datos de la notebook.

### Restaurar un respaldo

Ver [instalacion-y-actualizaciones.md](instalacion-y-actualizaciones.md#6-restaurar-un-respaldo-de-los-datos).

## Arranque

1. Determina la carpeta de datos y abre el registro.
2. Si ya hay una instancia en el puerto (responde `/api/salud` como `cicles-merlone`), abre otra pestaña y
   termina: el programa nunca se duplica.
3. Abre la base (aplica migraciones) y hace un respaldo si corresponde (y después cada hora lo revisa).
4. Levanta el servidor y abre Chrome con `chrome <url>`, que agrega una pestaña a la ventana existente. Si no
   hay Chrome usa el navegador predeterminado. En Windows muestra el ícono junto al reloj.
5. Al cerrar (desde la interfaz, el ícono, `Ctrl+C` o al apagar), termina las peticiones en curso y cierra la
   base. Si se pidió actualizar, recién entonces instala la versión nueva y la arranca (ver
   [decisión 0008](decisiones/0008-actualizaciones-con-boton.md)).
6. Si algo impide arrancar, en Windows aparece una ventana con el problema (no hay consola).

Opciones del programa: `-datos`, `-puerto`, `-sin-navegador`, `-version`; y de uso interno o para pruebas:
`-reinicio` (arranque después de actualizar) y `-fuente-versiones` (otra API de publicaciones).
