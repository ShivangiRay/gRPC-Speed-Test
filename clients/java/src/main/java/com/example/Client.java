package com.example;

import com.example.calculator.v1.AddRequest;
import com.example.calculator.v1.AddResponse;
import com.example.calculator.v1.MultiplyRequest;
import com.example.calculator.v1.MultiplyResponse;
import com.example.calculator.v1.CalculatorGrpc;
import io.grpc.ManagedChannel;
import io.grpc.ManagedChannelBuilder;

public class Client {
    public static void main(String[] args) {
        String addr = System.getenv().getOrDefault("GRPC_SERVER_ADDR", "localhost:50051");
        System.out.println("[JAVA] Connecting to " + addr);
        ManagedChannel channel = ManagedChannelBuilder.forTarget(addr).usePlaintext().build();
        try {
            CalculatorGrpc.CalculatorBlockingStub stub = CalculatorGrpc.newBlockingStub(channel);
            AddResponse addResp = stub.add(AddRequest.newBuilder().setA(1.5).setB(2.5).build());
            MultiplyResponse mulResp = stub.multiply(MultiplyRequest.newBuilder().setA(8).setB(9).build());
            System.out.println("[JAVA] Add(1.5,2.5) = " + addResp.getResult());
            System.out.println("[JAVA] Multiply(8,9) = " + mulResp.getResult());
        } finally {
            channel.shutdownNow();
        }
    }
}


