FROM python:3.11-slim

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1

WORKDIR /app
COPY . .

RUN pip install --no-cache-dir grpcio grpcio-tools

# Generate Python stubs alongside the client for easy imports
RUN python -m grpc_tools.protoc \
    -I proto \
    --python_out=clients/python \
    --grpc_python_out=clients/python \
    proto/calculator.proto

ENV GRPC_SERVER_ADDR=localhost:50051

CMD ["python", "clients/python/client.py"]


