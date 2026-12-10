# Prueba del instalador en Windows (la corre la integracion continua en una maquina Windows real).
#
#   powershell -File scripts/probar-instalador.ps1 -Programa dist/CiclesMerlone.exe
#
# Publica el programa en una carpeta (como si fuera GitHub), lo instala en una carpeta temporal,
# verifica accesos directos, arranque, reinstalacion con el programa abierto, descarga danada y
# desinstalacion. Este archivo tambien va en ASCII (ver scripts/instalar.ps1).

param(
    [Parameter(Mandatory)] [string]$Programa
)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version 2.0

$raiz = Join-Path ([IO.Path]::GetTempPath()) ("prueba-instalador-" + [guid]::NewGuid())
$origen = Join-Path $raiz 'publicacion'
$destino = Join-Path $raiz 'instalado'
$exe = Join-Path $destino 'CiclesMerlone.exe'
$archivo = 'CiclesMerlone-windows-amd64.exe'
$accesos = @(
    (Join-Path ([Environment]::GetFolderPath('Desktop')) 'Cicles Merlone.lnk'),
    (Join-Path ([Environment]::GetFolderPath('Programs')) 'Cicles Merlone.lnk')
)
$salud = 'http://127.0.0.1:8423/api/salud'
$instalador = [scriptblock]::Create((Get-Content -Raw -LiteralPath (Join-Path $PSScriptRoot 'instalar.ps1')))

function Afirmar([bool]$condicion, [string]$mensaje) {
    if (-not $condicion) { throw "FALLO: $mensaje" }
    Write-Host "ok: $mensaje" -ForegroundColor Green
}

function Publicar([string]$sumaFalsa) {
    New-Item -ItemType Directory -Force -Path $origen | Out-Null
    Copy-Item -LiteralPath $Programa -Destination (Join-Path $origen $archivo) -Force
    $hash = if ($sumaFalsa) { $sumaFalsa } else { (Get-FileHash -Algorithm SHA256 (Join-Path $origen $archivo)).Hash.ToLower() }
    Set-Content -LiteralPath (Join-Path $origen 'SHA256SUMS.txt') -Value "$hash  $archivo" -Encoding Ascii
}

function Responde {
    try { return Invoke-RestMethod -Uri $salud -TimeoutSec 2 } catch { return $null }
}

function Esperar-Salud([bool]$quiero, [int]$segundos = 60) {
    for ($i = 0; $i -lt $segundos * 2; $i++) {
        $r = Responde
        if ([bool]$r -eq $quiero) { return $r }
        Start-Sleep -Milliseconds 500
    }
    throw "FALLO: el programa $(if ($quiero) { 'no arranco' } else { 'no se cerro' })"
}

function Instalar([hashtable]$opciones) {
    $global:LASTEXITCODE = $null
    & $instalador @opciones
    return $global:LASTEXITCODE
}

try {
    # Ningun resto de una corrida anterior.
    foreach ($a in $accesos) { Remove-Item -LiteralPath $a -Force -ErrorAction SilentlyContinue }

    Write-Host '--- Instalacion nueva'
    Publicar
    $codigo = Instalar @{ Origen = $origen; Destino = $destino; SinChrome = $true; SinAbrir = $true }
    Afirmar ($codigo -eq 0) 'el instalador termina bien'
    Afirmar (Test-Path -LiteralPath $exe) 'el programa queda instalado'
    Afirmar ((Get-FileHash $exe).Hash -eq (Get-FileHash $Programa).Hash) 'es el programa publicado'
    Afirmar (-not (Test-Path (Join-Path $destino '*.tmp'))) 'no quedan archivos temporales'
    $shell = New-Object -ComObject WScript.Shell
    foreach ($a in $accesos) {
        Afirmar (Test-Path -LiteralPath $a) "existe el acceso directo $a"
        Afirmar ($shell.CreateShortcut($a).TargetPath -eq $exe) 'el acceso directo apunta al programa'
    }
    $info = (Get-Item -LiteralPath $exe).VersionInfo
    Afirmar ($info.ProductName -eq 'Cicles Merlone') "el programa lleva su nombre y version ($($info.ProductVersion))"

    Write-Host '--- Arranque'
    Start-Process -FilePath $exe -ArgumentList '-sin-navegador' -WorkingDirectory $destino
    $r = Esperar-Salud $true
    Afirmar ($r.app -eq 'cicles-merlone') "el programa responde (version $($r.version))"
    Afirmar (Test-Path (Join-Path $destino 'datos\cicles-merlone.db')) 'los datos quedan junto al programa'

    Write-Host '--- Segunda apertura con el programa abierto'
    $segundo = Start-Process -FilePath $exe -ArgumentList '-sin-navegador' -PassThru
    Afirmar ($segundo.WaitForExit(15000)) 'la segunda apertura termina sola (no duplica el programa)'
    Afirmar ($null -ne (Responde)) 'el primero sigue funcionando'

    Write-Host '--- Reinstalacion con el programa abierto'
    $codigo = Instalar @{ Origen = $origen; Destino = $destino; SinChrome = $true; SinAbrir = $true }
    Afirmar ($codigo -eq 0) 'el instalador termina bien'
    Esperar-Salud $false 15 | Out-Null
    Afirmar $true 'el instalador cerro el programa para reemplazarlo'
    Afirmar (Test-Path (Join-Path $destino 'datos\cicles-merlone.db')) 'los datos se conservan'

    Write-Host '--- Descarga danada'
    Publicar ('0' * 64)
    $antes = (Get-FileHash $exe).Hash
    $codigo = Instalar @{ Origen = $origen; Destino = $destino; SinChrome = $true; SinAbrir = $true }
    Afirmar ($codigo -eq 1) 'el instalador avisa el error'
    Afirmar ((Get-FileHash $exe).Hash -eq $antes) 'el programa instalado no se toca'
    Afirmar (-not (Test-Path (Join-Path $destino '*.tmp'))) 'no quedan archivos temporales'

    Write-Host '--- Desinstalacion'
    Start-Process -FilePath $exe -ArgumentList '-sin-navegador'
    Esperar-Salud $true | Out-Null
    $codigo = Instalar @{ Destino = $destino; Desinstalar = $true }
    Afirmar ($codigo -eq 0) 'el desinstalador termina bien'
    Afirmar (-not (Test-Path -LiteralPath $exe)) 'el programa se quito'
    foreach ($a in $accesos) { Afirmar (-not (Test-Path -LiteralPath $a)) "se quito $a" }
    Afirmar (Test-Path (Join-Path $destino 'datos\cicles-merlone.db')) 'los datos se conservan'
    Afirmar ($null -eq (Responde)) 'el programa quedo cerrado'

    Write-Host ''
    Write-Host 'Todas las pruebas del instalador pasaron.' -ForegroundColor Green
} catch {
    Write-Host $_ -ForegroundColor Red
    $registro = Join-Path $destino 'datos\registros\cicles-merlone.log'
    if (Test-Path $registro) { Write-Host '--- Registro del programa'; Get-Content $registro }
    exit 1
}
