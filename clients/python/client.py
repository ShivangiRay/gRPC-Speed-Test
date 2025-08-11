import os
import sys
import grpc

sys.path.append(os.path.dirname(__file__))
from calculator_pb2 import AddRequest, MultiplyRequest  # type: ignore
from calculator_pb2_grpc import CalculatorStub  # type: ignore


def main() -> None:
    addr = os.getenv("GRPC_SERVER_ADDR", "localhost:50051")
    print(f"[PYTHON] Connecting to {addr}")
    with grpc.insecure_channel(addr) as channel:
        stub = CalculatorStub(channel)
        add_resp = stub.Add(AddRequest(a=3.0, b=5.0))
        mul_resp = stub.Multiply(MultiplyRequest(a=6.0, b=7.0))
        print(f"[PYTHON] Add(3,5) = {add_resp.result}")
        print(f"[PYTHON] Multiply(6,7) = {mul_resp.result}")


if __name__ == "__main__":
    main()


