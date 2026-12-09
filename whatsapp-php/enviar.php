<?php

declare(strict_types=1);

require_once __DIR__ . '/whatsapp_client.php';

if (PHP_SAPI === 'cli') {
    $to   = $argv[1] ?? '';
    $text = $argv[2] ?? 'Hola desde Lugano en PHP puro';
} else {
    header('Content-Type: application/json; charset=utf-8');
    $to   = (string) ($_GET['to'] ?? $_POST['to'] ?? '');
    $text = (string) ($_GET['text'] ?? $_POST['text'] ?? 'Hola desde Lugano en PHP puro');
}

if ($to === '') {
    $msg = "Uso CLI: php enviar.php 5216182389764 \"Hola\"\nUso HTTP: ?to=5216182389764&text=Hola\n";
    if (PHP_SAPI === 'cli') {
        fwrite(STDERR, $msg);
        exit(1);
    }
    http_response_code(400);
    echo json_encode(['ok' => false, 'error' => 'Falta el parámetro "to"']);
    exit;
}

$resultado = enviarMensajeWhatsApp($to, $text);
echo json_encode($resultado, JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE) . PHP_EOL;
