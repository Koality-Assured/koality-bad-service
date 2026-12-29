# Local training build for the Python worker. Standard library only; the
# composed runtime attaches only to the internal network. The package layout
# is preserved so the worker can run as `python -m worker.worker`.
FROM python:3.11-alpine
WORKDIR /app
COPY . /app/worker/
ENTRYPOINT ["python", "-u", "-m", "worker.worker"]
