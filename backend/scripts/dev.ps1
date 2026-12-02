param(
  [Parameter(Mandatory = $true)]
  [ValidateSet('generate', 'migrate-up', 'migrate-status', 'build', 'test', 'lint', 'run-api')]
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
