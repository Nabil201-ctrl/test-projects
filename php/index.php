<?php
declare(strict_types=1);

$APP_NAME = 'deplogram-test-php';
$APP_VERSION = '1.0.1';
$RUNTIME = 'PHP';
$PHP_VERSION = phpversion();
$buildTimeEnv = getenv('BUILD_TIMESTAMP');
$buildTimeSet = $buildTimeEnv !== false;
$BUILD_TIME = $buildTimeSet ? $buildTimeEnv : date('Y-m-d\TH:i:s\Z');
$deployIdEnv = getenv('DEPLOY_ID');
$DEPLOY_ID = $deployIdEnv !== false ? $deployIdEnv : null;

function json_response(int $status, array $data): void {
    http_response_code($status);
    header('Content-Type: application/json; charset=utf-8');
    echo json_encode($data, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES);
}

function path(): string {
    if (!empty($_SERVER['PATH_INFO'])) {
        return $_SERVER['PATH_INFO'];
    }
    $uri = $_SERVER['REQUEST_URI'] ?? '/';
    $parts = parse_url($uri);
    return $parts['path'] ?? '/';
}

function method(): string {
    return $_SERVER['REQUEST_METHOD'] ?? 'GET';
}

function query(): array {
    return $_GET ?: [];
}

function headers(): array {
    $result = [];
    foreach ($_SERVER as $key => $value) {
        if (str_starts_with($key, 'HTTP_')) {
            $name = str_replace(' ', '-', ucwords(strtolower(str_replace('_', ' ', substr($key, 5)))));
            $result[$name] = $value;
        }
    }
    $result['Content-Type'] = $_SERVER['CONTENT_TYPE'] ?? null;
    $result['Content-Length'] = $_SERVER['CONTENT_LENGTH'] ?? null;
    return array_filter($result, fn($v) => $v !== null);
}

function body(): array {
    $raw = file_get_contents('php://input');
    if ($raw === '' || $raw === false) {
        return [];
    }
    $decoded = json_decode($raw, true);
    return is_array($decoded) ? $decoded : ['raw' => $raw];
}

function client_ip(): string {
    foreach (['HTTP_X_FORWARDED_FOR', 'HTTP_X_REAL_IP', 'REMOTE_ADDR'] as $key) {
        $val = $_SERVER[$key] ?? '';
        if ($val !== '') {
            if ($key === 'HTTP_X_FORWARDED_FOR') {
                $parts = explode(',', $val);
                return trim($parts[0]);
            }
            return $val;
        }
    }
    return 'unknown';
}

$route = path();

if ($route === '/version' || (!empty($_GET['version']) && $route === '/')) {
    json_response(200, [
        'name' => $APP_NAME,
        'version' => $APP_VERSION,
        'runtime' => $RUNTIME,
        'php_version' => $PHP_VERSION,
        'buildTime' => $BUILD_TIME,
        'deployId' => $DEPLOY_ID,
    ]);
    return;
}

if ($route === '/health') {
    json_response(200, [
        'status' => 'ok',
        'runtime' => $RUNTIME,
        'version' => $APP_VERSION,
        'timestamp' => date('Y-m-d\TH:i:s\Z'),
    ]);
    return;
}

if ($route === '/config') {
    json_response(200, [
        'port' => $_SERVER['SERVER_PORT'] ?? '8080',
        'env' => getenv('APP_ENV') ?: 'development',
        'buildTimeSet' => $buildTimeSet,
        'deployIdSet' => $DEPLOY_ID !== null,
        'buildTime' => $BUILD_TIME,
        'deployId' => $DEPLOY_ID,
    ]);
    return;
}

if ($route === '/headers') {
    json_response(200, [
        'headers' => headers(),
        'ip' => client_ip(),
    ]);
    return;
}

if ($route === '/ip') {
    json_response(200, ['ip' => client_ip()]);
    return;
}

if ($route === '/echo') {
    json_response(200, [
        'method' => method(),
        'path' => $route,
        'query' => query(),
        'headers' => headers(),
        'body' => body(),
        'ip' => client_ip(),
    ]);
    return;

// root
}
json_response(200, [
    'message' => 'PHP Test App',
    'runtime' => $RUNTIME,
    'php_version' => $PHP_VERSION,
    'path' => $route,
    'method' => method(),
    'timestamp' => date('Y-m-d\TH:i:s\Z'),
    'buildTime' => $BUILD_TIME,
    'deployId' => $DEPLOY_ID,
]);
