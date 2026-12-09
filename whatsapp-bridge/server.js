import http from 'node:http';
import makeWASocket, {
  DisconnectReason,
  fetchLatestBaileysVersion,
  useMultiFileAuthState,
} from 'baileys';
import pino from 'pino';
import QRCode from 'qrcode';
import qrcodeTerminal from 'qrcode-terminal';

const PORT = Number(process.env.PORT || process.env.WA_BRIDGE_PORT || 3001);
const HOST = process.env.WA_BRIDGE_HOST || (process.env.PORT ? '0.0.0.0' : '127.0.0.1');
const WEBHOOK_URL = process.env.WA_WEBHOOK_URL || 'http://127.0.0.1:8000/webhook.php';
const AUTH_DIR = process.env.WA_AUTH_DIR || './auth_info';

let sock = null;
let connectionState = 'connecting';
let latestQrDataUrl = null;

function formatJid(phone) {
  const digits = String(phone).replace(/\D/g, '');
  if (!digits) return '';
  return `${digits}@s.whatsapp.net`;
}

async function resolveJid(phone) {
  const digits = String(phone).replace(/\D/g, '');
  if (!digits) return '';
  const candidates = [];
  if (digits.length === 10) {
    candidates.push(`521${digits}`, `52${digits}`);
  } else if (digits.length === 12 && digits.startsWith('52') && !digits.startsWith('521')) {
    candidates.push(`521${digits.slice(2)}`, digits);
  } else {
    candidates.push(digits);
  }
  for (const c of candidates) {
    try {
      const [info] = await sock.onWhatsApp(c);
      if (info?.exists && info?.jid) {
        return info.jid;
      }
    } catch {
      // fallback al formato estándar
    }
  }
  return formatJid(candidates[0]);
}

function extractText(msg) {
  const m = msg?.message;
  if (!m) return '';
  return (
    m.conversation ||
    m.extendedTextMessage?.text ||
    m.imageMessage?.caption ||
    m.videoMessage?.caption ||
    ''
  );
}

async function forwardToWebhook(payload) {
  try {
    const res = await fetch(WEBHOOK_URL, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });
    if (!res.ok) {
      console.warn(`[webhook] ${WEBHOOK_URL} respondió HTTP ${res.status}`);
    }
  } catch (err) {
    console.warn(`[webhook] No se pudo conectar a ${WEBHOOK_URL}: ${err.message}`);
  }
}

async function startWhatsApp() {
  const { state, saveCreds } = await useMultiFileAuthState(AUTH_DIR);
  const { version } = await fetchLatestBaileysVersion();

  sock = makeWASocket({
    version,
    auth: state,
    logger: pino({ level: 'silent' }),
    browser: ['Lugano', 'Chrome', '1.0.0'],
  });

  sock.ev.on('creds.update', saveCreds);

  sock.ev.on('connection.update', async ({ connection, lastDisconnect, qr }) => {
    if (qr) {
      connectionState = 'qr_ready';
      latestQrDataUrl = await QRCode.toDataURL(qr);
      console.log('\nEscanea este QR con tu WhatsApp (o abre http://localhost:' + PORT + '/qr):');
      qrcodeTerminal.generate(qr, { small: true });
    }

    if (connection === 'open') {
      connectionState = 'connected';
      latestQrDataUrl = null;
      console.log('[WhatsApp] Conectado como:', sock.user?.id || 'desconocido');
    }

    if (connection === 'close') {
      const code = lastDisconnect?.error?.output?.statusCode;
      const shouldReconnect = code !== DisconnectReason.loggedOut;
      connectionState = shouldReconnect ? 'reconnecting' : 'logged_out';
      console.log(`[WhatsApp] Conexión cerrada (código ${code}). Reconectar: ${shouldReconnect}`);
      if (shouldReconnect) {
        setTimeout(startWhatsApp, 3000);
      }
    }
  });

  sock.ev.on('messages.upsert', async ({ messages, type }) => {
    if (type !== 'notify') return;
    for (const msg of messages) {
      if (!msg.message || msg.key.fromMe) continue;
      const jid = msg.key.remoteJid || '';
      if (jid.endsWith('@g.us') || jid === 'status@broadcast') continue;

      const payload = {
        from: jid.replace(/@.*/, ''),
        jid,
        name: msg.pushName || '',
        text: extractText(msg),
        id: msg.key.id,
        timestamp: Number(msg.messageTimestamp || Math.floor(Date.now() / 1000)),
      };
      console.log('[WhatsApp <-]', payload.from, ':', payload.text);
      await forwardToWebhook(payload);
    }
  });
}

function readJsonBody(req) {
  return new Promise((resolve, reject) => {
    let raw = '';
    req.on('data', (chunk) => {
      raw += chunk;
      if (raw.length > 1_000_000) reject(new Error('Body demasiado grande'));
    });
    req.on('end', () => {
      try {
        resolve(raw ? JSON.parse(raw) : {});
      } catch {
        reject(new Error('JSON inválido'));
      }
    });
    req.on('error', reject);
  });
}

function sendJson(res, status, data) {
  res.writeHead(status, { 'Content-Type': 'application/json; charset=utf-8' });
  res.end(JSON.stringify(data));
}

const server = http.createServer(async (req, res) => {
  const url = new URL(req.url || '/', `http://localhost:${PORT}`);

  if (req.method === 'GET' && url.pathname === '/status') {
    return sendJson(res, 200, {
      state: connectionState,
      user: sock?.user || null,
      webhookUrl: WEBHOOK_URL,
    });
  }

  if (req.method === 'GET' && url.pathname === '/qr') {
    res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' });
    if (connectionState === 'connected') {
      return res.end('<h2>WhatsApp conectado</h2><p>Ya puedes enviar y recibir mensajes desde PHP.</p>');
    }
    if (!latestQrDataUrl) {
      return res.end('<html><head><meta http-equiv="refresh" content="2"></head><body><p>Generando QR...</p></body></html>');
    }
    return res.end(
      `<html><head><meta http-equiv="refresh" content="10"></head><body style="font-family:sans-serif;text-align:center;padding:24px;"><h2>Escanea con WhatsApp</h2><img src="${latestQrDataUrl}" alt="QR WhatsApp" /><p>Estado: ${connectionState}</p></body></html>`
    );
  }

  if (req.method === 'POST' && url.pathname === '/send') {
    if (connectionState !== 'connected' || !sock) {
      return sendJson(res, 503, { ok: false, error: 'WhatsApp no conectado', state: connectionState });
    }
    try {
      const body = await readJsonBody(req);
      const jid = await resolveJid(body.to);
      const text = String(body.text || '').trim();
      if (!jid || !text) {
        return sendJson(res, 400, { ok: false, error: 'Se requieren los campos "to" y "text"' });
      }
      const result = await sock.sendMessage(jid, { text });
      return sendJson(res, 200, { ok: true, id: result?.key?.id || null, to: jid });
    } catch (err) {
      return sendJson(res, 500, { ok: false, error: err.message });
    }
  }

  return sendJson(res, 404, { ok: false, error: 'Ruta no encontrada' });
});

server.listen(PORT, HOST, () => {
  console.log(`[Bridge] Escuchando en http://${HOST}:${PORT}`);
  console.log(`[Bridge] QR en navegador: http://${HOST}:${PORT}/qr`);
  console.log(`[Bridge] Webhook destino: ${WEBHOOK_URL}`);
  startWhatsApp().catch((err) => console.error('[WhatsApp] Error al iniciar:', err));
});
