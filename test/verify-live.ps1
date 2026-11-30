# Verifikasi live: apakah metode /alpha/generate masih jalan, dan apakah Provider API resmi bisa dipakai plan Go.
# Key dibaca dari -ApiKey, $env:COMMAND_CODE_API_KEY, atau ~/.commandcode/auth.json (hasil `cmd login`).
#
# Contoh:
#   powershell -ExecutionPolicy Bypass -File .\test\verify-live.ps1
#   powershell -ExecutionPolicy Bypass -File .\test\verify-live.ps1 -Model deepseek/deepseek-v4.1-flash

param(
    [string]$ApiKey,
    [string]$Model = 'deepseek/deepseek-v4.1-flash',
    [switch]$SkipProviderApi
)

$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
$Base = 'https://api.commandcode.ai'

function Resolve-Key {
    if ($ApiKey) { return $ApiKey.Trim() }
    if ($env:COMMAND_CODE_API_KEY) { return $env:COMMAND_CODE_API_KEY.Trim() }
    $p = Join-Path $env:USERPROFILE '.commandcode\auth.json'
    if (Test-Path $p) {
        $j = Get-Content $p -Raw | ConvertFrom-Json
        if ($j.apiKey) { return $j.apiKey }
    }
    throw "API key tidak ditemukan. Jalankan 'cmd login', atau set `$env:COMMAND_CODE_API_KEY, atau pakai -ApiKey."
}

function Write-Json($obj, $path) {
    $json = $obj | ConvertTo-Json -Depth 20
    [IO.File]::WriteAllText($path, $json, (New-Object Text.UTF8Encoding($false)))
}

function Invoke-Curl($url, $headers, $bodyFile, $outFile) {
    $curlArgs = @('-sS', '--no-buffer', '-o', $outFile, '-w', '%{http_code}', '-X', 'POST', $url, '-H', 'Content-Type: application/json')
    foreach ($h in $headers.GetEnumerator()) { $curlArgs += @('-H', "$($h.Key): $($h.Value)") }
    $curlArgs += @('--data-binary', "@$bodyFile")
    $code = & curl.exe @curlArgs
    return [int]$code
}

function Summarize-Alpha($file) {
    $types = @{}
    $text = ''
    $finish = $null
    $usage = $null
    $err = $null
    foreach ($line in Get-Content $file) {
        $t = $line.Trim()
        if (-not $t) { continue }
        try { $e = $t | ConvertFrom-Json } catch { continue }
        $ty = $e.type
        if (-not $ty) { $ty = 'unknown' }
        $types[$ty] = 1 + ($types[$ty] | ForEach-Object { $_ })
        if ($ty -eq 'text-delta' -and $e.text) { $text += $e.text }
        if ($ty -eq 'finish') { $finish = $e.finishReason; $usage = $e.totalUsage }
        if ($ty -eq 'error') { $err = $e.error }
    }
    return [pscustomobject]@{ Types = $types; Text = $text; FinishReason = $finish; Usage = $usage; Error = $err }
}

$key = Resolve-Key
Write-Host ("Key: {0}...{1}" -f $key.Substring(0, [Math]::Min(6, $key.Length)), $key.Substring([Math]::Max(0, $key.Length - 4)))
Write-Host ("Model uji: {0}" -f $Model)

$tmp = Join-Path $env:TEMP ("cc-verify-" + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force $tmp | Out-Null

$alphaHeaders = @{
    'Authorization'            = "Bearer $key"
    'x-command-code-version'   = '1.93.5'
    'x-cli-environment'        = 'production'
    'x-session-id'             = [guid]::NewGuid().ToString()
    'x-project-slug'           = '.'
    'x-taste-learning'         = 'false'
    'Accept'                   = 'text/event-stream'
}

$messages = @(@{ role = 'user'; content = @(@{ type = 'text'; text = 'Reply with exactly: OK' }) })
$baseParams = @{
    model      = $Model
    messages   = $messages
    tools      = @()
    system     = 'You are a test. Reply concisely.'
    max_tokens = 64
    stream     = $true
}
$config = @{
    workingDir = '.'; date = (Get-Date -Format 'yyyy-MM-dd'); environment = 'cli'; structure = @()
    isGitRepo = $false; currentBranch = ''; mainBranch = 'main'; gitStatus = ''; recentCommits = @()
}

function Test-Alpha($name, $withEffort) {
    $params = $baseParams.Clone()
    if ($withEffort) { $params['reasoning_effort'] = 'low' }
    $body = @{
        config         = $config
        memory         = ''
        taste          = $null
        skills         = $null
        permissionMode = 'standard'
        threadId       = [guid]::NewGuid().ToString()
        params         = $params
    }
    $bf = Join-Path $tmp "$name.body.json"
    $of = Join-Path $tmp "$name.out.txt"
    Write-Json $body $bf
    Write-Host ""
    Write-Host "=== $name ==="
    $code = Invoke-Curl "$Base/alpha/generate" $alphaHeaders $bf $of
    Write-Host "HTTP $code"
    if ($code -ne 200) {
        Get-Content $of -Raw | ForEach-Object { $_.Substring(0, [Math]::Min(600, $_.Length)) }
        return
    }
    $s = Summarize-Alpha $of
    Write-Host ("events: " + (($s.Types.GetEnumerator() | Sort-Object Name | ForEach-Object { "$($_.Name)=$($_.Value)" }) -join ', '))
    Write-Host ("finishReason: {0}" -f $s.FinishReason)
    Write-Host ("usage: {0}" -f ($s.Usage | ConvertTo-Json -Compress))
    Write-Host ("text: {0}" -f $s.Text.Trim())
    if ($s.Error) { Write-Host ("ERROR event: " + ($s.Error | ConvertTo-Json -Compress)) }
}

Test-Alpha 'alpha_no_effort' $false
Test-Alpha 'alpha_effort_low' $true

if (-not $SkipProviderApi) {
    $provBody = @{
        model      = $Model
        messages   = @(@{ role = 'user'; content = 'Reply with exactly: OK' })
        max_tokens = 64
        stream     = $false
    }
    $bf = Join-Path $tmp 'provider.body.json'
    $of = Join-Path $tmp 'provider.out.txt'
    Write-Json $provBody $bf
    Write-Host ""
    Write-Host "=== provider_api (/provider/v1/chat/completions) ==="
    $code = Invoke-Curl "$Base/provider/v1/chat/completions" @{ 'Authorization' = "Bearer $key" } $bf $of
    Write-Host "HTTP $code"
    Get-Content $of -Raw | ForEach-Object { $_.Substring(0, [Math]::Min(700, $_.Length)) }
}

Write-Host ""
Write-Host "File mentah: $tmp"
