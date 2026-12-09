# Demo intuitiva: cómo se usa

## Acceso al panel (demo)

- URL local: http://127.0.0.1:8786/admin (en Railway: `https://<dominio>/admin`). También hay un enlace «Acceso para personal» en el pie de la página pública.
- Usuarios de demo: `demo.dueno` (dueño) y `demo.recepcion` (recepción). Las contraseñas no se guardan en el repositorio; cada base (local o Railway) tiene los suyos, creados desde Configuración › Usuarios.
- Son cuentas solo para la demo: desactívalas en Configuración › Usuarios antes de operar en serio.

## Cliente

El asistente avanza solo: al tocar el día se abre «¿Cuántas personas?», al elegir personas aparecen los horarios y al elegir la hora aparece el mapa 3D. Lo ya elegido queda arriba en un resumen con «Cambiar».

1. **Día** en el calendario.
2. **Personas** (1 a 12; más de 12 se cotiza como evento).
3. **Hora y mesa.** Mapa 3D por zonas (Salón principal, Terraza, Privado Nogal, Privado Cava) con la zona recomendada marcada. La sugerencia usa las sillas reales de cada mesa (por ejemplo, 8 personas → mesa larga de 8 en el privado). El cliente puede tocar otras mesas libres; el sistema avisa si faltan lugares.
4. **Tus datos.** Nombre, WhatsApp y ocasión; las alergias o peticiones van plegadas.
4. **Apartar y pagar** lleva de inmediato a `/pago/{folio}`: resumen, cuenta regresiva del apartado, pago con tarjeta (Stripe) y, si está activo, **Pago de demostración**.
5. Al pagar, el cliente cae en `/ticket/{folio}`: ticket con QR, folio corto, **Descargar ticket** (PNG), compartir, agregar al calendario e imprimir/PDF. El mismo enlace le llega por WhatsApp.

## Recepción y dueño (`/admin`, enlace «Acceso para personal» en el pie)

- **Escanear QR:** abre la cámara (en el celular requiere https) o acepta el folio corto escrito. Verde = entrada registrada; ámbar = el QR ya se usó (muestra la hora y quién lo registró) u otro día; rojo = sin validez. Cada QR entra una sola vez.
- **Reservaciones:** cada fila muestra «Entró hh:mm · QR usado», enlace al ticket, **Editar datos** (nombre, teléfono, personas si caben en las mismas mesas, ocasión, notas) y **Eliminar** (solo dueño).
- **WhatsApp (dueño):** número del bot (estado, cambiar de número con código de vinculación, desvincular), números que reciben avisos (varios), interruptor del pago de demostración, mensaje de prueba y bitácora con reintento.
- **Plano del salón (dueño):** zonas en pestañas con vista 3D en vivo; tocar una mesa abre su editor (zona, sillas 1–12, forma cuadrada/redonda/larga, lugar en una cuadrícula). Agregar mesa, crear zona nueva y eliminar mesa. Una zona con «Terraza» en el nombre se dibuja al aire libre y una con «Privado» como salón cerrado.
- **Carta (dueño):** platillos por categoría que se muestran en la sección «La carta» de la portada.

## Notas

- Lugano no aparece en Rappi ni Uber Eats; la carta se sembró con platillos conocidos del restaurante, sin precios. Se editan en Administración › Carta.
- Antes de cobrar en serio: apagar el pago de demostración en Administración › WhatsApp y configurar Stripe en modo real.
- Si todas las mesas están en una sola zona, el mapa muestra un solo salón. Asignar zonas en Configuración muestra varios salones y sugiere el adecuado.
