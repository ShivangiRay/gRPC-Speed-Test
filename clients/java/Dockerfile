FROM maven:3.9.7-eclipse-temurin-21 AS builder

WORKDIR /app
COPY . .

RUN mvn -B -f clients/java/pom.xml -DskipTests package && \
    mkdir -p /out/classes /out/dependency && \
    cp -r clients/java/target/classes/* /out/classes/ && \
    cp -r clients/java/target/dependency/* /out/dependency/

FROM eclipse-temurin:21-jre
WORKDIR /app
COPY --from=builder /out/classes /app/classes
COPY --from=builder /out/dependency /app/dependency

ENV GRPC_SERVER_ADDR=localhost:50051

CMD ["java", "-cp", "/app/classes:/app/dependency/*", "com.example.Client"]


