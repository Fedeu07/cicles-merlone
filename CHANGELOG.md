# Historial de cambios

Todos los cambios importantes del programa se anotan acá. El formato sigue
[Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/) y las versiones siguen
[Versionado Semántico](https://semver.org/lang/es/).

Lo que está en «Sin publicar» es lo que va a salir en la próxima versión. Este texto es el que se va a
mostrar en la notebook al buscar actualizaciones, así que tiene que estar escrito para quien usa el
programa (no para quien lo programa).

## [Sin publicar]

## [1.0.0] - 2026-12-11

### Cambiado

- Primera versión estable del programa, ya probada en la notebook de la bicicletería. Se instala desde
  Configuración → «Buscar actualizaciones» → «Actualizar ahora», sin perder las listas cargadas.

## [0.9.0] - 2026-12-10

### Agregado

- Buscador instantáneo por proveedor (Clides y Daniel) que ignora tildes, mayúsculas y el orden de las
  palabras, y marca lo encontrado. Cada pestaña muestra cuántos resultados hay en esa lista.
- Apretando Enter en el buscador se va bajando por los resultados, como en Excel (Shift+Enter sube).
- Precios de venta con dos recargos (40 % y 50 %) redondeados hacia arriba a la centena.
- Carga de listas nuevas eligiendo o arrastrando el Excel, con un resumen previo de lo que cambió
  (subieron, bajaron, nuevos y eliminados) y avisos si el archivo parece incorrecto.
- Opción para volver a la lista anterior.
- Configuración de recargos, redondeo y opción para mostrar el costo.
- Productos sin stock y sin precio marcados.
- Copiar un precio con un clic.
- Respaldos automáticos diarios de los datos y copia de los últimos Excel cargados.
- Se abre como una pestaña más de Chrome; si ya estaba abierto, no se duplica.
- Instalación en Windows con un solo comando: crea el ícono en el escritorio y en el menú Inicio, e
  instala Chrome si falta.
- El logo aparece junto al reloj de Windows mientras el programa está abierto: un clic lo abre y con el
  botón derecho se puede cerrar.
- Si el programa no puede arrancar, muestra una ventana que explica qué pasó y qué hacer.
- Botón «Buscar actualizaciones» en Configuración: muestra la versión nueva con sus novedades y la instala
  con «Actualizar ahora». Antes hace una copia de seguridad, y si la versión nueva no arranca vuelve sola a
  la anterior.
