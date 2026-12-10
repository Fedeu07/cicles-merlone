# Instrucciones para trabajar en este proyecto

Programa local de consulta de precios para la bicicletería Cicles Merlone. Leé `README.md` y
`docs/arquitectura.md` antes de cambiar algo importante.

## Reglas

- **Idioma**: todo en castellano rioplatense (código, nombres, comentarios, mensajes de la interfaz,
  documentación y commits). Los nombres técnicos estándar (HTTP, SQLite, etc.) quedan como están.
- **Entorno aislado**: no instalar herramientas en la computadora. Todo comando de Go/Node corre con el
  Makefile (Docker). Si hace falta una herramienta nueva, se agrega a `docker/dev.Dockerfile`.
- **Nada de datos reales en el repositorio**: las listas de los proveedores y los datos viven en `local/` y
  `datos/` (ignorados por git). Las pruebas usan listas inventadas (`internal/listas/listastest`).
- **Ningún cambio está terminado sin**:
  1. pruebas nuevas o actualizadas que lo cubran;
  2. `make check` en verde;
  3. documentación actualizada (`README.md`, `docs/`) si cambia el comportamiento o la forma de trabajo;
  4. una línea en `CHANGELOG.md` («Sin publicar»), escrita para quien usa el programa.
- **Base de datos**: los cambios de esquema van SIEMPRE en una migración nueva
  (`internal/almacen/migraciones/000N_descripcion.sql`). Nunca editar una migración existente.
- **Formato de listas**: si cambia cómo se lee un Excel, actualizar `docs/formato-listas.md` y probar con
  las listas reales de `local/listas-reales` (`make test-go` las usa si están).
- **Decisiones importantes**: registrarlas en `docs/decisiones/` (una nota corta por decisión).
- **Precios**: el cálculo vive en `internal/precios`. La copia en `web/src/lib/formato.ts`
  (`precioVenta`) es solo para el ejemplo de Configuración y tiene que dar lo mismo (hay pruebas espejo).
- **Seguridad**: el servidor escucha solo en 127.0.0.1, valida el `Host` y exige el encabezado
  `X-Cicles-Merlone` en las peticiones que modifican datos. No relajar esto.
- **Windows**: el código propio va en `*_windows.go` y se revisa con `make lint` (`GOOS=windows`). Los
  scripts `scripts/*.ps1` van en ASCII y deben funcionar con Windows PowerShell 5.1.
- **Versiones**: se publican con `make publicar VERSION=X.Y.Z` (ver `docs/instalacion-y-actualizaciones.md`).
  Una versión nueva siempre tiene que poder abrir los datos de la anterior y actualizarse desde ella.
- Forma de trabajo (ramas, commits, versiones): ver `docs/forma-de-trabajo.md`.

## Comandos

```bash
make dev        # desarrollo con recarga automática
make check      # todo lo que tiene que pasar
make build      # ./cicles-merlone
```
