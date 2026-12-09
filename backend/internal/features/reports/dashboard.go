package reports

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
	"lugano/internal/features/reservations"
	"lugano/internal/platform/auth"
	"net/http"
)

type Reader interface {
	Dashboard(context.Context) (json.RawMessage, error)
}
type Repo struct{ Pool *pgxpool.Pool }

func (r Repo) Dashboard(ctx context.Context) (json.RawMessage, error) {
	cfg, e := reservations.ReadConfig(ctx, r.Pool)
	if e != nil {
		return nil, e
	}
	user, _ := auth.UserFromContext(ctx)
	owner := user.Rol == "dueno"
	var result json.RawMessage
	err := r.Pool.QueryRow(ctx, `SELECT jsonb_build_object(
 'reservas',coalesce((SELECT jsonb_agg((CASE WHEN $4 THEN to_jsonb(t) ELSE to_jsonb(t)-ARRAY['tarifa','total','pagos','incidencia'] END) ORDER BY inicio DESC,folio) FROM (
 SELECT r.arrived_at AS llegada,r.checkin_by AS "registradoPor",r.folio,r.starts_at AS inicio,r.expires_at AS vence,r.guest_name AS nombre,r.phone AS telefono,r.guests AS personas,r.table_ids AS mesas,
 r.unit_price_mxn AS tarifa,cardinality(r.table_ids)*r.unit_price_mxn AS total,
 coalesce(r.occasion,'') AS ocasion,coalesce(r.notes,'') AS notas,
 CASE WHEN r.status='apartado' AND r.expires_at<=now() THEN 'vencido' ELSE r.status END AS estado,
 coalesce((SELECT string_agg(DISTINCT p.incident,' · ') FROM payments p WHERE p.folio=r.folio AND p.incident<>''),'') AS incidencia,
 coalesce((SELECT jsonb_agg(jsonb_build_object('id',p.id,'estado',p.status,'importe',p.amount,'moneda',p.currency,'aprobado',p.approved_at,'metodo',p.method,'referencia',p.reference) ORDER BY p.updated_at DESC) FROM payments p WHERE p.folio=r.folio),'[]'::jsonb) AS pagos
 FROM reservations r) t),'[]'::jsonb),
 'cobros',coalesce((SELECT jsonb_agg(to_jsonb(d) ORDER BY dia DESC) FROM (
 SELECT (approved_at AT TIME ZONE 'America/Mexico_City')::date AS dia,sum(amount) AS total,count(*) AS cantidad
 FROM payments WHERE $4 AND status='approved' AND currency='MXN' AND approved_at IS NOT NULL GROUP BY 1)d),'[]'::jsonb),
 'mesas',coalesce((SELECT jsonb_agg(id ORDER BY id) FROM dining_tables),'[]'::jsonb),
 'mesasDetalle',coalesce((SELECT jsonb_agg(jsonb_build_object('id',id,'zona',zone,'sillas',seats,'forma',shape,'x',pos_x,'y',pos_y) ORDER BY id) FROM dining_tables),'[]'::jsonb),
 'bloqueos',coalesce((SELECT jsonb_agg(jsonb_build_object('id',id::text,'titulo',title,'inicio',starts_at,'mesas',table_ids,'notas',notes) ORDER BY starts_at DESC) FROM table_blocks),'[]'::jsonb),
 'horarios',$3::text[],
 'ahora',now(), 'minutosTurno',$1::int,'capacidadMinutos',(SELECT count(*) FROM dining_tables)*$1::int*$2::int)`, reservations.SittingMinutes, len(cfg.Hours), cfg.Hours, owner).Scan(&result)
	return result, err
}
func Dashboard(reader Reader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := reader.Dashboard(r.Context())
		if err != nil {
			http.Error(w, "No se pudo cargar la agenda.", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(data)
	}
}
