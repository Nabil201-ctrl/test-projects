<?php
declare(strict_types=1);

echo "<h1>PHP Test App</h1>";
echo "<p>PHP version: " . phpversion() . "</p>";
echo "<p>Server time: " . date('Y-m-d H:i:s') . "</p>";
echo "<hr>";
echo "<h2>Environment</h2>";
echo "<pre>";
print_r($_SERVER);
echo "</pre>";
