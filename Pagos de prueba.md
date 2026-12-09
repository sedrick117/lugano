# Stripe Checkout en Lugano

Vista de ejemplo: http://127.0.0.1:8786/?vista=pago

En el archivo local .env configura STRIPE_SECRET_KEY con la clave secreta de prueba y STRIPE_WEBHOOK_SECRET con el secreto de firma del endpoint. PUBLIC_BASE_URL es el origen al que vuelve el cliente. Para la demo local usa http://127.0.0.1:8786.

Para recibir eventos localmente ejecuta stripe listen --forward-to http://127.0.0.1:8786/api/pagos/webhook y usa el secreto whsec_ que muestra la CLI. En un entorno público registra la misma ruta por HTTPS en el panel de Stripe y usa el secreto de ese endpoint. Eventos: checkout.session.completed, checkout.session.expired, charge.refunded y charge.dispute.created/closed.

Abre Abrir Lugano.cmd después de cambiar las variables. El servidor solo admite claves de prueba. El importe se calcula en centavos de MXN desde la tarifa guardada. Tras el regreso o un webhook se consulta el estado directamente en Stripe. El proceso de conciliación cierra las sesiones abiertas de apartados vencidos. Los cobros tardíos con mesas reasignadas quedan en revisión.
