# michaelis-mm

michaelis-mm computes Michaelis-Menten enzyme kinetics. Given Vmax, Km,
and substrate concentration, it returns the reaction rate and saturation
fraction. A second calculation accepts a competitive inhibitor with I and
Ki and returns the inhibited rate, apparent Km, and unchanged Vmax.

The implementation follows the classic equation v = Vmax*S/(S+Km) and the
competitive form v = Vmax*S/(S+Km*(1+I/Ki)). It exposes the double-reciprocal
Lineweaver-Burk quantities as well, so the slope and intercept can be checked
against the same rate law. This is an enzyme kinetics kernel, not a lab
information system or an order workflow.

## Run a bundled example

```bash
go run . rate --table example/hexokinase.json
```

The hexokinase example uses Km = 0.1 mM and physiological substrate
S = 0.5 mM. The rate is clearly below Vmax.

## CLI

```bash
go run . rate example/hexokinase.json
go run . inhibit example/inhibit.json
```

Invalid input is written to standard error and exits nonzero.

## HTTP service

The default command starts a service on port 8080:

```bash
go run . serve --http :8080
```

Endpoints:

```text
POST /api/rate
POST /api/inhibit
GET  /health
```

Example request:

```bash
curl -s -X POST http://127.0.0.1:8080/api/rate \
  -H 'Content-Type: application/json' \
  -d '{"vmax":50,"km":0.1,"s":0.5}'
```

Errors are returned as JSON with a machine-readable `code` and a human
message, for example `invalid_vmax`, `invalid_km`, or `invalid_substrate`.

## Build and test

```bash
go build ./...
go test ./...
```

The calculation kernel lives under `internal/`; `main.go` only wires the
CLI and HTTP entry points.
