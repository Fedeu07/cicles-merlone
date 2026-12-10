# 4. Entorno de desarrollo en Docker

Fecha: 2026-12-10 · Estado: Aceptada

## Contexto

Se pidió no llenar la computadora de desarrollo de herramientas y que todo funcione en un entorno aislado.

## Decisión

Todas las herramientas (Go, Node, Chromium para pruebas) viven en una imagen de Docker. El `Makefile` es la
única puerta de entrada: cada comando corre dentro del contenedor con el usuario de la computadora. La
integración continua de GitHub usa los mismos comandos con `NATIVO=1`.

## Consecuencias

- Requisito único para desarrollar: Docker y make.
- El primer `make entorno` tarda unos minutos; después es rápido gracias a las cachés en volúmenes.
- El ejecutable compilado es estático y corre directamente en la computadora, fuera del contenedor.
