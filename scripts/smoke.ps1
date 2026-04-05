$ErrorActionPreference = "Stop"

$root = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$binaryPath = Join-Path $root "bin\\go-im.exe"

if (-not (Test-Path $binaryPath)) {
  & (Join-Path $PSScriptRoot "build.ps1")
}

$listenAddr = if ($env:IM_ADDR) { $env:IM_ADDR } else { "127.0.0.1:18080" }
$port = ($listenAddr -split ":")[-1]
$baseUrl = "http://127.0.0.1:$port"
$previousAddr = $env:IM_ADDR
$env:IM_ADDR = $listenAddr
$process = $null

try {
  $process = Start-Process -FilePath $binaryPath -WorkingDirectory $root -PassThru

  $ready = $false
  for ($attempt = 0; $attempt -lt 40; $attempt++) {
    try {
      $health = Invoke-WebRequest -UseBasicParsing -Uri "$baseUrl/healthz" -TimeoutSec 2
      if ($health.StatusCode -eq 200 -and $health.Content.Trim() -eq "ok") {
        $ready = $true
        break
      }
    } catch {
    }
    Start-Sleep -Milliseconds 250
  }

  if (-not $ready) {
    throw "health check did not become ready at $baseUrl/healthz"
  }

  $info = Invoke-RestMethod -Uri "$baseUrl/infoz" -TimeoutSec 2
  if ($info.name -ne "go-im") {
    throw "unexpected infoz name: $($info.name)"
  }
  if (-not $info.version) {
    throw "infoz did not include version"
  }
  if (-not $info.commit) {
    throw "infoz did not include commit"
  }
  if (-not $info.builtAt) {
    throw "infoz did not include builtAt"
  }
} finally {
  if ($process -and -not $process.HasExited) {
    Stop-Process -Id $process.Id
    $null = $process.WaitForExit(10000)
  }

  if ($null -eq $previousAddr) {
    Remove-Item Env:IM_ADDR -ErrorAction SilentlyContinue
  } else {
    $env:IM_ADDR = $previousAddr
  }
}
