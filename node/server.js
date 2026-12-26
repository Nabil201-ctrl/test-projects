import http from 'node:http';
import { createRequire } from 'node:module';
const require = createRequire(import.meta.url);
const pkg = require('./package.json');

const PORT = parseInt(process.env.PORT || '8080', 10);
const APP_NAME = pkg.name;
const VERSION = pkg.version;
const RUNTIME = 'Node.js';
const BUILD_TIME = process.env.BUILD_TIMESTAMP || new Date().toISOString();
const DEPLOY_ID = process.env.DEPLOY_ID || null;
const NODE_ENV = process.env.NODE_ENV || 'development';
const REQUEST_TIMEOUT_MS = parseInt(process.env.REQUEST_TIMEOUT_MS || '30000', 10);

let requestCounter = 0;
const metrics = {
  requestsTotal: 0,
  requestsByMethod: {},
  requestsByPath: {},
  responsesByStatus: {},
  errorsTotal: 0,
  activeRequests: 0,
  startTime: new Date().toISOString(),
};

function inc(pathKey, map) {
  map[pathKey] = (map[pathKey] || 0) + 1;
}

function nowIso() {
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

function generateRequestId() {
  return (
    Date.now().toString(36) +
    Math.random().toString(36).slice(2, 9) +
    (++requestCounter).toString(36)
  );
}

function log(level, message, fields = {}) {
  const entry = {
    level,
    message,
    timestamp: nowIso(),
    runtime: RUNTIME,
    app: APP_NAME,
    version: VERSION,
    ...fields,
  };
  process.stdout.write(JSON.stringify(entry) + '\n');
}

function readBody(req) {
  return new Promise((resolve, reject) => {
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
    req.on('error', reject);
  });
}

function sendJSON(res, status, obj, headers = {}) {
  const body = JSON.stringify(obj, null, 2);
  res.writeHead(status, {
    'Content-Type': 'application/json',
    'Content-Length': Buffer.byteLength(body),
    ...headers,
  });
  res.end(body);
}

function handlerError(err, req, res, requestId) {
  metrics.errorsTotal += 1;
  log('error', 'Unhandled request error', {
    requestId,
    path: req.url,
    method: req.method,
    error: err.message,
    stack: err.stack,
  });
  if (!res.headersSent) {
    sendJSON(res, 500, {
      error: 'internal server error',
      requestId,
      timestamp: nowIso(),
    });
  }
}

function baseResponse(req, requestId, path, extra = {}) {
  return {
    message: `${RUNTIME} Test App`,
    runtime: RUNTIME,
    version: VERSION,
    nodeVersion: process.version,
    platform: process.platform,
    path,
    method: req.method,
    timestamp: nowIso(),
    buildTime: BUILD_TIME,
    deployId: DEPLOY_ID,
    requestId,
    env: NODE_ENV,
    ...extra,
  };
}

const router = {
  '/'(req, res, requestId, pathname) {
    sendJSON(res, 200, baseResponse(req, requestId, pathname));
  },
  '/health'(req, res, requestId) {
    sendJSON(res, 200, {
      status: 'ok',
      runtime: RUNTIME,
      version: VERSION,
      timestamp: nowIso(),
      uptimeMs: process.uptime() * 1000,
      requestId,
    });
  },
  '/live'(req, res, requestId) {
    sendJSON(res, 200, {
      status: 'alive',
      runtime: RUNTIME,
      timestamp: nowIso(),
      requestId,
    });
  },
  '/ready'(req, res, requestId) {
    sendJSON(res, 200, {
      status: 'ready',
      runtime: RUNTIME,
      version: VERSION,
      timestamp: nowIso(),
      uptimeMs: process.uptime() * 1000,
      memory: process.memoryUsage(),
      requestId,
    });
  },
  '/version'(req, res, requestId) {
    sendJSON(res, 200, {
      name: APP_NAME,
      version: VERSION,
      runtime: RUNTIME,
      nodeVersion: process.version,
      platform: process.platform,
      buildTime: BUILD_TIME,
      deployId: DEPLOY_ID,
      env: NODE_ENV,
      requestId,
    });
  },
  '/config'(req, res, requestId) {
    sendJSON(res, 200, {
      port: String(PORT),
      env: NODE_ENV,
      buildTimeSet: BUILD_TIME ? true : false,
      deployIdSet: DEPLOY_ID ? true : false,
      buildTime: BUILD_TIME || undefined,
      deployId: DEPLOY_ID || undefined,
      requestTimeoutMs: REQUEST_TIMEOUT_MS,
      requestId,
    });
  },
  '/headers'(req, res, requestId) {
    sendJSON(res, 200, {
      headers: req.headers || {},
      ip: clientIP(req),
      requestId,
    });
  },
  '/ip'(req, res, requestId) {
    sendJSON(res, 200, {
      ip: clientIP(req),
      requestId,
    });
  },
  async '/echo'(req, res, requestId, pathname, query) {
    const body = await readBody(req);
    sendJSON(res, 200, {
      method: req.method,
      path: pathname,
      query,
      headers: req.headers || {},
      body,
      ip: clientIP(req),
      requestId,
    });
  },
  '/metrics'(req, res, requestId) {
    sendJSON(res, 200, {
      runtime: RUNTIME,
      version: VERSION,
      timestamp: nowIso(),
      uptimeMs: process.uptime() * 1000,
      memory: process.memoryUsage(),
      requests: {
        total: metrics.requestsTotal,
        byMethod: metrics.requestsByMethod,
        byPath: metrics.requestsByPath,
        responsesByStatus: metrics.responsesByStatus,
        active: metrics.activeRequests,
      },
      errors: {
        total: metrics.errorsTotal,
      },
      buildTime: BUILD_TIME,
      deployId: DEPLOY_ID,
      requestId,
    });
  },
};

const server = http.createServer(async (req, res) => {
  const requestId = req.headers['x-request-id'] || generateRequestId();
  res.setHeader('X-Request-ID', requestId);
  res.setHeader('Access-Control-Allow-Origin', '*');
  res.setHeader('Access-Control-Allow-Methods', 'GET, POST, PUT, DELETE, OPTIONS');
  res.setHeader('Access-Control-Allow-Headers', 'Content-Type, X-Request-ID');

  if (req.method === 'OPTIONS') {
    res.writeHead(204);
    res.end();
    return;
  }

  const url = new URL(req.url, `http://${req.headers.host}`);
  const pathname = url.pathname;
  const query = Object.fromEntries(url.searchParams);

  metrics.requestsTotal += 1;
  inc(req.method, metrics.requestsByMethod);
  metrics.activeRequests += 1;

  const start = process.hrtime.bigint();
  log('http', 'request started', { requestId, method: req.method, path: pathname, ip: clientIP(req) });

  const timeoutId = setTimeout(() => {
    if (!res.headersSent) {
      metrics.errorsTotal += 1;
      sendJSON(res, 503, {
        error: 'request timeout',
        requestId,
        timeoutMs: REQUEST_TIMEOUT_MS,
        timestamp: nowIso(),
      });
    }
  }, REQUEST_TIMEOUT_MS);

  try {
    const handler = router[pathname] || router['__notFound__'];
    if (!handler) {
      sendJSON(res, 404, { error: 'not found', path: pathname, requestId });
      return;
    }
    const result = handler(req, res, requestId, pathname, query);
    if (result && typeof result.then === 'function') {
      await result;
    }
  } catch (err) {
    handlerError(err, req, res, requestId);
  } finally {
    clearTimeout(timeoutId);
    metrics.activeRequests = Math.max(0, metrics.activeRequests - 1);
    inc(res.statusCode || 0, metrics.responsesByStatus);
    log('http', 'request completed', {
      requestId,
      method: req.method,
      path: pathname,
      statusCode: res.statusCode,
      durationMs: Number((process.hrtime.bigint() - start) / 1_000_000n).toFixed(2),
    });
  }
});

function validateConfig() {
  const problems = [];
  if (isNaN(PORT) || PORT < 0 || PORT > 65535) problems.push(`Invalid PORT: ${PORT}`);
  if (problems.length > 0) {
    log('fatal', 'Invalid configuration', { problems });
    process.exit(1);
  }
}

function shutdown(signal) {
  log('info', `Received ${signal}, shutting down gracefully`);
  server.close((err) => {
    if (err) {
      log('error', 'Error during server close', { error: err.message });
      process.exit(1);
    }
    log('info', 'Server closed, exiting');
    process.exit(0);
  });
  setTimeout(() => {
    log('warn', 'Forced shutdown after timeout');
    process.exit(1);
  }, 10000).unref();
}

validateConfig();

server.listen(PORT, () => {
  const addr = server.address();
  const actualPort = typeof addr === 'object' && addr ? addr.port : PORT;
  log('info', 'Server running', {
    port: actualPort,
    version: VERSION,
    env: NODE_ENV,
    buildTime: BUILD_TIME,
    deployId: DEPLOY_ID,
  });
});

process.on('SIGTERM', () => shutdown('SIGTERM'));
process.on('SIGINT', () => shutdown('SIGINT'));
process.on('uncaughtException', (err) => {
  log('fatal', 'Uncaught exception', { error: err.message, stack: err.stack });
  process.exit(1);
});
process.on('unhandledRejection', (reason) => {
  log('error', 'Unhandled rejection', { reason: String(reason) });
});

export { server, metrics, router };
