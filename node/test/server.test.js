import test from 'node:test';
import assert from 'node:assert/strict';
import http from 'node:http';

process.env.PORT = '0';
process.env.BUILD_TIMESTAMP = '2026-01-01T00:00:00.000Z';
process.env.DEPLOY_ID = 'deploy-123';

const { server } = await import('../server.js');

test('server is listening', async () => {
  const addr = server.address();
  assert.ok(addr);
  assert.ok(addr.port > 0);
});

function request(options, body) {
  return new Promise((resolve, reject) => {
    const req = http.request(options, (res) => {
      let data = '';
      res.on('data', (chunk) => (data += chunk));
      res.on('end', () => resolve({ statusCode: res.statusCode, headers: res.headers, body: data }));
    });
    req.on('error', reject);
    if (body !== undefined) req.write(body);
    req.end();
  });
}

let baseUrl;

test('GET / returns app info with request id', async () => {
  const port = server.address().port;
  const res = await request({
    hostname: '127.0.0.1',
    port,
    path: '/',
    method: 'GET',
    headers: { 'x-request-id': 'test-req-1' },
  });
  assert.strictEqual(res.statusCode, 200);
  const body = JSON.parse(res.body);
  assert.strictEqual(body.runtime, 'Node.js');
  assert.strictEqual(body.requestId, 'test-req-1');
  assert.strictEqual(body.buildTime, '2026-01-01T00:00:00.000Z');
  assert.strictEqual(body.deployId, 'deploy-123');
  assert.strictEqual(res.headers['x-request-id'], 'test-req-1');
});

test('GET /health returns ok', async () => {
  const port = server.address().port;
  const res = await request({ hostname: '127.0.0.1', port, path: '/health', method: 'GET' });
  assert.strictEqual(res.statusCode, 200);
  const body = JSON.parse(res.body);
  assert.strictEqual(body.status, 'ok');
  assert.ok(body.requestId);
});

test('GET /version returns deploy stamp', async () => {
  const port = server.address().port;
  const res = await request({ hostname: '127.0.0.1', port, path: '/version', method: 'GET' });
  assert.strictEqual(res.statusCode, 200);
  const body = JSON.parse(res.body);
  assert.strictEqual(body.name, 'deplogram-test-node');
  assert.strictEqual(body.buildTime, '2026-01-01T00:00:00.000Z');
  assert.strictEqual(body.deployId, 'deploy-123');
  assert.ok(body.requestId);
});

test('GET /metrics returns counters', async () => {
  const port = server.address().port;
  const res = await request({ hostname: '127.0.0.1', port, path: '/metrics', method: 'GET' });
  assert.strictEqual(res.statusCode, 200);
  const body = JSON.parse(res.body);
  assert.ok(body.requests.total >= 1);
  assert.ok(body.errors);
  assert.ok(body.requestId);
});

test('GET /ready and /live return 200', async () => {
  const port = server.address().port;
  const live = await request({ hostname: '127.0.0.1', port, path: '/live', method: 'GET' });
  assert.strictEqual(live.statusCode, 200);
  const ready = await request({ hostname: '127.0.0.1', port, path: '/ready', method: 'GET' });
  assert.strictEqual(ready.statusCode, 200);
  const liveBody = JSON.parse(live.body);
  assert.strictEqual(liveBody.status, 'alive');
  const readyBody = JSON.parse(ready.body);
  assert.strictEqual(readyBody.status, 'ready');
});

test('GET /echo echoes body', async () => {
  const port = server.address().port;
  const res = await request({
    hostname: '127.0.0.1',
    port,
    path: '/echo?foo=bar',
    method: 'POST',
    headers: { 'content-type': 'application/json' },
  }, JSON.stringify({ hello: 'world' }));
  assert.strictEqual(res.statusCode, 200);
  const body = JSON.parse(res.body);
  assert.strictEqual(body.method, 'POST');
  assert.deepStrictEqual(body.body, { hello: 'world' });
  assert.strictEqual(body.query.foo, 'bar');
});

test('GET /config returns sanitized config', async () => {
  const port = server.address().port;
  const res = await request({ hostname: '127.0.0.1', port, path: '/config', method: 'GET' });
  assert.strictEqual(res.statusCode, 200);
  const body = JSON.parse(res.body);
  assert.strictEqual(body.env, 'development');
  assert.strictEqual(body.buildTimeSet, true);
  assert.strictEqual(body.deployIdSet, true);
});

test('GET /ip returns ip', async () => {
  const port = server.address().port;
  const res = await request({ hostname: '127.0.0.1', port, path: '/ip', method: 'GET' });
  assert.strictEqual(res.statusCode, 200);
  const body = JSON.parse(res.body);
  assert.ok(body.ip);
  assert.ok(body.requestId);
});

test('GET unknown path returns 404', async () => {
  const port = server.address().port;
  const res = await request({ hostname: '127.0.0.1', port, path: '/nope', method: 'GET' });
  assert.strictEqual(res.statusCode, 404);
  const body = JSON.parse(res.body);
  assert.strictEqual(body.error, 'not found');
  assert.ok(body.requestId);
});

test('OPTIONS preflight returns 204 with CORS headers', async () => {
  const port = server.address().port;
  const res = await request({
    hostname: '127.0.0.1',
    port,
    path: '/health',
    method: 'OPTIONS',
  });
  assert.strictEqual(res.statusCode, 204);
  assert.ok(res.headers['access-control-allow-origin']);
});

test.after(() => {
  server.close();
});
