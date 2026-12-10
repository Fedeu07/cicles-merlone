# 2. Al cargar una lista se reemplaza completa

Fecha: 2026-12-10 · Estado: Aceptada

## Contexto

Entre una lista y la siguiente, los proveedores cambian precios, nombres, el orden, agregan y quitan
productos. Los códigos de Clides se repiten y Daniel no usa códigos, así que no hay una forma confiable de
saber que «este producto» es «aquel».

## Decisión

Cada carga **reemplaza la lista completa** del proveedor. La comparación con la lista anterior (subieron,
bajaron, nuevos, ya no están) se hace por nombre normalizado y es **solo informativa**. La carga es en dos
pasos: primero se previsualiza (sin tocar nada) y después se confirma. Se conservan las últimas 5 cargas
para poder volver atrás.

## Consecuencias

- La lista en pantalla es siempre exactamente la del proveedor.
- Si un producto cambia de nombre, en el resumen aparece como «nuevo» y «ya no está». Es aceptable porque no
  afecta los precios.
- Un error al cargar se corrige con «Volver a la lista anterior».
