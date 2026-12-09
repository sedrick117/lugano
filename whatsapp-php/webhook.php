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

// Respuestas automáticas del bot. Cualquier otro mensaje solo queda en el registro.
$sitio = rtrim((string) (getenv('PUBLIC_BASE_URL') ?: 'http://127.0.0.1:8786'), '/');
$t = mb_strtolower($text);
$respuesta = null;
if ($from !== '') {
    $linea = "───────────────";
    $nombre = $name !== '' ? ' ' . explode(' ', trim($name))[0] : '';
    if (preg_match('/\b(hola|buenas|info|informaci[oó]n|menu|men[uú]|ayuda)\b/u', $t)) {
        $respuesta = "*LUGANO* · Desde 1994\n{$linea}\n\n"
            . "Hola{$nombre}, gracias por escribirnos 🍝\n\n"
            . "Responde con una palabra:\n"
            . "🗓️ *reservar* · apartar una mesa\n"
            . "📖 *carta* · ver platillos\n"
            . "🎟️ *ticket* · ayuda con tu código QR\n"
            . "📍 *ubicación* · cómo llegar";
    } elseif (preg_match('/\breserv/u', $t)) {
        $respuesta = "🗓️ *Reserva en 3 pasos*\n{$linea}\n\n"
            . "1. Elige día y personas\n2. Escoge horario y mesa en el mapa del salón\n3. Paga y recibe tu ticket con QR aquí mismo\n\n"
            . "👉 {$sitio}/#reservar";
    } elseif (preg_match('/\b(carta|platillos|comida)\b/u', $t)) {
        $respuesta = "📖 *Nuestra carta*\n{$linea}\n\nPastas, pizzas al horno de ladrillo, cortes y postres de la casa.\n\n👉 {$sitio}/#carta";
    } elseif (preg_match('/\b(ubicaci[oó]n|direcci[oó]n|llegar|mapa)\b/u', $t)) {
        $respuesta = "📍 *Lugano*\nBlvd. Guadiana L18 y L19, Fracc. Lomas del Parque, Durango\n\n"
            . "https://maps.google.com/?q=" . urlencode('Restaurante Lugano Blvd. Guadiana Durango');
    } elseif (preg_match('/\b(ticket|qr|folio|boleto)\b/u', $t)) {
        $respuesta = "🎟️ *Tu ticket*\n{$linea}\n\n"
            . "Te llega por este chat en cuanto se confirma el pago, con un enlace a tu código QR.\n\n"
            . "¿No lo encuentras? Responde con tu *nombre* y la *fecha* de tu reservación y recepción te ayuda.";
    }
}
if ($respuesta !== null) {
    enviarMensajeWhatsApp($from, $respuesta);
}

header('Content-Type: application/json; charset=utf-8');
echo json_encode(['ok' => true]);
