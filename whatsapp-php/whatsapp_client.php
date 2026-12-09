<?php

declare(strict_types=1);

/**
 * Envía un mensaje de WhatsApp usando el puente local (http://127.0.0.1:3001/send).
 * Cuando migres a Meta Cloud API en producción, solo cambias esta función.
 */
function enviarMensajeWhatsApp(string $telefono, string $texto, ?string $bridgeUrl = null): array
{
    if ($bridgeUrl === null || $bridgeUrl === '') {
        $base = rtrim((string) (getenv('WA_BRIDGE_URL') ?: 'http://127.0.0.1:3001'), '/');
        $bridgeUrl = $base . '/send';
    }
    $payload = [
        'to'   => $telefono,
        'text' => $texto,
    ];

    $ch = curl_init($bridgeUrl);
    curl_setopt_array($ch, [
        CURLOPT_POST           => true,
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_TIMEOUT        => 15,
        CURLOPT_NOPROXY        => '127.0.0.1,localhost',
        CURLOPT_HTTPHEADER     => array_filter([
            'Content-Type: application/json',
            getenv('WA_BRIDGE_TOKEN') ? 'X-Bridge-Token: ' . getenv('WA_BRIDGE_TOKEN') : null,
        ]),
        CURLOPT_POSTFIELDS     => json_encode($payload, JSON_UNESCAPED_UNICODE),
    ]);

    $response = curl_exec($ch);
    $httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
    $error    = curl_error($ch);
    curl_close($ch);

    if ($error !== '') {
        return [
            'ok'     => false,
            'status' => 0,
            'error'  => $error,
        ];
    }

    $decoded = json_decode((string) $response, true);

    return [
        'ok'     => $httpCode >= 200 && $httpCode < 300 && ($decoded['ok'] ?? false),
        'status' => $httpCode,
        'body'   => $decoded ?? $response,
    ];
}
