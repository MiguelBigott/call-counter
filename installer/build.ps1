param(
    [ValidatePattern('^\d+\.\d+\.\d+$')][string]$Version = '1.1.1',
    [string]$MakeNsis,
    [string]$GoWinres
)

$ErrorActionPreference = 'Stop'

if (-not $MakeNsis) {
    $command = Get-Command makensis.exe -ErrorAction SilentlyContinue
    if ($command) { $MakeNsis = $command.Source }
    else { $MakeNsis = Join-Path ${env:ProgramFiles(x86)} 'NSIS\makensis.exe' }
}
if (-not $GoWinres) {
    $command = Get-Command go-winres.exe -ErrorAction SilentlyContinue
    if ($command) { $GoWinres = $command.Source }
    else { $GoWinres = Join-Path (go env GOPATH) 'bin\go-winres.exe' }
}
if (-not (Test-Path -LiteralPath $MakeNsis -PathType Leaf)) {
    throw 'Instala NSIS 3 o indica la ruta de makensis.exe con -MakeNsis.'
}
if (-not (Test-Path -LiteralPath $GoWinres -PathType Leaf)) {
    throw 'Instala go-winres o indica su ruta con -GoWinres.'
}
$MakeNsis = (Resolve-Path -LiteralPath $MakeNsis).Path
$GoWinres = (Resolve-Path -LiteralPath $GoWinres).Path

$project = Split-Path -Parent $PSScriptRoot
$dist = Join-Path $project 'dist'
$app = Join-Path $dist 'CallCounter.exe'
$webViewSetup = Join-Path $dist 'MicrosoftEdgeWebview2Setup.exe'
$resource = Join-Path $project 'callcounter_windows_amd64.syso'
$goOS = $env:GOOS
$goArch = $env:GOARCH
$cgo = $env:CGO_ENABLED

Push-Location $project
try {
    New-Item -ItemType Directory -Path $dist -Force | Out-Null
    if (-not (Test-Path -LiteralPath $webViewSetup -PathType Leaf)) {
        Invoke-WebRequest -UseBasicParsing -Uri 'https://go.microsoft.com/fwlink/p/?LinkId=2124703' -OutFile $webViewSetup
    }
    $signature = Get-AuthenticodeSignature -FilePath $webViewSetup
    if ($signature.Status -ne 'Valid' -or $signature.SignerCertificate.GetNameInfo('SimpleName', $false) -ne 'Microsoft Corporation') {
        throw "La firma de Microsoft WebView2 no es válida. Revisa $webViewSetup antes de reintentar."
    }

    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    $resources = Join-Path $PSScriptRoot 'winres.json'
    & $GoWinres make --in $resources --arch amd64 --out (Join-Path $project 'callcounter') --file-version $Version --product-version $Version
    if ($LASTEXITCODE -ne 0) { throw 'Falló la compilación de los recursos de Windows.' }
    go build -trimpath -ldflags '-H=windowsgui -X main.modoEscritorio=si' -o $app .
    if ($LASTEXITCODE -ne 0) { throw 'Falló la compilación de Call Counter.' }

    $goLicense = Get-Content -Raw -LiteralPath (Join-Path (go env GOROOT) 'LICENSE')
    $licenses = @("Go`r`n`r`n$goLicense")
    $modules = go list -m -f '{{if not .Main}}{{.Path}} {{.Version}}|{{.Dir}}{{end}}' all
    if ($LASTEXITCODE -ne 0) { throw 'No se pudieron obtener las licencias de los módulos de Go.' }
    foreach ($module in $modules) {
        if (-not $module) { continue }
        $name, $directory = $module -split '\|', 2
        $licensePath = Join-Path $directory 'LICENSE'
        if (-not (Test-Path -LiteralPath $licensePath -PathType Leaf)) {
            $licensePath = Join-Path $directory 'LICENSE.md'
        }
        $license = Get-Content -Raw -LiteralPath $licensePath
        $licenses += "$name`r`n`r`n$license"
    }
    Set-Content -LiteralPath (Join-Path $dist 'LICENCIAS-TERCEROS.txt') -Value ($licenses -join "`r`n`r`n") -Encoding UTF8

    & $MakeNsis /V3 /INPUTCHARSET UTF8 "/DVERSION=$Version" (Join-Path $PSScriptRoot 'CallCounter.nsi')
    if ($LASTEXITCODE -ne 0) { throw 'Falló la compilación del instalador.' }
} finally {
    if (Test-Path -LiteralPath $resource -PathType Leaf) { Remove-Item -LiteralPath $resource }
    $env:GOOS = $goOS
    $env:GOARCH = $goArch
    $env:CGO_ENABLED = $cgo
    Pop-Location
}
