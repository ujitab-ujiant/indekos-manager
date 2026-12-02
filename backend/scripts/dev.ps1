param(
  [Parameter(Mandatory = $true)]
  [ValidateSet('generate', 'migrate-up', 'migrate-status', 'sync-web', 'build', 'test', 'lint', 'run-api')]
  [string]$Target
)
# Padanan Makefile untuk Windows. Jalankan dari folder backend/.
$ErrorActionPreference = 'Stop'
switch ($Target) {
  'generate' {
    oapi-codegen -config openapi/oapi-codegen.yaml openapi/openapi.yaml
    sqlc generate
  }
  'migrate-up'     { go run ./cmd/admin migrate up }
  'migrate-status' { go run ./cmd/admin migrate status }
  'sync-web' {
    $webDist = Join-Path $PSScriptRoot "..\..\web\dist"
    $embedDist = Join-Path $PSScriptRoot "..\webembed\dist"
    if (-not (Test-Path (Join-Path $webDist "index.html"))) {
      Write-Error "web/dist/index.html belum ada; jalankan npm run build di web/ terlebih dulu."
    }
    Get-ChildItem -Path $embedDist -Force | Where-Object { $_.Name -ne '.gitkeep' } | Remove-Item -Recurse -Force
    Copy-Item -Path (Join-Path $webDist "*") -Destination $embedDist -Recurse -Force
    Write-Output "Berkas web/dist disalin ke backend/webembed/dist."
  }
  'build'          { go build ./... }
  'test' {
    if (Get-Command gcc -ErrorAction SilentlyContinue) {
      go test -race ./...
    } else {
      Write-Warning 'gcc tidak tersedia untuk -race (CGO); menjalankan go test ./... tanpa -race.'
      go test ./...
    }
  }
  'lint' {
    $unformatted = gofmt -l .
    if ($unformatted) { Write-Error "Belum diformat: $unformatted" }
    go vet ./...
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    if (Get-Command golangci-lint -ErrorAction SilentlyContinue) {
      golangci-lint run
      if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    } else {
      Write-Warning 'golangci-lint belum terpasang; hanya gofmt dan go vet dijalankan.'
    }
  }
  'run-api'        { go run ./cmd/api }
}
