const http = require('http');
const pkg = require('./package.json');

const PORT = process.env.PORT || 8080;
const BUILD_TIME = process.env.BUILD_TIMESTAMP || new Date().toISOString();
const DEPLOY_ID = process.env.DEPLOY_ID || null;

const server = http.createServer((req, res) => {
  const url = new URL(req.url, `http://${req.headers.host}`);
  const pathname = url.pathname;
  const method = req.method;

  res.writeHead(200, { 'Content-Type': 'application/json' });

  if (pathname === '/version') {
    res.end(JSON.stringify({
      name: pkg.name,
      version: pkg.version,
      runtime: 'Node.js',
      nodeVersion: process.version,
      platform: process.platform,
      buildTime: BUILD_TIME,
      deployId: DEPLOY_ID,
      env: process.env.NODE_ENV || 'development',
    }, null, 2));
    return;
  }

  const response = {
    message: 'Node.js Test App',
    runtime: process.version,
    platform: process.platform,
    timestamp: new Date().toISOString(),
    path: pathname,
    method,
    env: process.env.NODE_ENV || 'development',
  };
  res.end(JSON.stringify(response, null, 2));
});

server.listen(PORT, () => {
  console.log(`Server running on http://localhost:${PORT}`);
  console.log(`Version info at http://localhost:${PORT}/version (buildTime=${BUILD_TIME}, deployId=${DEPLOY_ID})`);
});
