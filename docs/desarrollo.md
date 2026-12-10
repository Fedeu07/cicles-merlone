# Entorno de desarrollo

## Aislado en Docker

Todas las herramientas (Go, Node, el Chromium de las pruebas) viven en una imagen de Docker
(`docker/dev.Dockerfile`). En la computadora solo hace falta **Docker** y **make**. Nada se instala en el
sistema.

- El contenedor corre con **tu mismo usuario**: los archivos que genera no quedan como `root`.
- Las cachés de Go y npm se guardan en **volúmenes de Docker** (`cicles-merlone_*`), no en tu carpeta
  personal.
- Las dependencias de la interfaz quedan en `web/node_modules` (dentro del proyecto, ignorado por git).

Para borrar todo rastro del entorno: `make limpiar-entorno` (imagen y volúmenes) y borrar la carpeta del
proyecto.

## Primeros pasos

```bash
make entorno    # construye la imagen (unos minutos, una sola vez)
make deps       # instala dependencias de Go y Node
make check      # comprueba que todo funciona
```

## Día a día

| Necesito…                                | Comando             |
| ---------------------------------------- | ------------------- |
| Ver la interfaz mientras programo        | `make dev` → http://localhost:5173 (se recarga sola) |
| Probar el programa completo              | `make build && ./cicles-merlone` |
| Compilar el `.exe` de Windows            | `make build-windows` → `dist/CiclesMerlone.exe` |
| Regenerar el ícono a partir del logo     | `make iconos`       |
| Publicar una versión                     | `make publicar VERSION=X.Y.Z` |
| Correr las pruebas rápidas               | `make test`         |
| Correr las pruebas con navegador         | `make e2e`          |
| Formatear                                | `make formatear`    |
| Todo antes de subir                      | `make check`        |

En `make dev` el programa en Go atiende la API con datos en `local/datos-dev` y Vite sirve la interfaz.
Los cambios en la interfaz se ven al instante. Los cambios en Go requieren cortar (`Ctrl+C`) y volver a
correr `make dev`.

## Carpetas locales (no se suben)

```
local/
├── listas-reales/            listas reales de los proveedores (las usa TestListasReales)
├── referencia-con-formulas/  las listas con las fórmulas de +40 % / +50 % que se usaban antes
├── marca/                    captura original del logo
└── datos-dev/                datos de `make dev`
datos/                        datos de ./cicles-merlone (carpeta al lado del ejecutable)
```

## Opciones del programa

```
./cicles-merlone [opciones]
  --datos <carpeta>   carpeta de datos (por defecto: datos/ al lado del programa)
  --puerto <número>   puerto local (por defecto 8423)
  --sin-navegador     no abrir Chrome al iniciar
  --version           mostrar la versión
  --fuente-versiones  otra API de publicaciones (solo para pruebas)
  --reinicio          uso interno: arranque después de actualizar
```

## Windows

El código propio de Windows está en archivos `*_windows.go` (`internal/bandeja`, `internal/aviso`,
`internal/actualizacion`). Desde Linux se revisa con `make lint` (corre `go vet` y `staticcheck` con
`GOOS=windows`) y se compila con `make build-windows`. Las pruebas en Windows de verdad las corre la
integración continua: todas las de Go (incluida la actualización real del programa) y la del instalador con
Windows PowerShell 5.1.

Los scripts `scripts/*.ps1` tienen que quedar en **ASCII** (sin tildes): PowerShell 5.1 los lee con otra
codificación. `make lint` lo revisa.

Las versiones compiladas con `make build` llevan el número de `git describe` (por ejemplo
`v0.9.0-3-gabc123`), que no es una versión publicada: esas no se actualizan solas.

## Solución de problemas

- **«El puerto 8423 está ocupado por otro programa»**: otro programa usa ese puerto. Cerrarlo o usar
  `--puerto`.
- **La interfaz dice «La interfaz no está compilada»**: se compiló Go sin la interfaz. Usar `make build`.
- **Ver qué pasó**: el registro está en `datos/registros/cicles-merlone.log`.
- **Permisos raros en archivos generados**: verificar que `make` se corre con tu usuario (no con `sudo`).
- **Volver a empezar con datos vacíos**: cerrar el programa y borrar `datos/` (o `local/datos-dev/`).
