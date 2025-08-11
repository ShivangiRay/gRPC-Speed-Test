import grpc from '@grpc/grpc-js';
import protoLoader from '@grpc/proto-loader';

const PROTO_PATH = 'proto/calculator.proto';
const packageDefinition = await protoLoader.load(PROTO_PATH, {
  keepCase: true,
  longs: String,
  enums: String,
  defaults: true,
  oneofs: true,
});

const proto = grpc.loadPackageDefinition(packageDefinition);
const calculator = proto.calculator.v1;

const addr = process.env.GRPC_SERVER_ADDR || 'localhost:50051';
console.log(`[NODE] Connecting to ${addr}`);

const client = new calculator.Calculator(addr, grpc.credentials.createInsecure());

function promisify(method, request) {
  return new Promise((resolve, reject) => {
    method.call(client, request, (err, resp) => {
      if (err) return reject(err);
      resolve(resp);
    });
  });
}

async function main() {
  const addResp = await promisify(client.Add, { a: 10.0, b: 20.0 });
  const mulResp = await promisify(client.Multiply, { a: 2.5, b: 4.0 });
  console.log(`[NODE] Add(10,20) = ${addResp.result}`);
  console.log(`[NODE] Multiply(2.5,4) = ${mulResp.result}`);
}

main().catch((e) => {
  console.error(e);
  process.exit(1);
});


