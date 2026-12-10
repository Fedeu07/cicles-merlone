# Instalador de Cicles Merlone para Windows (no pide permisos de administrador).
#
# Uso: abrir PowerShell, pegar esta linea y apretar Enter:
#
#   [Net.ServicePointManager]::SecurityProtocol = 'Tls12'; irm https://github.com/Fedeu07/cicles-merlone/releases/latest/download/instalar.ps1 | iex
#
# Que hace:
#   1. Descarga la ultima version publicada y verifica su SHA-256.
#   2. La instala en %LOCALAPPDATA%\CiclesMerlone (los datos quedan en la subcarpeta "datos").
#   3. Crea los accesos directos "Cicles Merlone" en el escritorio y en el menu Inicio.
#   4. Si falta Google Chrome, lo instala.
#   5. Abre el programa.
#
# Se puede volver a correr cuando se quiera: reinstala el programa y conserva los datos.
# Para desinstalar (conserva los datos):
#
#   & ([scriptblock]::Create((irm https://github.com/Fedeu07/cicles-merlone/releases/latest/download/instalar.ps1))) -Desinstalar
#
# IMPORTANTE para quien lo modifique: este archivo tiene que quedar en ASCII (sin tildes ni enies).
# Windows PowerShell 5.1 descarga y lee el texto como si fuera de otra codificacion y las tildes se
# rompen. La integracion continua lo revisa. Ver docs/instalacion-y-actualizaciones.md.

param(
    # De donde se baja el programa: URL de la publicacion o una carpeta (para las pruebas).
    [string]$Origen = 'https://github.com/Fedeu07/cicles-merlone/releases/latest/download',
    # Donde se instala.
    [string]$Destino = (Join-Path $env:LOCALAPPDATA 'CiclesMerlone'),
    # No instalar Chrome aunque falte.
    [switch]$SinChrome,
    # No abrir el programa al terminar.
    [switch]$SinAbrir,
    # Quitar el programa y los accesos directos (los datos se conservan).
    [switch]$Desinstalar
)

& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue' # la barra de progreso hace muy lenta la descarga
    Set-StrictMode -Version 2.0

    $nombre = 'Cicles Merlone'
    $exe = Join-Path $Destino 'CiclesMerlone.exe'
    $archivo = 'CiclesMerlone-windows-amd64.exe'
    $puerto = 8423

    # Accesos directos: escritorio y menu Inicio.
    function Rutas-Accesos {
        foreach ($carpeta in 'Desktop', 'Programs') {
            $ruta = [Environment]::GetFolderPath($carpeta)
            if (-not $ruta) { throw "Windows no informa la carpeta $carpeta." }
            Join-Path $ruta "$nombre.lnk"
        }
    }

    function Paso([string]$texto) { Write-Host ''; Write-Host "> $texto" -ForegroundColor Cyan }
    function Bien([string]$texto) { Write-Host "  $texto" -ForegroundColor Green }
    function Atencion([string]$texto) { Write-Host "  $texto" -ForegroundColor Yellow }

    # Reintenta unos segundos: el antivirus puede tener el archivo tomado un momento.
    function Reintentar([scriptblock]$accion) {
        for ($i = 1; ; $i++) {
            try { & $accion; return }
            catch { if ($i -ge 20) { throw } ; Start-Sleep -Milliseconds 500 }
        }
    }

    function Descargar([string]$que, [string]$destino) {
        if ($Origen -match '^https?://') {
            Invoke-WebRequest -UseBasicParsing -Uri "$Origen/$que" -OutFile $destino
        } else {
            Copy-Item -LiteralPath (Join-Path $Origen $que) -Destination $destino -Force
        }
    }

    # Cierra el programa si esta abierto (primero le pide que se cierre solo).
    function Cerrar-Programa {
        try {
            Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:$puerto/api/sistema/cerrar" `
                -Headers @{ 'X-Cicles-Merlone' = '1' } -TimeoutSec 5 | Out-Null
        } catch { }
        $carpeta = [IO.Path]::GetFullPath($Destino).TrimEnd('\') + '\'
        $propios = {
            Get-Process -ErrorAction SilentlyContinue | Where-Object {
                try { $_.Path -and $_.Path.StartsWith($carpeta, [StringComparison]::OrdinalIgnoreCase) } catch { $false }
            }
        }
        for ($i = 0; $i -lt 30 -and (& $propios); $i++) { Start-Sleep -Milliseconds 500 }
        & $propios | Stop-Process -Force -ErrorAction SilentlyContinue
        Start-Sleep -Milliseconds 500
    }

    function Buscar-Chrome {
        foreach ($base in @($env:ProgramFiles, ${env:ProgramFiles(x86)}, $env:LOCALAPPDATA)) {
            if ($base) {
                $ruta = Join-Path $base 'Google\Chrome\Application\chrome.exe'
                if (Test-Path -LiteralPath $ruta) { return $ruta }
            }
        }
        return $null
    }

    function Instalar-Chrome {
        Paso 'Instalando Google Chrome (puede tardar unos minutos)'
        $instalador = Join-Path $env:TEMP 'instalador-chrome-cicles-merlone.exe'
        try {
            Invoke-WebRequest -UseBasicParsing -Uri 'https://dl.google.com/chrome/install/latest/chrome_installer.exe' -OutFile $instalador
            $firma = Get-AuthenticodeSignature -LiteralPath $instalador
            if ($firma.Status -ne 'Valid' -or $firma.SignerCertificate.Subject -notmatch 'O=Google LLC') {
                throw 'el instalador descargado no esta firmado por Google'
            }
            Start-Process -FilePath $instalador -ArgumentList '/silent', '/install' -Wait
        } catch {
            Atencion "No se pudo instalar Chrome: $($_.Exception.Message)"
        } finally {
            Remove-Item -LiteralPath $instalador -Force -ErrorAction SilentlyContinue
        }
        if (Buscar-Chrome) {
            Bien 'Chrome instalado.'
        } else {
            Atencion 'Instala Chrome desde https://www.google.com/chrome y listo: el programa lo usa solo.'
            Atencion 'Mientras tanto se abre en el navegador que tengas.'
        }
    }

    function Crear-Acceso([string]$ruta) {
        New-Item -ItemType Directory -Force -Path (Split-Path $ruta) | Out-Null
        $shell = New-Object -ComObject WScript.Shell
        $acceso = $shell.CreateShortcut($ruta)
        $acceso.TargetPath = $exe
        $acceso.WorkingDirectory = $Destino
        $acceso.IconLocation = "$exe,0"
        $acceso.Description = 'Consulta de precios de Cicles Merlone'
        $acceso.Save()
    }

    function Desinstalar-Programa {
        Paso "Desinstalando $nombre"
        Cerrar-Programa
        foreach ($a in Rutas-Accesos) { Remove-Item -LiteralPath $a -Force -ErrorAction SilentlyContinue }
        if (Test-Path -LiteralPath $Destino) {
            Get-ChildItem -LiteralPath $Destino -Filter 'CiclesMerlone*' -File |
                ForEach-Object { Reintentar { Remove-Item -LiteralPath $_.FullName -Force } }
        }
        Bien 'Listo: se quito el programa y sus accesos directos.'
        Bien "Los datos quedaron en $(Join-Path $Destino 'datos') (se pueden borrar a mano)."
    }

    function Instalar-Programa {
        Write-Host ''
        Write-Host "  Instalador de $nombre" -ForegroundColor Cyan
        Write-Host "  Carpeta: $Destino"

        if (-not [Environment]::Is64BitOperatingSystem) {
            throw 'Este programa necesita Windows de 64 bits.'
        }

        Paso 'Descargando el programa'
        New-Item -ItemType Directory -Force -Path $Destino | Out-Null
        $descarga = Join-Path $Destino 'descarga.tmp'
        $sumas = Join-Path $Destino 'SHA256SUMS.tmp'
        try {
            Descargar $archivo $descarga
            Descargar 'SHA256SUMS.txt' $sumas
            $linea = Get-Content -LiteralPath $sumas |
                Where-Object { $_ -match ('^([0-9a-fA-F]{64})\s+\*?' + [regex]::Escape($archivo) + '\s*$') } |
                Select-Object -First 1
            if (-not $linea) { throw 'La publicacion no trae la verificacion del programa.' }
            $esperado = ($linea -split '\s+')[0].ToLowerInvariant()
            $real = (Get-FileHash -Algorithm SHA256 -LiteralPath $descarga).Hash.ToLowerInvariant()
            if ($real -ne $esperado) {
                throw 'La descarga llego danada (no coincide la verificacion). Volve a intentar.'
            }
            Bien 'Descarga verificada.'

            Paso 'Instalando'
            Cerrar-Programa
            Reintentar { Move-Item -LiteralPath $descarga -Destination $exe -Force }
            Unblock-File -LiteralPath $exe -ErrorAction SilentlyContinue
            Bien "Programa instalado (version $((Get-Item -LiteralPath $exe).VersionInfo.ProductVersion))."
        } finally {
            Remove-Item -LiteralPath $descarga, $sumas -Force -ErrorAction SilentlyContinue
        }

        Paso 'Creando los accesos directos'
        foreach ($a in Rutas-Accesos) { Crear-Acceso $a }
        Bien "Escritorio y menu Inicio: '$nombre'."

        if (-not $SinChrome) {
            if (Buscar-Chrome) { Paso 'Google Chrome'; Bien 'Ya esta instalado.' } else { Instalar-Chrome }
        }

        if (-not $SinAbrir) {
            Paso "Abriendo $nombre"
            Start-Process -FilePath $exe -WorkingDirectory $Destino
            Bien 'Se abre como una pestana de Chrome.'
        }

        Write-Host ''
        Write-Host "  Listo. Para abrirlo, usa el icono '$nombre' del escritorio." -ForegroundColor Green
        Write-Host '  Ya podes cerrar esta ventana.' -ForegroundColor Green
        Write-Host ''
    }

    try {
        if ($Desinstalar) { Desinstalar-Programa } else { Instalar-Programa }
        $global:LASTEXITCODE = 0
    } catch {
        Write-Host ''
        Write-Host "  No se pudo completar: $($_.Exception.Message)" -ForegroundColor Red
        Write-Host '  Revisa la conexion a internet y volve a pegar el comando.' -ForegroundColor Red
        Write-Host ''
        $global:LASTEXITCODE = 1
    }
}
