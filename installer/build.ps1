param([string]$Iscc)

$ErrorActionPreference = 'Stop'

if (-not $Iscc) {
    $command = Get-Command ISCC.exe -ErrorAction SilentlyContinue
    if ($command) {
        $Iscc = $command.Source
    } else {
        $Iscc = Join-Path ${env:ProgramFiles(x86)} 'Inno Setup 6\ISCC.exe'
    }
}
if (-not (Test-Path -LiteralPath $Iscc -PathType Leaf)) {
    throw 'Instala Inno Setup 6 o indica la ruta de ISCC.exe con -Iscc.'
}
$Iscc = (Resolve-Path -LiteralPath $Iscc).Path
$project = Split-Path -Parent $PSScriptRoot
$dist = Join-Path $project 'dist'
$app = Join-Path $dist 'CallCounter.exe'
$script = Join-Path $PSScriptRoot 'CallCounter.iss'
$goOS = $env:GOOS
$goArch = $env:GOARCH
$cgo = $env:CGO_ENABLED

Push-Location $project
try {
    New-Item -ItemType Directory -Path $dist -Force | Out-Null
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    go build -trimpath -ldflags '-H=windowsgui -X main.modoEscritorio=si' -o $app .
    if ($LASTEXITCODE -ne 0) { throw 'Falló la compilación de Call Counter.' }

    & $Iscc '/Qp' $script
    if ($LASTEXITCODE -ne 0) { throw 'Falló la compilación del instalador.' }
} finally {
    $env:GOOS = $goOS
    $env:GOARCH = $goArch
    $env:CGO_ENABLED = $cgo
    Pop-Location
}
