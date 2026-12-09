import http from 'node:http';
import { rm } from 'node:fs/promises';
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
// Si existe, toda orden al puente debe traer este token (cabecera X-Bridge-Token o ?token=).
const TOKEN = (process.env.WA_BRIDGE_TOKEN || '').trim();

let sock = null;
let connectionState = 'connecting';
let latestQrDataUrl = null;
// Cada socket nuevo sube la generación; los eventos de sockets viejos se ignoran.
let generation = 0;
// Solicitud pendiente de código de vinculación para cambiar el número del bot.
let pairing = null;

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
  // Si WhatsApp responde que ningún formato existe, el número no tiene cuenta:
  // se avisa como error en lugar de "enviar" a un destino que nadie recibe.
  let answered = false;
  for (const c of candidates) {
    try {
      const [info] = await sock.onWhatsApp(c);
      answered = true;
      if (info?.exists && info?.jid) {
        return info.jid;
      }
    } catch {
      // sin respuesta de WhatsApp: se intenta el formato estándar
    }
  }
  if (answered) {
    const err = new Error('Ese número no tiene WhatsApp');
    err.status = 422;
    throw err;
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
  const myGen = ++generation;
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
    if (myGen !== generation) return;
    if (qr) {
      connectionState = 'qr_ready';
      latestQrDataUrl = await QRCode.toDataURL(qr);
      if (pairing && !pairing.sent) {
        pairing.sent = true;
        try {
          const code = await sock.requestPairingCode(pairing.phone);
          pairing.resolve(code);
        } catch (err) {
          pairing.reject(err);
        }
      } else {
        console.log('\nEscanea este QR con tu WhatsApp (o abre http://localhost:' + PORT + '/qr):');
        qrcodeTerminal.generate(qr, { small: true });
      }
    }

    if (connection === 'open') {
      connectionState = 'connected';
      latestQrDataUrl = null;
      pairing = null;
      console.log('[WhatsApp] Conectado como:', sock.user?.id || 'desconocido');
    }

    if (connection === 'close') {
      const code = lastDisconnect?.error?.output?.statusCode;
      const loggedOut = code === DisconnectReason.loggedOut;
      connectionState = loggedOut ? 'logged_out' : 'reconnecting';
      console.log(`[WhatsApp] Conexión cerrada (código ${code}).`);
      if (loggedOut) {
        // La sesión se cerró desde el teléfono: se limpia y se ofrece un QR nuevo.
        await resetSession();
      } else {
        setTimeout(() => myGen === generation && startWhatsApp(), 3000);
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

// resetSession borra la sesión vinculada y arranca un socket nuevo sin número.
async function resetSession() {
  const old = sock;
  generation++;
  sock = null;
  connectionState = 'connecting';
  latestQrDataUrl = null;
  try {
    await old?.logout();
  } catch {
    // ya estaba cerrada
  }
  try {
    old?.end?.(undefined);
  } catch {
    // ignorado
  }
  await rm(AUTH_DIR, { recursive: true, force: true });
  await startWhatsApp();
}

function authorized(req, url) {
  if (!TOKEN) return true;
  return req.headers['x-bridge-token'] === TOKEN || url.searchParams.get('token') === TOKEN;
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

  if (!authorized(req, url)) {
    return sendJson(res, 401, { ok: false, error: 'Token del puente inválido' });
  }

  if (req.method === 'GET' && url.pathname === '/status') {
    return sendJson(res, 200, {
      ok: true,
      state: connectionState,
      user: connectionState === 'connected' ? sock?.user || null : null,
      qr: connectionState === 'connected' ? null : latestQrDataUrl,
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

  // Cambia el número del bot: borra la sesión y pide un código de 8 caracteres
  // que se escribe en WhatsApp › Dispositivos vinculados › Vincular con número.
  if (req.method === 'POST' && url.pathname === '/pair') {
    try {
      const body = await readJsonBody(req);
      const phone = String(body.phone || '').replace(/\D/g, '');
      if (phone.length < 10) return sendJson(res, 400, { ok: false, error: 'Número inválido' });
      const code = await new Promise((resolve, reject) => {
        pairing = { phone, sent: false, resolve, reject };
        setTimeout(() => reject(new Error('WhatsApp tardó demasiado en generar el código')), 40000);
        resetSession().catch(reject);
      });
      const pretty = String(code).match(/.{1,4}/g)?.join('-') || code;
      return sendJson(res, 200, { ok: true, code: pretty });
    } catch (err) {
      pairing = null;
      return sendJson(res, 502, { ok: false, error: err.message });
    }
  }

  if (req.method === 'POST' && url.pathname === '/logout') {
    try {
      await resetSession();
      return sendJson(res, 200, { ok: true });
    } catch (err) {
      return sendJson(res, 500, { ok: false, error: err.message });
    }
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
      return sendJson(res, err.status || 500, { ok: false, error: err.message });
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
