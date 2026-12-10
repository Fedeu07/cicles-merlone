# 7. Publicación en GitHub Releases e instalador de un comando

Fecha: 2026-12-10 · Estado: Aceptada

## Contexto

La notebook no tiene herramientas de desarrollo y la usa gente que no es técnica. Hace falta una forma
sencilla y segura de instalar el programa la primera vez, y un lugar de donde bajar cada versión nueva.

## Decisión

- Las versiones se publican en **GitHub Releases** del repositorio (público). Una versión se publica con
  `make publicar VERSION=X.Y.Z`, que actualiza el CHANGELOG, crea la etiqueta y la sube; GitHub Actions
  corre todas las pruebas, compila y arma la publicación con el programa, el instalador y un archivo
  `SHA256SUMS.txt`. Las novedades de la versión salen del CHANGELOG.
- La instalación es **un comando de PowerShell** (`irm …/instalar.ps1 | iex`) que se pega una sola vez. Instala
  en la carpeta del usuario (`%LOCALAPPDATA%\CiclesMerlone`), **sin permisos de administrador**, verifica el
  SHA-256, crea los accesos directos y, si falta, instala Chrome (verificando la firma de Google).
- El instalador se escribe en **ASCII** y es compatible con Windows PowerShell 5.1, que es el que trae
  Windows 10.
- No se usa un instalador `.msi` ni firma de código paga.

## Consecuencias

- Instalar, reinstalar y desinstalar es el mismo script; reinstalar conserva los datos.
- Sin firma de código, Windows Defender podría desconfiar del programa (ver qué hacer en
  [instalacion-y-actualizaciones.md](../instalacion-y-actualizaciones.md#5-si-algo-sale-mal)). Al descargarse
  con PowerShell no lleva la marca de «descargado de internet», así que SmartScreen normalmente no pregunta.
- Cada publicación se prueba instalándola con el comando real en una máquina Windows limpia de GitHub.
- La verificación SHA-256 protege de descargas dañadas; la confianza en el contenido es la confianza en la
  cuenta de GitHub del proyecto.
