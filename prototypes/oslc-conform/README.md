# oslc-conform (Go OSLC Conformance Test CLI)

Prototype next-generation OSLC conformance test CLI written in Go using [`github.com/tggo/goRDFlib`](https://github.com/tggo/goRDFlib) (pure Go, zero CGo), mimicking the CLI arguments and W3C EARL 1.0 reporting format of the [Solid Conformance Test Harness](https://github.com/solid-contrib/conformance-test-harness).

## Features
- **Solid CTH-compatible CLI flags:** `--target` / `-t`, `--output` / `-o`, `--filter` / `-f`, `--source` / `-s`, `--subjects`, `--status`, `--coverage`, `--skip-reports`, `--ignore-failures`, `--tolerable-failures`.
- **Legacy config compatibility:** `--source <suiteconfig.properties>` reads `baseUri`, `implName`, `userId`, and `pw` from existing `lyo.testsuite` property files.
- **26 ported OSLC rules** across `catalog`, `service-provider`, `shape`, and `trs` categories.
- **Standardized report outputs** (written to `--output`, default `reports/`):
  - `report.ttl` — W3C EARL 1.0 Turtle (with optional subject `doap:revision` / `doap:homepage` via `--subject-name`, `--subject-rev`, `--subject-homepage`)
  - `summary.json` — Solid-compatible JSON summary with per-level and per-category counts
  - `report.html` — self-contained HTML conformance report
- **Zero-runtime cross-platform single binaries** (Windows, Linux, macOS) from one build host.

## Usage

```bash
# List test coverage
./bin/oslc-conform-windows-amd64.exe --coverage

# Run against OSLC RefImpl CM + RM TRS using legacy suiteconfig.properties
./bin/oslc-conform-windows-amd64.exe \
  --source org.eclipse.lyo.testsuite.server/config/refimpl2020/cm/suiteconfig.properties \
  --trs http://127.0.0.1:8800/services/trs \
  --auth admin:admin \
  --output reports/refimpl
```

## Cross-Compilation

```bash
GOOS=windows GOARCH=amd64 go build -o bin/oslc-conform-windows-amd64.exe .
GOOS=linux   GOARCH=amd64 go build -o bin/oslc-conform-linux-amd64 .
GOOS=darwin  GOARCH=arm64 go build -o bin/oslc-conform-darwin-arm64 .
```
