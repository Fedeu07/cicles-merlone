# Publicar, instalar y actualizar

Este documento explica el circuito completo de una versión: desde que se termina un cambio en la
computadora de desarrollo hasta que queda funcionando en la notebook de la bicicletería.

```
Computadora de desarrollo         GitHub                               Notebook (Windows)
─────────────────────────         ──────                               ──────────────────
make publicar VERSION=1.2.3  ──▶  Actions: pruebas (Linux y Windows)
  (CHANGELOG, commit, etiqueta)   compila el .exe con ícono
                                  publica en Releases:              ◀── primera vez: comando de instalación
                                    CiclesMerlone-windows-amd64.exe ◀── después: Configuración →
                                    SHA256SUMS.txt                       «Buscar actualizaciones» → «Actualizar»
                                    instalar.ps1
                                  prueba el comando de instalación
                                  en una máquina Windows
```

## 1. Publicar una versión

Requisitos: estar en `main`, sin cambios pendientes, con todo subido a GitHub y con las novedades anotadas
en la sección «Sin publicar» de [`CHANGELOG.md`](../CHANGELOG.md).

```bash
make publicar VERSION=1.2.3
```

El comando ([`scripts/publicar.sh`](../scripts/publicar.sh)):

1. Revisa que todo esté en orden y que la versión sea mayor que la última publicada.
2. Corre `make check` (todas las pruebas).
3. Pasa las novedades de «Sin publicar» a una sección `## [1.2.3] - fecha` del CHANGELOG.
4. Hace el commit `chore: publicar v1.2.3`, crea la etiqueta `v1.2.3` y sube las dos cosas a GitHub.

Al llegar la etiqueta, GitHub Actions ([`publicar.yml`](../.github/workflows/publicar.yml)):

1. Vuelve a correr **toda** la integración continua, incluidas las pruebas en una máquina Windows real.
2. Compila el programa para Windows (con ícono, datos de versión y sin ventana de consola) y para Linux.
3. Crea la publicación `v1.2.3` en [Releases](https://github.com/Fedeu07/cicles-merlone/releases) con:
   - `CiclesMerlone-windows-amd64.exe`: el programa para la notebook;
   - `cicles-merlone-linux-amd64`: el programa para Linux;
   - `instalar.ps1`: el instalador;
   - `SHA256SUMS.txt`: la verificación de cada archivo;
   - como descripción, las novedades del CHANGELOG (es lo que se ve en la notebook al buscar actualizaciones).
4. En otra máquina Windows, corre **el mismo comando de instalación** que se usa en la notebook y comprueba
   que el programa queda funcionando con la versión recién publicada.

Cuando se instala en la notebook, se anota en el [historial](#historial-en-la-notebook) cómo resultó.

Tarda unos 10 a 15 minutos. Si algo falla, no se publica nada (o la última prueba avisa) y llega un mail de
GitHub. Las novedades se escriben para quien usa el programa: «se puede…», «ahora muestra…».

**Números de versión** ([SemVer](https://semver.org/lang/es/)): `PARCHE` (1.2.**3**) para arreglos,
`MENOR` (1.**3**.0) para funciones nuevas, `MAYOR` (**2**.0.0) para cambios grandes.

## 2. Instalar en la notebook (primera vez)

Requisitos: Windows 10 u 11 de 64 bits con internet. No hace falta ser administrador ni instalar nada antes.

1. Abrir **PowerShell**: botón Inicio → escribir `powershell` → abrir «Windows PowerShell».
2. Pegar esta línea (clic derecho pega) y apretar Enter:

   ```powershell
   [Net.ServicePointManager]::SecurityProtocol = 'Tls12'; irm https://github.com/Fedeu07/cicles-merlone/releases/latest/download/instalar.ps1 | iex
   ```

3. Esperar el mensaje «Listo». El programa se abre solo en Chrome.

Qué hace el instalador ([`scripts/instalar.ps1`](../scripts/instalar.ps1)):

- Descarga la última versión publicada y **verifica su SHA-256** antes de instalarla.
- La instala en `%LOCALAPPDATA%\CiclesMerlone` (por ejemplo `C:\Users\Ana\AppData\Local\CiclesMerlone`).
  Los datos quedan en la subcarpeta `datos`.
- Crea el acceso directo **Cicles Merlone** (con el logo) en el escritorio y en el menú Inicio.
- Si falta Google Chrome, lo descarga de Google, comprueba que esté firmado por Google y lo instala.
- Abre el programa.

Se puede volver a correr cuando se quiera (por ejemplo, si se borró el acceso directo): reinstala la última
versión y **conserva los datos**. Si el programa estaba abierto, lo cierra antes.

La primera línea (`SecurityProtocol = 'Tls12'`) asegura que PowerShell use una conexión segura que GitHub
acepte, incluso en un Windows 10 viejo.

## 3. Uso diario en Windows

- Se abre con el ícono **Cicles Merlone** del escritorio: aparece como una pestaña más de Chrome.
- Mientras está abierto, el logo aparece **junto al reloj de Windows** (a veces dentro de la flechita `^`).
  Un clic lo vuelve a abrir en Chrome; con el botón derecho están «Abrir Cicles Merlone» y «Cerrar el
  programa».
- Si se abre el ícono del escritorio con el programa ya abierto, no se duplica: solo agrega la pestaña.
- Si no puede arrancar (por ejemplo, otro programa ocupa su puerto), muestra una ventana con el problema
  y qué hacer.

## 4. Actualizar desde la notebook

En el programa: **Configuración** (engranaje) → sección **Actualizaciones**:

1. **Buscar actualizaciones**: consulta GitHub. Muestra «Tenés la última versión» o la versión nueva con
   sus novedades.
2. **Actualizar ahora**. El programa:
   1. descarga la versión nueva al lado de la actual y **verifica su SHA-256** (si llega dañada, avisa y no
      cambia nada);
   2. hace un **respaldo** de los datos (`datos/respaldos/`);
   3. se cierra, pone la versión nueva en lugar de la anterior (que queda como
      `CiclesMerlone.anterior.exe`) y la arranca;
   4. la pestaña de Chrome espera y **se recarga sola** con la versión nueva, y avisa «Listo».
3. Si la versión nueva **no arranca** en 2 minutos, el programa **vuelve solo a la anterior** (la nueva
   queda apartada como `CiclesMerlone.fallida.exe`) y la pantalla avisa que no se pudo actualizar. Todo
   sigue funcionando como antes.

Si la base de datos necesita cambios, la versión nueva los aplica sola al arrancar (migraciones).

Nada se actualiza solo: siempre lo decide quien usa el programa. Las versiones de desarrollo (compiladas
con `make build`) no se actualizan: muestran «Esta es una versión de desarrollo».

Los detalles técnicos están en [`internal/actualizacion`](../internal/actualizacion) y en la
[decisión 0008](decisiones/0008-actualizaciones-con-boton.md).

## 5. Si algo sale mal

| Problema | Qué hacer |
| --- | --- |
| El comando de instalación dice «No se pudo completar» | Revisar internet y volver a pegarlo. Si dice que la descarga llegó dañada, volver a intentar más tarde. |
| Windows Defender o SmartScreen bloquea el programa | El programa no tiene firma digital paga. En el aviso: «Más información» → «Ejecutar de todas formas». Si Defender lo pone en cuarentena: Seguridad de Windows → Protección contra virus → Historial de protección → Restaurar. |
| Chrome no se instaló solo | Instalarlo desde <https://www.google.com/chrome>; el programa lo usa solo. Mientras tanto se abre en el navegador predeterminado. |
| Ventana «otro programa está usando el puerto» | Reiniciar la computadora. |
| La actualización falló y volvió a la versión anterior | Avisar para revisar el registro (`datos\registros\cicles-merlone.log`). |
| Se perdió el acceso directo | Volver a correr el comando de instalación (conserva los datos). |

## 6. Restaurar un respaldo de los datos

Los respaldos están en `%LOCALAPPDATA%\CiclesMerlone\datos\respaldos` (uno cada ~20 horas y uno antes de
cada actualización; se guardan los últimos 10).

1. Cerrar el programa (clic derecho en el logo junto al reloj → «Cerrar el programa»).
2. Copiar el respaldo elegido (`cicles-merlone-AAAAMMDD-HHMMSS.db`) sobre `datos\cicles-merlone.db`.
3. Volver a abrir el programa.

Para volver a la **lista anterior** de un proveedor no hace falta esto: está en Configuración → «Volver a la
lista anterior».

## 7. Volver a una versión anterior del programa

Después de una actualización, la versión previa queda en `CiclesMerlone.anterior.exe`. Para volver a ella:
cerrar el programa, renombrar `CiclesMerlone.exe` a otro nombre y `CiclesMerlone.anterior.exe` a
`CiclesMerlone.exe`, y abrirlo. Lo más simple, si el problema es de la versión publicada, es publicar una
versión nueva con el arreglo.

## 8. Desinstalar

En PowerShell:

```powershell
[Net.ServicePointManager]::SecurityProtocol = 'Tls12'; & ([scriptblock]::Create((irm https://github.com/Fedeu07/cicles-merlone/releases/latest/download/instalar.ps1))) -Desinstalar
```

Quita el programa y los accesos directos. **Los datos se conservan** en `%LOCALAPPDATA%\CiclesMerlone\datos`
(se pueden borrar a mano).

## Cómo se prueba todo esto

- `make test-go` compila dos versiones reales del programa, publica la nueva en un GitHub falso y la instala
  con la API del botón: verifica que se reemplace, que arranque, que el viejo termine y que se haga el
  respaldo. Otra prueba publica una versión rota y verifica que vuelva sola a la anterior
  (`cmd/cicles-merlone/actualizacion_test.go`).
- `make e2e` prueba en Chrome la búsqueda de actualizaciones, las novedades y el aviso de descarga dañada.
- La integración continua corre las pruebas de Go **en Windows** (incluida la actualización real, con el
  reemplazo del programa en uso) y [`scripts/probar-instalador.ps1`](../scripts/probar-instalador.ps1) con
  Windows PowerShell 5.1: instalación, accesos directos, arranque, segunda apertura, reinstalación con el
  programa abierto, descarga dañada y desinstalación.
- Cada publicación termina instalándose con el comando real en una máquina Windows limpia.

## Historial en la notebook

Registro de lo que se instaló en la notebook de la bicicletería y cómo resultó (la última línea es lo que
tiene instalado ahora).

| Fecha | Versión | Cómo se instaló | Resultado |
| --- | --- | --- | --- |
| 2026-12-11 | v0.9.0 | Comando de instalación en Windows PowerShell | Instalada sin errores. Se cargaron las listas reales de Clides y Daniel y la búsqueda funcionó. |
| 2026-12-11 | v1.0.0 | Configuración → «Buscar actualizaciones» → «Actualizar ahora» | Primera actualización real con el botón: descargó, se reinició sola y la pestaña se recargó con la v1.0.0. Las listas cargadas se conservaron y «Buscar actualizaciones» responde «Tenés la última versión». |
