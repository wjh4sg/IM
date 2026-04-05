$ErrorActionPreference = "Stop"

$root = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$version = if ($env:VERSION) { $env:VERSION } else { "dev" }
$commit = if ($env:COMMIT) { $env:COMMIT } else { "unknown" }
$buildDate = if ($env:BUILD_DATE) { $env:BUILD_DATE } else { "unknown" }
$outputDir = Join-Path $root "bin"
$outputPath = Join-Path $outputDir "go-im.exe"
$ldflags = "-X go-im/internal/buildinfo.Version=$version -X go-im/internal/buildinfo.Commit=$commit -X go-im/internal/buildinfo.BuildDate=$buildDate"

New-Item -ItemType Directory -Force -Path $outputDir | Out-Null

Set-Location $root
go build -ldflags $ldflags -o $outputPath .
