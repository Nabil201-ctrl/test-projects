<?php
declare(strict_types=1);

$APP_NAME = 'deplogram-test-php';
$APP_VERSION = '1.0.1';
$BUILD_TIME = getenv('BUILD_TIMESTAMP') ?: date('Y-m-d\TH:i:s\Z');
$DEPLOY_ID = getenv('DEPLOY_ID') ?: null;

if (!empty($_GET['version'])) {
    header('Content-Type: application/json');
    echo json_encode([
        'name' => $APP_NAME,
        'version' => $APP_VERSION,
        'runtime' => 'PHP',
        'php_version' => phpversion(),
        'buildTime' => $BUILD_TIME,
        'deployId' => $DEPLOY_ID,
    ]);
    exit;
}
?>
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>PHP Test App</title>
    <style>
        body { font-family: system-ui, sans-serif; max-width: 600px; margin: 4rem auto; padding: 0 1rem; line-height: 1.6; }
        h1 { color: #2563eb; }
        .card { border: 1px solid #e5e7eb; border-radius: 0.5rem; padding: 1.5rem; background: #f9fafb; }
        code { background: #eef2ff; padding: 0.125rem 0.25rem; border-radius: 0.25rem; font-family: monospace; }
    </style>
</head>
<body>
    <h1>PHP Test App</h1>
    <p>PHP version: <?= htmlspecialchars(phpversion()) ?></p>
    <p>Server time: <?= htmlspecialchars(date('Y-m-d H:i:s')) ?></p>
    <div class="card">
        <h2>Deploy Info</h2>
        <p>App: <?= htmlspecialchars($APP_NAME) ?></p>
        <p>Version: <code><?= htmlspecialchars($APP_VERSION) ?></code></p>
        <p>Build time: <code><?= htmlspecialchars($BUILD_TIME) ?></code></p>
        <p>Deploy ID: <code><?= htmlspecialchars((string)$DEPLOY_ID) ?></code></p>
        <p>Check <code>/?version</code> for JSON version info.</p>
    </div>
    <hr>
    <h2>Environment</h2>
    <pre><?= htmlspecialchars(print_r($_SERVER, true)) ?></pre>
</body>
</html>
