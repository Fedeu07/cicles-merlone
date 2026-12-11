<p align="center">
  <img src="assets/marca/logo.png" alt="Cicles Merlone" width="140">
</p>

<h1 align="center">Cicles Merlone · Lista de precios</h1>

<p align="center">
  Programa local para consultar al instante los precios de venta de las listas de los proveedores.
</p>

---

## Qué hace

La bicicletería recibe periódicamente las listas de precios (Excel) de sus proveedores, **Clides** y
**Daniel**, con el precio de costo. Antes había que copiar fórmulas en cada fila para calcular los precios
de venta (+40 % y +50 %) y buscar con el buscador de Excel. Este programa lo resuelve:

- **Buscador instantáneo** por proveedor, sin importar tildes, mayúsculas ni el orden de las palabras
  (`camara 29 valvula` encuentra «Cámara 29x2.10 válvula…»). Mientras se busca, cada pestaña muestra cuántos
  resultados hay en esa lista. Apretando **Enter** se va bajando por los resultados, como en Excel.
- **Precios de venta calculados** con dos recargos configurables (40 % y 50 % por defecto), redondeados hacia
  arriba (a la centena por defecto). Un clic sobre un precio lo copia.
- **Cargar una lista nueva** es elegir (o arrastrar) el Excel del proveedor. Antes de reemplazar se ve un
  resumen: cuántos productos subieron, bajaron, son nuevos o ya no están. Se reemplaza la lista completa.
- **Volver atrás**: si se cargó mal una lista, se puede restaurar la anterior.
- **Configuración** desde la propia pantalla: recargos, redondeo y un tilde para mostrar u ocultar el costo.
- **Avisos** si el archivo es del otro proveedor, si es más viejo que el actual o si trae muchos menos productos.
- Productos **sin stock** y **sin precio** marcados como tales.
- Funciona **sin internet**, consume poco (≈25 MB de memoria) y guarda **respaldos automáticos**.
- **Actualizaciones con un botón**: «Buscar actualizaciones» muestra la versión nueva y sus novedades;
  «Actualizar ahora» la instala, recarga la página y, si la versión nueva fallara, vuelve sola a la anterior.

Se abre como una pestaña más en Google Chrome. En Windows muestra su logo junto al reloj mientras está
abierto.

## Instalación en Windows

En la notebook (Windows 10 u 11 de 64 bits), abrir **Windows PowerShell**, pegar esta línea y apretar Enter:

```powershell
[Net.ServicePointManager]::SecurityProtocol = 'Tls12'; irm https://github.com/Fedeu07/cicles-merlone/releases/latest/download/instalar.ps1 | iex
```

Instala la última versión (sin pedir permisos de administrador), crea el ícono **Cicles Merlone** en el
escritorio y en el menú Inicio, instala Chrome si falta y abre el programa. Detalles, actualizaciones,
respaldos y desinstalación: [docs/instalacion-y-actualizaciones.md](docs/instalacion-y-actualizaciones.md).
Para quien lo usa todos los días: [manual de uso](docs/manual-de-uso.md).

## Cómo usarlo en Linux

En la computadora de desarrollo:

```bash
make build          # compila el programa → ./cicles-merlone
./cicles-merlone    # lo abre en Chrome (los datos quedan en ./datos)
```

Para cerrarlo: **Configuración → Cerrar el programa** (o `Ctrl+C` en la terminal). En Windows, también con
clic derecho en el logo junto al reloj.

Atajos:

| Tecla                       | Acción                           |
| --------------------------- | -------------------------------- |
| Escribir en cualquier lado  | Busca                            |
| `Enter` / `↓`               | Baja al siguiente resultado (al final vuelve al principio), como «Buscar siguiente» en Excel |
| `Shift+Enter` / `↑`         | Sube al resultado anterior       |
| `Esc`                       | Borra la búsqueda                |
| `←` `→` sobre las pestañas  | Cambia de proveedor              |
| Arrastrar un Excel          | Carga la lista en la pestaña actual |

## Desarrollo

Todo corre dentro de un contenedor de Docker: no hace falta instalar Go ni Node en la computadora.
Requisitos: **Docker** y **make**.

```bash
make entorno   # una sola vez: construye la imagen de desarrollo
make dev       # interfaz con recarga automática en http://localhost:5173
make check     # formato + análisis + todas las pruebas (obligatorio antes de subir cambios)
make ayuda     # todos los comandos
```

| Comando              | Qué hace                                                          |
| -------------------- | ----------------------------------------------------------------- |
| `make dev`           | Modo desarrollo (datos de prueba en `local/datos-dev`)            |
| `make build`         | Compila para Linux en `./cicles-merlone`                          |
| `make build-windows` | Compila para Windows en `dist/CiclesMerlone.exe` (con ícono, sin consola) |
| `make publicar VERSION=X.Y.Z` | Publica una versión nueva en GitHub (la toma la notebook) |
| `make iconos`        | Regenera el ícono de Windows a partir del logo                    |
| `make test`          | Pruebas de Go y de la interfaz                                    |
| `make e2e`           | Pruebas de punta a punta con navegador                            |
| `make lint`          | Revisa formato, tipos y calidad                                   |
| `make formatear`     | Formatea todo el código                                           |
| `make ejemplos`      | Regenera las listas de ejemplo de `testdata/listas`               |
| `make limpiar`       | Borra lo compilado (no toca datos)                                |
| `make limpiar-entorno` | Borra la imagen de Docker y sus cachés                          |

### Estructura

```
cmd/cicles-merlone/      punto de entrada del programa
internal/
  app/                   arranque: datos, registro, respaldos, servidor, navegador
  listas/                lectura de los Excel de cada proveedor
  precios/               cálculo de precios de venta y redondeo
  almacen/               base de datos SQLite, migraciones y respaldos
  importacion/           carga en dos pasos (previsualizar → confirmar) y comparación
  servidor/              API HTTP y entrega de la interfaz
  actualizacion/         buscar, descargar, instalar y revertir versiones (GitHub Releases)
  bandeja/               ícono junto al reloj de Windows
  aviso/                 ventana de error en Windows
  navegador/             abre Chrome como una pestaña más
  web/                   interfaz compilada, incluida dentro del ejecutable
web/                     interfaz (Svelte + TypeScript) y pruebas de punta a punta
scripts/                 instalador de Windows, publicación de versiones y desarrollo
.github/workflows/       integración continua (Linux y Windows) y publicación
testdata/listas/         listas de ejemplo con datos inventados
docs/                    documentación
docker/                  entorno de desarrollo
local/                   (no se sube) listas reales y datos de prueba
```

## Documentación

- [Manual de uso](docs/manual-de-uso.md): para quien usa el programa en la bicicletería.
- [Publicar, instalar y actualizar](docs/instalacion-y-actualizaciones.md): el circuito completo de una
  versión, respaldos y solución de problemas.
- [Arquitectura](docs/arquitectura.md): cómo está armado y por qué.
- [Formato de las listas](docs/formato-listas.md): cómo se interpreta cada Excel y qué hacer si cambia.
- [Forma de trabajo](docs/forma-de-trabajo.md): ramas, commits, pruebas, documentación y versiones.
- [Entorno de desarrollo](docs/desarrollo.md): Docker, comandos y solución de problemas.
- [Decisiones](docs/decisiones/): registro de las decisiones importantes.
- [Historial de cambios](CHANGELOG.md).
- [Qué hay instalado en la notebook](docs/instalacion-y-actualizaciones.md#historial-en-la-notebook).

## Estado

- `v0.9.0`: versión de prueba, instalada en la notebook con el comando de instalación.
- `v1.0.0`: primera versión estable, instalada en la notebook con el botón «Actualizar ahora» el 11/12/2026
  (funcionó bien y conservó las listas cargadas). Es la versión que está en uso.
- Desde ahí, cada ajuste sale como una versión nueva (`v1.0.1`, `v1.1.0`, …) y se instala con el mismo botón.
