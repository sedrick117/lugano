# Pruebas de WhatsApp en PHP puro (Puente local)

## 1. Arrancar el puente de WhatsApp (Terminal 1)
```powershell
cd C:\Users\LOQ\Documents\lugano\whatsapp-bridge
npm start
```
Abre `http://127.0.0.1:3001/qr` en tu navegador y escanea el QR con WhatsApp (Dispositivos vinculados).

## 2. Arrancar el webhook en PHP (Terminal 2)
```powershell
cd C:\Users\LOQ\Documents\lugano\whatsapp-php
php -S 127.0.0.1:8000
```

## 3. Probar envío desde PHP
```powershell
php C:\Users\LOQ\Documents\lugano\whatsapp-php\enviar.php 5216182389764 "Hola desde Lugano"
```
Los mensajes que te envíen quedarán guardados en `mensajes.log`, y si alguien escribe `hola`, `webhook.php` responderá automáticamente.
