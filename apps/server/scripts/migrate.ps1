param(
  [string]$Direction = "up"
)

$env:POSTGRES_DSN = $env:POSTGRES_DSN
if (-not $env:POSTGRES_DSN) {
  $env:POSTGRES_DSN = "postgres://postgres:postgres@localhost:5432/app?sslmode=disable"
}

$MIGRATIONS = Join-Path $PSScriptRoot "..\migrations"

if ($Direction -eq "up") {
  migrate -path $MIGRATIONS -database $env:POSTGRES_DSN up
} elseif ($Direction -eq "down") {
  migrate -path $MIGRATIONS -database $env:POSTGRES_DSN down 1
} else {
  Write-Host "Unknown direction: $Direction"
  exit 1
}
