const http = require('http');

const PORT = process.env.PORT || 8080;

const server = http.createServer((req, res) => {
  res.writeHead(200, { 'Content-Type': 'application/json' });
  const response = {
    message: 'Node.js Test App',
    runtime: process.version,
    platform: process.platform,
    timestamp: new Date().toISOString(),
    path: req.url,
    method: req.method,
    env: process.env.NODE_ENV || 'development',
  };
  res.end(JSON.stringify(response, null, 2));
});

server.listen(PORT, () => {
  console.log(`Server running on http://localhost:${PORT}`);
});
