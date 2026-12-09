<?php

declare(strict_types=1);

require_once __DIR__ . '/whatsapp_client.php';

if ($_SERVER['REQUEST_METHOD'] !== 'POST') {
    http_response_code(405);
    echo 'Método no permitido';
    exit;
}

$raw  = file_get_contents('php://input');
$data = json_decode((string) $raw, true);

if (!is_array($data)) {
    http_response_code(400);
    echo 'JSON inválido';
    exit;
}

$from = (string) ($data['from'] ?? '');
$name = (string) ($data['name'] ?? '');
$text = (string) ($data['text'] ?? '');

$linea = sprintf("[%s] %s (%s): %s\n", date('Y-m-d H:i:s'), $from, $name, $text);
file_put_contents(__DIR__ . '/mensajes.log', $linea, FILE_APPEND);

// Respuesta automática de prueba si el mensaje dice "hola"
if (stripos($text, 'hola') !== false && $from !== '') {
    enviarMensajeWhatsApp($from, "Hola {$name}, recibimos tu mensaje en Lugano.");
}

header('Content-Type: application/json; charset=utf-8');
echo json_encode(['ok' => true]);
