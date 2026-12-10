# Forma de trabajo

Cómo se trabaja en este proyecto para que siga siendo confiable a medida que crece.

## Principios

1. **Ningún cambio sin pruebas.** Cada funcionalidad o corrección viene con pruebas que la cubren.
2. **La documentación se actualiza en el mismo cambio** que el código.
3. **`main` siempre funciona.** Todo lo que entra a `main` pasó `make check` y la integración continua.
4. **Los datos reales nunca se suben.** Las listas de los proveedores y los datos quedan en `local/` y `datos/`.
5. **Cambios chicos y frecuentes** en vez de cambios enormes.

## Ciclo de un cambio

```
rama nueva → código + pruebas + documentación → make check → commit → push → pull request
          → CI en verde → revisión → merge a main → (cuando se decide) publicar versión
```

> Mientras trabaja una sola persona, los cambios chicos pueden ir directo a `main` siempre que
> `make check` pase en la computadora: la integración continua corre igual en cada push y avisa si algo
> falla. Para cambios grandes o riesgosos se usa una rama y un pull request.

1. **Rama** desde `main`, con un nombre descriptivo: `funcion/buscar-por-codigo`,
   `arreglo/fecha-clides`, `docs/manual-de-uso`.
2. **Desarrollo** con `make dev`. Probar a mano en la interfaz además de las pruebas automáticas.
3. **Pruebas**: agregar o actualizar las que correspondan:
   - lógica pura → pruebas unitarias de Go (`*_test.go`) o de Vitest (`*.test.ts`);
   - API → `internal/servidor/servidor_test.go`;
   - flujo de uso → `web/e2e/*.spec.ts` (Playwright).
4. **`make check`**: formato, análisis estático, pruebas unitarias y de punta a punta. Tiene que pasar entero.
5. **Documentación**: `README.md`, `docs/` y una línea en `CHANGELOG.md` («Sin publicar»).
6. **Commit** (ver abajo) y **pull request** con la plantilla completa.
7. **Merge** cuando la CI está en verde.

## Commits

Formato [Conventional Commits](https://www.conventionalcommits.org/es/) en castellano:

```
tipo(ámbito opcional): descripción corta en minúscula

Cuerpo opcional: qué y por qué (no cómo).
```

| Tipo       | Para                                           |
| ---------- | ---------------------------------------------- |
| `feat`     | funcionalidad nueva                            |
| `fix`      | corrección de un error                         |
| `docs`     | solo documentación                             |
| `test`     | solo pruebas                                   |
| `refactor` | cambio interno sin cambiar el comportamiento   |
| `build`    | compilación, Docker, dependencias              |
| `ci`       | integración continua                           |
| `chore`    | mantenimiento                                  |

Ejemplos: `feat(busqueda): buscar también por código`, `fix(clides): leer fechas con "SETIEMBRE"`.

## Qué pruebas hay

| Nivel             | Dónde                          | Qué cubre                                               |
| ----------------- | ------------------------------ | ------------------------------------------------------- |
| Unitarias (Go)    | `internal/*/…_test.go`         | precios y redondeo, lectura de listas, base de datos, comparación, API, arranque |
| Listas reales     | `internal/listas/reales_test.go` | lee las listas de `local/listas-reales` si existen (no corre en CI) |
| Unitarias (web)   | `web/src/lib/*.test.ts`        | búsqueda, resaltado, formato, cálculo espejo de precios |
| Punta a punta     | `web/e2e/*.spec.ts`            | uso real con navegador sobre el ejecutable compilado    |
| Actualización     | `cmd/cicles-merlone/actualizacion_test.go` | compila versiones reales y prueba actualizar y volver atrás |
| Windows           | integración continua (`windows`) | pruebas de Go en Windows e instalador (`scripts/probar-instalador.ps1`) |
| Estáticas         | `make lint`                    | gofmt, go vet y staticcheck (también para Windows), prettier, svelte-check, scripts ASCII |

Las listas de prueba tienen **datos inventados** con el mismo formato que las reales
(`internal/listas/listastest`). Las de `testdata/listas` se regeneran con `make ejemplos`.

## Versiones

[Versionado Semántico](https://semver.org/lang/es/): `vMAYOR.MENOR.PARCHE`.

- **PARCHE** (`v1.0.1`): correcciones.
- **MENOR** (`v1.1.0`): funciones nuevas compatibles.
- **MAYOR** (`v2.0.0`): cambios que rompen algo (por ejemplo, datos que no se pueden migrar).

Las `v0.x` son de prueba en la notebook; la `v1.0.0` es la primera estable.

### Publicar una versión

```bash
make publicar VERSION=X.Y.Z
```

Revisa todo, corre `make check`, pasa «Sin publicar» del CHANGELOG a la versión nueva, crea la etiqueta y la
sube. GitHub Actions arma la publicación y la notebook la ve con «Buscar actualizaciones». El circuito
completo está en [instalacion-y-actualizaciones.md](instalacion-y-actualizaciones.md).

Antes de publicar, pensar en quien actualiza: las novedades del CHANGELOG son lo que va a leer en la
notebook, y la versión nueva tiene que poder abrir los datos de la anterior (migraciones).

## Cambios en la base de datos

- Siempre con una **migración nueva**: `internal/almacen/migraciones/000N_descripcion.sql`.
- Nunca editar ni borrar una migración que ya se publicó.
- Agregar una prueba que abra una base con el esquema anterior y verifique la migración.

## Revisión antes de dar algo por terminado

- [ ] `make check` en verde.
- [ ] Probado a mano en la interfaz (pantalla completa y ventana angosta).
- [ ] Pruebas nuevas para lo que cambió.
- [ ] `README.md` / `docs/` / `CHANGELOG.md` actualizados.
- [ ] Sin datos reales en el commit (`git status` no muestra `local/` ni `datos/`).
