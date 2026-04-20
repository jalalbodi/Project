# SecScan

SecScan is a local security scanning platform with a Gin backend and a Next.js App Router frontend.

## Features

- `POST /api/scan` to start a scan
- `GET /api/scan/:id` to fetch the full JSON report
- `GET /api/scan/:id/stream` for live SSE updates
- `GET /api/scan/:id/report.pdf` for PDF export
- SSRF-safe target validation
- seven parallel scanner modules

## Modules

1. `ports`
2. `headers`
3. `tls`
4. `fuzz`
5. `xss`
6. `sqli`
7. `cve`

## Architecture

```text
secscan/
├── backend/
│   ├── main.go
│   └── internal/
│       ├── api/
│       ├── scanner/
│       └── utils/
├── frontend/
│   ├── app/
│   ├── components/
│   └── lib/
├── docker-compose.yml
└── examples/
```

## Run With Docker

```bash
docker-compose up --build
```

Default Docker endpoints:

- Frontend: `http://localhost:3000`
- Backend API: `http://localhost:8081`
- Health: `http://localhost:8081/health`

The backend host port is configurable through `SECSCAN_BACKEND_PORT` and defaults to `8081` to avoid common local Windows port collisions.

## Run In Development

Backend:

```bash
cd backend
go mod tidy
go run .
```

Frontend:

```bash
cd frontend
npm install
npm run dev
```

Development mode uses backend port `8080`.

## SSRF Protection

Before a scan starts, the backend:

- normalizes the URL
- resolves DNS
- blocks private, loopback, and link-local ranges
- re-validates redirect targets
- pins low-level non-HTTP network checks to previously validated IPs

Blocked ranges:

- `127.0.0.0/8`
- `10.0.0.0/8`
- `172.16.0.0/12`
- `192.168.0.0/16`
- `169.254.0.0/16`
- `::1/128`
- `fc00::/7`
- `fe80::/10`

## Example API Usage

Start a scan:

```bash
curl -X POST http://localhost:8080/api/scan \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com"}'
```

Fetch a report:

```bash
curl http://localhost:8080/api/scan/<scan_id>
```

Export a PDF:

```bash
curl -OJ http://localhost:8080/api/scan/<scan_id>/report.pdf
```
