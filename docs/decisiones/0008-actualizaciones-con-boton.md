# 8. Actualizaciones con un botón y vuelta atrás automática

Fecha: 2026-12-10 · Estado: Aceptada

## Contexto

Se pidió poder actualizar el programa desde la notebook sin ayuda: un botón «Buscar actualizaciones» que
muestre la versión nueva y, al tocarlo, la descargue, la instale y recargue la página. Nada automático.
Quien lo usa no puede arreglar una actualización que salga mal.

## Decisión

- «Buscar actualizaciones» consulta la API pública de GitHub (`releases/latest`) y compara versiones
  (SemVer). Solo las versiones publicadas (`vX.Y.Z`) se actualizan; las de desarrollo no.
- «Actualizar ahora»:
  1. descarga la versión nueva **al lado** del programa (`CiclesMerlone.nuevo.exe`) y verifica su SHA-256;
     si falla, no cambia nada;
  2. hace un respaldo de la base;
  3. cierra el servidor y la base, **renombra** el programa en uso a `CiclesMerlone.anterior.exe` (Windows
     permite renombrar un programa abierto, no reemplazarlo) y pone el nuevo en su lugar;
  4. arranca el nuevo con `-reinicio` (espera a que se libere el puerto y no abre otra pestaña) y espera
     hasta 2 minutos a que responda `/api/salud` con la versión nueva;
  5. si no responde o se cierra, lo detiene, lo aparta como `CiclesMerlone.fallida.exe`, vuelve a poner el
     anterior y lo arranca.
- La interfaz sabe que el programa se reinició porque `/api/salud` informa una **instancia** distinta en
  cada arranque: si responde la versión nueva, recarga la página; si responde otra, avisa que volvió a la
  anterior.

## Consecuencias

- Una versión rota no deja la notebook sin programa: vuelve sola a la anterior.
- Las migraciones de la base deben ser compatibles hacia adelante (una versión nueva actualiza la base al
  arrancar). Antes de actualizar siempre hay un respaldo.
- El circuito se prueba de punta a punta compilando versiones reales y publicándolas en un GitHub falso,
  en Linux y en Windows (`cmd/cicles-merlone/actualizacion_test.go`).
- La consulta a GitHub usa la API sin autenticación (60 consultas por hora), más que suficiente para un
  botón manual.
