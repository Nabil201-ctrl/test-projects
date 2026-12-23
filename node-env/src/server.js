require('dotenv').config();
const express = require('express');
const pkg = require('../package.json');

const app = express();
const PORT = process.env.PORT || 3001;
const APP_NAME = process.env.APP_NAME || 'test-project-node-env';
const APP_VERSION = process.env.APP_VERSION || pkg.version || '1.0.0';
const ENVIRONMENT = process.env.ENVIRONMENT || 'development';
const MESSAGE_PREFIX = process.env.MESSAGE_PREFIX || 'Hello';
const BUILD_TIME = process.env.BUILD_TIMESTAMP || new Date().toISOString();
const DEPLOY_ID = process.env.DEPLOY_ID || null;

app.get('/', (req, res) => {
  res.json({
    app: APP_NAME,
    version: APP_VERSION,
    environment: ENVIRONMENT,
    message: `${MESSAGE_PREFIX} from test-project-node-env!`,
  });
});

app.get('/health', (req, res) => {
  res.json({ status: 'ok', environment: ENVIRONMENT, timestamp: new Date().toISOString() });
});

app.get('/config', (req, res) => {
  res.json({
    appName: APP_NAME,
    version: APP_VERSION,
    environment: ENVIRONMENT,
    port: PORT,
    messagePrefix: MESSAGE_PREFIX,
  });
});

app.get('/version', (req, res) => {
  res.json({
    name: pkg.name,
    version: APP_VERSION,
    runtime: 'Node.js',
    framework: 'Express',
    environment: ENVIRONMENT,
    buildTime: BUILD_TIME,
    deployId: DEPLOY_ID,
    nodeVersion: process.version,
  });
});

app.listen(PORT, () => {
  console.log(`${APP_NAME} v${APP_VERSION} running in ${ENVIRONMENT} mode`);
  console.log(`Server listening on http://localhost:${PORT}`);
});

module.exports = app;
