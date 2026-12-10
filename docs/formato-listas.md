# Formato de las listas de los proveedores

Cómo interpreta el programa el Excel de cada proveedor (`internal/listas`). Si un proveedor cambia el
formato, este documento y su lector se actualizan juntos.

## Reglas comunes

- Se lee **solo la primera hoja visible**: es la lista principal. Las demás (por ejemplo «NOVEDADES» de
  Clides) se ignoran.
- Se leen los **valores** de las celdas, no el formato: un precio con formato de moneda se lee igual.
- Los textos se limpian (espacios dobles, espacios al principio y al final).
- El precio puede ser:
  - **un número mayor a cero**: producto disponible;
  - **«SIN STOCK», «S/STOCK», «AGOTADO»** (con o sin espacios): producto *sin stock*;
  - **vacío, cero u otro texto**: producto *sin precio*.
- El **proveedor se detecta** por la estructura (encabezado «ORDEN» → Clides; «ARTICULO» → Daniel) y por
  textos como «CLIDES» o «DANIEL MOLINA» en la hoja o el nombre del archivo. Si se carga en la pestaña
  equivocada, el programa avisa y ofrece cargarla donde corresponde.
- Al cargar una lista nueva **se reemplaza la lista completa**. La comparación con la anterior es solo
  informativa y se hace por nombre (sin tildes ni mayúsculas), porque los códigos no son confiables.

## Clides

Ejemplo: `LISTA DISTRIBUIDORES CLIDES 05 DE OCTUBRE DE 2026.xlsx`, hoja «LISTA GENERAL».

```
     A        B                                            C
 6   ORDEN    LOS PRECIOS SON FINALES CON IVA INCLUIDO
 7   100000   ACCESORIOS VARIOS                                          ← rubro
 8   101000   ACCESORIOS PARA INFLADORES VARIOS            DISTRIBUIDOR  ← categoría
 9   101001   Cuero 28mm                                   1300          ← producto
     …
     102003   PROXIMAMENTE                                 SIN STOCK     ← lugar reservado (se ignora)
     200/400 MIL  REPUESTOS                                              ← rubro (código de texto)
     -        -                                            79000         ← basura (se ignora)
              "CONSULTAR ENVIOS "                                        ← nota (se ignora)
```

- La fila de encabezado es la que tiene **«ORDEN»**. A su derecha están la descripción y el precio, aunque
  el proveedor agregue columnas a la izquierda.
- **Código múltiplo de 100000** → rubro. **Múltiplo de 1000** → categoría. **Otro número** → producto.
- **Código de texto con descripción y sin precio** (ej. «200/400 MIL / REPUESTOS») → rubro.
- **«PROXIMAMENTE» / «PROXIMAMANTE»** → lugar reservado, se ignora (aunque tenga precio).
- Filas sin código numérico ni descripción útil (notas, guiones) → se ignoran.
- **Fecha**: del nombre del archivo («05 DE OCTUBRE DE 2026»); si no está, de los títulos de la hoja.
- Hay códigos repetidos en la lista real: no es un problema, cada fila es un producto.

Lista real del 05/10/2026: 2.457 productos (2.360 con precio, 97 sin stock), 177 categorías, 26 filas
ignoradas.

## Daniel

Ejemplo: `DANIEL MOLINA 2026-11.xlsx`, hoja «Lista».

```
     B                                        C
 2   DANIEL MOLINA 23/11/2026                         ← título con la fecha
 4   ARTICULO                                 PRECIO  ← encabezado
 5   ACEITES                                          ← categoría
 6   ACEITE AEROSOL MULTIFUNCION 163          4500    ← producto
     BIDON SLIME X 3.8 GALON CON BOMBA                ← producto sin precio
     CAMARA DINI R29/190 VALVULA 48 LARGA     S/STOCK ← sin stock
```

- La fila de encabezado es la que tiene **«ARTICULO»** (o «DESCRIPCION», «PRODUCTO»). El precio es la columna
  «PRECIO» de esa fila.
- Las filas **con nombre y sin precio** pueden ser categorías («ACEITES») o productos sin precio. No hay
  ninguna diferencia de formato entre ellas, así que se decide así:
  - si el nombre **tiene números** → producto sin precio («BIDON SLIME X 3.8 GALON…»);
  - si tiene **más de 4 palabras** → producto sin precio («INFLADOR DE TALLER BETO - AUTO Y BICICLETA-»);
  - si **debajo no hay ningún producto** (le sigue otra categoría o termina la lista) → producto sin precio;
  - si no → **categoría**.
- Los encabezados repetidos y los precios sin nombre se ignoran.
- **Fecha**: de los títulos («DANIEL MOLINA 23/11/2026»); si no está, del nombre del archivo.

Lista real del 23/11/2026: 655 productos (642 con precio, 2 sin stock, 11 sin precio), 74 categorías.

## Si un proveedor cambia el formato

Síntomas: al cargar la lista aparece «No se reconoce el formato de la lista», o el resumen muestra muchos
menos productos de lo normal.

1. Copiar el Excel nuevo a `local/listas-reales/` (no se sube al repositorio).
2. Correr `make test-go`: `TestListasReales` intenta leer todas las listas de esa carpeta y avisa si hay
   pocos productos, pocas categorías, productos sin categoría o falta la fecha.
3. Ajustar el lector del proveedor (`internal/listas/clides.go` o `daniel.go`).
4. Agregar el caso nuevo a las pruebas con datos inventados (`listas_test.go`, usando `listastest`).
5. Actualizar este documento y el `CHANGELOG.md`.

## Agregar un proveedor nuevo

1. Agregar la constante en `internal/listas/modelo.go` (`Proveedores`, `Nombre()`).
2. Escribir su lector (`internal/listas/<proveedor>.go`) y sumarlo a `Leer` y a `detectar`.
3. Agregar su ejemplo a `listastest` y sus pruebas.
4. En la interfaz, agregarlo a `PROVEEDORES` en `web/src/lib/tipos.ts`.
5. Documentarlo acá.
