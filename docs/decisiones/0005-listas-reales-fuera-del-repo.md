# 5. Las listas reales no se suben al repositorio

Fecha: 2026-12-10 · Estado: Aceptada

## Contexto

El repositorio es público (para que la notebook pueda descargar las actualizaciones sin credenciales). Las
listas de precios de los proveedores son información comercial.

## Decisión

- Las listas reales y los datos quedan en `local/` y `datos/`, ignorados por git.
- Las pruebas usan listas con **datos inventados** y el mismo formato, generadas por código
  (`internal/listas/listastest`).
- Una prueba adicional lee las listas reales si existen en `local/listas-reales` (solo en la computadora de
  desarrollo) para detectar cambios de formato.

## Consecuencias

- El repositorio se puede compartir sin exponer precios.
- Cada vez que un proveedor cambie el formato, hay que reproducir el caso con datos inventados en las pruebas.
