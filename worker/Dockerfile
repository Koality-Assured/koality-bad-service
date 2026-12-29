# Local training build for the Python worker. Standard library only; the
# composed runtime attaches only to the internal network.
FROM python:3.11-alpine
WORKDIR /app
COPY . .
ENTRYPOINT ["python", "-u", "worker.py"]
