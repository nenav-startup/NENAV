# NENAV Automated QA Suite

- `live_qa_suite.py`: Executes live HTTP, RBAC, IDOR, WorkPass, DPDP, Razorpay webhook signature, and 12-thread concurrent load tests against Go Core (`:8080`) and Python Algorithms (`:8001`).
- Run Go backend (`ALLOW_DEV_OTP=true ALGORITHMS_URL=http://127.0.0.1:8001 go run ./cmd/api`) and Python algorithms (`uv run uvicorn app.main:app --port 8001`), then execute:
  `python3 docs/qa/NENAV_AUTOMATED_TESTS/live_qa_suite.py`
