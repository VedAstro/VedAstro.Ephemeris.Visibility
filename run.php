<?php
// Run one scenario with the VedAstro PHP SDK.
declare(strict_types=1);

$sdk = getenv('VEDASTRO_PHP_SDK') ?: __DIR__ . '/.sdk-php';
require $sdk . '/src/autoload.php';

$config = json_decode(file_get_contents(__DIR__ . '/scenarios.json'), true, 512, JSON_THROW_ON_ERROR);
$name = $argv[1] ?? '';
if (!isset($config['scenarios'][$name])) {
    fwrite(STDERR, 'Choose a scenario: ' . implode(', ', array_keys($config['scenarios'])) . PHP_EOL);
    exit(1);
}

$scenario = $config['scenarios'][$name];
$client = VedAstro\VedAstroClient::of();
$result = $client->call($config['method'], $scenario['parameters']);
$excerpt = array_intersect_key($result, array_flip($scenario['show']));
echo json_encode($excerpt, JSON_PRETTY_PRINT | JSON_THROW_ON_ERROR) . PHP_EOL;
