// k6 load test: projection latency NFR (E08-AC-1).
// Requires 10K artifacts seeded (scripts/seed-artifacts.sh) and the
// projection service running with its gRPC port exposed.
//
//   k6 run tests/load/projection_latency.js
//
// Env: PROJECTION_ADDR (default localhost:9093)
import grpc from 'k6/net/grpc';
import { check } from 'k6';

const client = new grpc.Client();
client.load(['../../api'], 'projection/v1/projection.proto');

export const options = {
  vus: 100,
  duration: '5m',
  thresholds: {
    // TRS NFR: p99 < 50ms with 10K artifacts.
    grpc_req_duration: ['p(99)<50'],
    checks: ['rate>0.99'],
  },
};

const contexts = [
  'fetch orders for the eu region',
  'parse invoices and report to billing',
  'sync users from hr system',
  'index logs for ops troubleshooting',
  'extract metrics and notify support',
];

export default () => {
  const addr = __ENV.PROJECTION_ADDR || 'localhost:9093';
  client.connect(addr, { plaintext: true });

  const res = client.invoke('projection.v1.ProjectionService/ProjectTools', {
    agent_id: `agent-${__VU}`,
    session_id: `sess-${__VU}-${__ITER}`,
    context: contexts[__ITER % contexts.length],
    budget: { max_tools: 20, max_tokens: 4000 },
  });

  check(res, {
    'status OK': (r) => r && r.status === grpc.StatusOK,
    'tools returned': (r) => r && r.message && (r.message.tools || []).length > 0,
  });

  client.close();
};

export function handleSummary(data) {
  return { 'projection_latency_summary.json': JSON.stringify(data, null, 2) };
}
