FROM node:20-alpine

WORKDIR /app
COPY clients/node/package.json clients/node/package-lock.json* ./
RUN npm ci || npm install --no-audit --no-fund

COPY . .

ENV GRPC_SERVER_ADDR=localhost:50051

CMD ["node", "clients/node/client.js"]


