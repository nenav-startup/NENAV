# NENAV Algorithms Service (FastAPI)

Internal Python FastAPI service implementing algorithmic workloads for NENAV under [ADR 0004](../../decisions/ADR/0004-hybrid-go-core-python-algorithms.md).

- **Contract:** [`contracts/openapi/algorithms-internal.v1.yaml`](../../contracts/openapi/algorithms-internal.v1.yaml)
- **Role:** Worker-job matching/ranking and dynamic pricing estimation, called internally by the Go + Chi core backend.

## Local Development

```bash
uv sync
uv run uvicorn app.main:app --host 0.0.0.0 --port 8090 --reload
```

## Running Tests

```bash
uv run pytest
```
