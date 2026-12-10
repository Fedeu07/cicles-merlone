# 6. Programa de Windows con ícono junto al reloj

Fecha: 2026-12-10 · Estado: Aceptada

## Contexto

En la notebook el programa se abre con un ícono del escritorio y se usa desde Chrome. Un programa de consola
dejaría una ventana negra abierta que se puede cerrar sin querer; sin ninguna ventana, en cambio, no hay
forma de ver si está abierto ni de cerrarlo, y si falla al arrancar no se entera nadie.

## Decisión

- El `.exe` se compila **sin consola** (`-H windowsgui`) y con **recursos de Windows**: el logo como ícono,
  nombre, descripción y versión (generados con `go-winres` en `make build-windows`).
- Mientras corre, muestra el logo **junto al reloj** (biblioteca `fyne.io/systray`, en Go puro, solo en
  Windows): un clic abre la interfaz y el menú tiene «Abrir Cicles Merlone» y «Cerrar el programa». El ícono
  aparece recién cuando el programa ya atiende, así que una segunda apertura (que solo agrega la pestaña)
  no lo muestra.
- Si no puede arrancar, muestra una **ventana de error** (`MessageBox` de Windows) con el problema en
  palabras simples, qué hacer y dónde está el registro.
- El ícono `.ico` se genera a partir de `assets/marca/logo.png` (`make iconos`) y se guarda en el
  repositorio, porque lo usan tanto el `.exe` como la bandeja.

## Consecuencias

- La bandeja corre en su propio hilo; si Windows no puede mostrarla, el programa funciona igual y nunca
  queda colgado al cerrar.
- El código propio de Windows (`*_windows.go`) se revisa en cada `make lint` con `GOOS=windows`, y las
  pruebas de Go corren también en una máquina Windows en la integración continua.
- En Linux no hay ícono: el programa se cierra desde la interfaz o con `Ctrl+C`.
