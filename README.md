# Web Security Lab + SecScan

## Student Information

- Name: Abdulrahman Ali
- Student Number: 23080410313

This workspace contains two deliverables:

1. `seri-3-lab/`: G1-G10 web security lab tasks
2. `secscan/`: a full-stack security scanning platform built with Go/Gin and Next.js

## Structure

```text
.
├── README.md
├── seri-3-lab/
└── secscan/
```

## Quick Start

### Lab tasks

Each task is self-contained inside its own folder. See the task-specific `rapor.md` files for the exact setup, attack, and defense steps.

### SecScan

```bash
cd secscan
docker-compose up --build
```

Default container endpoints:

- Frontend: `http://localhost:3000`
- Backend API: `http://localhost:8081`
- Health: `http://localhost:8081/health`

Local development without Docker still uses backend port `8080`.

## Security Notes

- SSRF protection is enforced before any scan starts.
- The scanner modules run in parallel and stream progress over SSE.
- Secrets are not hardcoded; `.env.example` files are included where relevant.
