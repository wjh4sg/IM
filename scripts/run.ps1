$ErrorActionPreference = "Stop"
$env:IM_ADDR = if ($env:IM_ADDR) { $env:IM_ADDR } else { "127.0.0.1:8080" }

Set-Location $PSScriptRoot\..
go run .
