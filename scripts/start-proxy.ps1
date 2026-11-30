# Jalankan CommandCode proxy dengan API key dari ~/.commandcode/auth.json.
#
#   powershell -ExecutionPolicy Bypass -File .\scripts\start-proxy.ps1
#   powershell -ExecutionPolicy Bypass -File .\scripts\start-proxy.ps1 -Port 9174
#
# Key tidak disimpan di repo: dibaca dari auth.json (hasil `cmd login`) atau -ApiKey.

param(
    [string]$ApiKey,
    [int]$Port = 9173,
    [string]$BindHost = '127.0.0.1'
)

$ErrorActionPreference = 'Stop'

if (-not $ApiKey) {
    $auth = Join-Path $env:USERPROFILE '.commandcode\auth.json'
    if (Test-Path $auth) {
        $ApiKey = (Get-Content $auth -Raw | ConvertFrom-Json).apiKey
    }
}
if (-not $ApiKey) {
    throw "API key tidak ditemukan. Jalankan 'cmd login', atau pakai -ApiKey."
}

$root = Split-Path $PSScriptRoot -Parent
Push-Location $root
try {
    Write-Host "CommandCode proxy -> http://${BindHost}:${Port}"
    go run . -port $Port -host $BindHost -api-key $ApiKey
}
finally {
    Pop-Location
}
