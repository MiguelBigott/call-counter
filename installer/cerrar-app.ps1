$ErrorActionPreference = 'Stop'

try {
    $target = $env:CALL_COUNTER_UPGRADE_EXE
    foreach ($process in (Get-Process -Name CallCounter -ErrorAction SilentlyContinue)) {
        if ($process.Path -ine $target -or $process.HasExited) { continue }

        if ($process.MainWindowHandle -ne 0) {
            $null = $process.CloseMainWindow()
        } else {
            # La versión anterior ejecutaba el servidor sin una ventana propia.
            Stop-Process -InputObject $process
        }

        if (-not $process.WaitForExit(5000)) { exit 1 }
    }
} catch {
    exit 1
}
