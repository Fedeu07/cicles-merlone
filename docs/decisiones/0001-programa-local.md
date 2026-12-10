# 1. Programa local en Go + SQLite + Svelte

Fecha: 2026-12-10 · Estado: Aceptada

## Contexto

El programa se usa en una notebook con Windows, vieja y con pocos recursos, conectada a WiFi. No hace falta
acceso desde otros dispositivos. Se desarrolla en Linux. Tiene que ser fácil de instalar y de actualizar, y
tiene que poder crecer con funciones nuevas.

## Decisión

- Un **único ejecutable en Go** que levanta un servidor local y sirve la interfaz web embebida.
- **SQLite** en Go puro (`modernc.org/sqlite`, sin CGO) para guardar los datos, con migraciones.
- Interfaz en **Svelte 5 + TypeScript**, compilada con Vite.
- Lectura de Excel con **excelize**.

## Consecuencias

- No hay que instalar nada en la notebook: un archivo de unos 15 MB que usa unos 25 MB de memoria.
- Se compila para Windows desde Linux (`make build-windows`).
- Se descartó una página HTML sin servidor (los datos quedarían en el navegador y se perderían al borrar el
  historial) y Electron (demasiado pesado para la notebook).
- Los Excel viejos (`.xls`) no se pueden leer: los proveedores mandan `.xlsx`. Si algún día cambia, hay que
  agregar soporte.
