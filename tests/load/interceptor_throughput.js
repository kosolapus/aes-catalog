// k6 load test: interceptor throughput NFR (E08-AC-2).
// Requires the xk6-kafka extension:
//
//   xk6 build --with github.com/mostafa/xk6-kafka@latest
//   ./k6 run tests/load/interceptor_throughput.js
//
// Produces 1000 trace events/s for 10 minutes; consumer lag on
// agent.trace.completed must stay < 100 (assert via kafka-consumer-groups
// or the aes_kafka_consumer_lag metric after the run).
//
// Env: KAFKA_BROKERS (default localhost:9092)
import { Writer, SchemaRegistry, SCHEMA_TYPE_BYTES } from 'k6/x/kafka';
import encoding from 'k6/encoding';

const brokers = (__ENV.KAFKA_BROKERS || 'localhost:9092').split(',');
const topic = 'agent.trace.completed';

const writer = new Writer({ brokers, topic, autoCreateTopic: true });
const registry = new SchemaRegistry();

export const options = {
  scenarios: {
    sustained: {
      executor: 'constant-arrival-rate',
      rate: 1000,
      timeUnit: '1s',
      duration: '10m',
      preAllocatedVUs: 50,
      maxVUs: 200,
    },
  },
};

const tools = ['fetch_orders', 'parse_orders', 'report_orders', 'sync_users', 'index_logs'];

export default function () {
  // Minimal protobuf-compatible payload: the engine only requires
  // session_id (2) and tool_name (4) string fields, encoded by hand.
  const session = `load-${__VU}-${Math.floor(__ITER / 5)}`;
  const tool = tools[__ITER % tools.length];
  const payload = encodeTraceEvent(session, tool);

  writer.produce({
    messages: [{
      key: registry.serialize({ data: strToBytes(session), schemaType: SCHEMA_TYPE_BYTES }),
      value: registry.serialize({ data: payload, schemaType: SCHEMA_TYPE_BYTES }),
    }],
  });
}

function strToBytes(s) {
  return Array.from(new TextEncoder().encode(s));
}

// Hand-rolled protobuf encoding for TraceEvent{session_id=2, tool_name=4}.
function encodeTraceEvent(session, tool) {
  const s = new TextEncoder().encode(session);
  const t = new TextEncoder().encode(tool);
  const out = [];
  out.push((2 << 3) | 2, s.length, ...s); // field 2, wire type 2
  out.push((4 << 3) | 2, t.length, ...t); // field 4, wire type 2
  return out;
}

export function teardown() {
  writer.close();
}
