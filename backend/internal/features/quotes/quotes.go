package quotes

import (
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"lugano/internal/features/reservations"
	"lugano/internal/platform/auth"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
)

type Item struct {
	Concepto string
	Cantidad int
	Centavos int64
}
type Request struct {
	Cliente, Telefono, Evento, Fecha, Hora string
	Personas                               int
}
type Quote struct {
	ID, Cliente, Telefono, Evento, Estado string
	Inicio                                time.Time
	Personas                              int
	Conceptos                             []Item
}
type API struct{ Pool *pgxpool.Pool }

var zone, _ = time.LoadLocation("America/Mexico_City")
var phone = regexp.MustCompile("^([0-9]{10}|[+][1-9][0-9]{7,14})$")

const fields = "id::text,customer,phone,title,state,starts_at,guests,items"

func scan(r pgx.CollectableRow) (Quote, error) {
	var q Quote
	err := r.Scan(&q.ID, &q.Cliente, &q.Telefono, &q.Evento, &q.Estado, &q.Inicio, &q.Personas, &q.Conceptos)
	return q, err
}
func jsonReply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}
func (a API) Routes(m *http.ServeMux, admin *auth.Admin) {
	m.HandleFunc("POST /api/cotizaciones", a.create)
	owner := func(pattern string, h http.HandlerFunc) {
		m.HandleFunc(pattern, admin.Guard(func(w http.ResponseWriter, r *http.Request) {
			u, _ := auth.UserFromContext(r.Context())
			if u.Rol != "dueno" {
				http.Error(w, "Acceso restringido", 403)
				return
			}
			if id := r.PathValue("id"); id != "" {
				if _, err := uuid.Parse(id); err != nil {
					http.NotFound(w, r)
					return
				}
			}
			h(w, r)
		}))
	}
	owner("GET /api/admin/cotizaciones", a.list)
	owner("PUT /api/admin/cotizaciones/{id}", a.price)
	owner("POST /api/admin/cotizaciones/{id}/aceptar", a.accept)
	owner("GET /api/admin/cotizaciones/{id}/pdf", a.pdf)
}
func (a API) create(w http.ResponseWriter, r *http.Request) {
	var v Request
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&v) != nil {
		http.Error(w, "Solicitud inválida", 400)
		return
	}
	v.Cliente = strings.TrimSpace(v.Cliente)
	v.Evento = strings.TrimSpace(v.Evento)
	start, e := time.ParseInLocation("2006-01-02 15:04", v.Fecha+" "+v.Hora, zone)
	if e != nil || !start.After(time.Now()) || v.Personas < 1 || v.Personas > 24 || !phone.MatchString(v.Telefono) || v.Cliente == "" || len(v.Cliente) > 160 || v.Evento == "" || len(v.Evento) > 240 {
		http.Error(w, "Revisa el contacto, el número de personas y el turno futuro.", 400)
		return
	}
	cfg,e:=reservations.ReadConfig(r.Context(),a.Pool);if e!=nil{http.Error(w,"Configuración no disponible",503);return};if !slices.Contains(cfg.Hours,v.Hora){http.Error(w,"Turno inválido",400);return};var id string
	e = a.Pool.QueryRow(r.Context(), "INSERT INTO quotes(customer,phone,title,starts_at,guests) VALUES ($1,$2,$3,$4,$5) RETURNING id::text", v.Cliente, v.Telefono, v.Evento, start, v.Personas).Scan(&id)
	if e != nil {
		http.Error(w, "No se guardó la solicitud", 500)
		return
	}
	jsonReply(w, id)
}
func (a API) list(w http.ResponseWriter, r *http.Request) {
	rows, e := a.Pool.Query(r.Context(), "SELECT "+fields+" FROM quotes ORDER BY created_at DESC")
	if e == nil {
		var list []Quote
		list, e = pgx.CollectRows(rows, scan)
		if e == nil {
			jsonReply(w, list)
			return
		}
	}
	http.Error(w, "No se pudo consultar la lista", 500)
}
func (a API) price(w http.ResponseWriter, r *http.Request) {
	var items []Item
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 32768)).Decode(&items) != nil || len(items) == 0 || len(items) > 30 {
		http.Error(w, "Agrega de 1 a 30 conceptos", 400)
		return
	}
	for i := range items {
		item := &items[i]
		item.Concepto = strings.TrimSpace(item.Concepto)
		if item.Concepto == "" || len(item.Concepto) > 180 || item.Cantidad < 1 || item.Cantidad > 10000 || item.Centavos < 1 || item.Centavos > 100000000 {
			http.Error(w, "Revisa las cantidades y precios de los conceptos", 400)
			return
		}
	}
	u, _ := auth.UserFromContext(r.Context())
	tag, e := a.Pool.Exec(r.Context(), "UPDATE quotes SET items=$1,state='cotizada',priced_by=$2,priced_at=now() WHERE id=$3 AND state<>'aceptada'", items, u.Usuario, r.PathValue("id"))
	if e != nil {
		http.Error(w, "No se guardó la cotización", 500)
		return
	}
	if tag.RowsAffected() == 0 {
		http.Error(w, "La cotización ya no se puede modificar", 409)
		return
	}
	jsonReply(w, true)
}

var conflict = errors.New("El turno ya pasó o no quedan suficientes mesas")

func (a API) accept(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	u, _ := auth.UserFromContext(ctx)
	err := pgx.BeginFunc(ctx, a.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT id FROM dining_tables ORDER BY id FOR UPDATE"); err != nil {
			return err
		}
		var state string
		var future bool
		if e := tx.QueryRow(ctx, "SELECT state,starts_at>clock_timestamp() FROM quotes WHERE id=$1 FOR UPDATE", id).Scan(&state, &future); e != nil {
			return e
		}
		if state == "aceptada" {
			return nil
		}
		if state != "cotizada" || !future {
			return conflict
		}
		cfg, e := reservations.ReadConfig(ctx, tx)
		if e != nil {
			return e
		}
		tag, e := tx.Exec(ctx, `INSERT INTO reservations(folio,quote_id,starts_at,guest_name,phone,guests,table_ids,unit_price_mxn,expires_at,status,occasion,notes)
 SELECT gen_random_uuid(),q.id,q.starts_at,q.customer,q.phone,q.guests,t.ids,$2,q.starts_at,'confirmada','otra','Evento privado · '||q.title FROM quotes q
 CROSS JOIN LATERAL (SELECT ARRAY(SELECT id FROM dining_tables t WHERE NOT EXISTS(SELECT 1 FROM reservations r WHERE r.starts_at=q.starts_at AND t.id=ANY(r.table_ids) AND (r.status='confirmada' OR (r.status='apartado' AND r.expires_at>clock_timestamp()))) AND NOT EXISTS(SELECT 1 FROM table_blocks b WHERE b.starts_at=q.starts_at AND t.id=ANY(b.table_ids)) ORDER BY id LIMIT (q.guests+3)/4) ids)t
 WHERE q.id=$1 AND cardinality(t.ids)=(q.guests+3)/4`, id, cfg.Unit)
		if e != nil {
			return e
		}
		if tag.RowsAffected() != 1 {
			return conflict
		}
		if _, e = tx.Exec(ctx, "UPDATE quotes SET state='aceptada',accepted_by=$2,accepted_at=now() WHERE id=$1", id, u.Usuario); e != nil {
			return e
		}
		return auth.LogOperation(ctx, tx, u.Usuario, "aceptar_cotizacion", id, "")
	})
	if errors.Is(err, conflict) {
		http.Error(w, err.Error(), 409)
		return
	}
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "No se pudo crear el evento", 500)
		return
	}
	jsonReply(w, true)
}
