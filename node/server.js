const http = require('http');
const pkg = require('./package.json');

const PORT = process.env.PORT || 8080;
const APP_NAME = pkg.name;
const VERSION = pkg.version;
const RUNTIME = 'Node.js';
const BUILD_TIME = process.env.BUILD_TIMESTAMP || new Date().toISOString();
const DEPLOY_ID = process.env.DEPLOY_ID || null;
const NODE_ENV = process.env.NODE_ENV || 'development';

function now() {
  return new Date().toISOString();
}

function clientIP(req) {
  let ip = req.headers['x-forwarded-for'] || req.headers['x-real-ip'] || '';
  if (!ip && req.socket && req.socket.remoteAddress) ip = req.socket.remoteAddress;
  if (!ip) return 'unknown';
  if (ip.startsWith('[')) {
    const end = ip.indexOf(']');
    return end >= 0 ? ip.slice(1, end) : ip;
  }
  const parts = ip.split(',');
  ip = parts[0].trim();
  const lastColon = ip.lastIndexOf(':');
  if (lastColon >= 0) {
    const before = ip.slice(0, lastColon);
    const after = ip.slice(lastColon + 1);
    if (/^\d+$/.test(after) && before.indexOf(':') === -1) {
      ip = before;
    }
  }
  return ip || 'unknown';
}

function readBody(req) {
  return new Promise((resolve) => {
    const chunks = [];
    req.on('data', (chunk) => chunks.push(chunk));
    req.on('end', () => {
      const raw = Buffer.concat(chunks).toString();
      let parsed = {};
      try {
        parsed = raw ? JSON.parse(raw) : {};
      } catch (_) {
        parsed = { raw };
      }
      resolve(parsed);
    });
  });
}

function sendJSON(res, status, obj) {
  const body = JSON.stringify(obj, null, 2);
  res.writeHead(status, { 'Content-Type': 'application/json', 'Content-Length': Buffer.byteLength(body) });
  res.end(body);
}

const server = http.createServer(async (req, res) => {
  const url = new URL(req.url, `http://${req.headers.host}`);
  const pathname = url.pathname;
  const method = req.method;
  const query = Object.fromEntries(url.searchParams);
  const headers = req.headers || {};

  if (pathname === '/') {
    return sendJSON(res, 200, {
      message: 'Node.js Test App',
      runtime: RUNTIME,
      version: VERSION,
      nodeVersion: process.version,
      platform: process.platform,
      path: pathname,
      method,
      timestamp: now(),
      buildTime: BUILD_TIME,
      deployId: DEPLOY_ID,
    });
  }

  if (pathname === '/health') {
    return sendJSON(res, 200, {
      status: 'ok',
      runtime: RUNTIME,
      version: VERSION,
      timestamp: now(),
    });
  }

  if (pathname === '/version') {
    return sendJSON(res, 200, {
      name: APP_NAME,
      version: VERSION,
      runtime: RUNTIME,
      nodeVersion: process.version,
      platform: process.platform,
      buildTime: BUILD_TIME,
      deployId: DEPLOY_ID,
      env: NODE_ENV,
    });
  }

  if (pathname === '/echo') {
    const body = await readBody(req);
    return sendJSON(res, 200, {
      method,
      path: pathname,
      query,
      headers,
      body,
      ip: clientIP(req),
    });
  }

  if (pathname === '/config') {
    return sendJSON(res, 200, {
      port: String(PORT),
      env: NODE_ENV,
      buildTimeSet: BUILD_TIME ? true : false,
      deployIdSet: DEPLOY_ID ? true : false,
      buildTime: BUILD_TIME || undefined,
      deployId: DEPLOY_ID || undefined,
    });
  }

  if (pathname === '/headers') {
    return sendJSON(res, 200, {
      headers,
      ip: clientIP(req),
    });
  }

  if (pathname === '/ip') {
    return sendJSON(res, 200, {
      ip: clientIP(req),
    });
  }

  sendJSON(res, 404, { error: 'not found', path: pathname });
});

server.listen(PORT, () => {
  console.log(`Server running on http://localhost:${PORT}`);
  console.log(`Version info at http://localhost:${PORT}/version (buildTime=${BUILD_TIME}, deployId=${DEPLOY_ID})`);
});
