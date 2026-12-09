package main

import (
	"context"
	"log"
	"lugano/internal/features/reservations"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("Falta DATABASE_URL")
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		log.Fatal("Configuración de PostgreSQL inválida")
	}
	defer pool.Close()
	if err = pool.Ping(ctx); err != nil {
		log.Fatal("PostgreSQL no está disponible")
	}
	zone, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	resSvc := reservations.Service{Store: reservations.Repository{Pool: pool}, Zone: zone, Now: time.Now}
	modules(mux, pool, zone, resSvc)
	resSvc.Routes(mux)
	go func() {
		for range time.Tick(time.Minute) {
			if _, err := pool.Exec(ctx, `WITH pending AS (SELECT folio FROM reservations WHERE status='apartado' AND expires_at<=now() FOR UPDATE SKIP LOCKED) UPDATE reservations SET status='vencido' FROM pending WHERE reservations.folio=pending.folio`); err != nil {
				log.Print(err)
			}
		}
	}()
	mux.Handle("/", spa("../frontend/dist"))
	addr := "127.0.0.1:8786"
	if port := os.Getenv("PORT"); port != "" {
		addr = "0.0.0.0:" + port
	}
	server := http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Println("Lugano en http://" + server.Addr)
	log.Fatal(server.ListenAndServe())
}

// spa sirve los archivos del sitio y responde index.html en las rutas de la
// aplicación (/pago/..., /ticket/..., /admin/...) para que funcionen al recargar.
func spa(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := filepath.ToSlash(filepath.Clean("/" + r.URL.Path))
		if clean != "/" && !strings.HasPrefix(clean, "/api/") && filepath.Ext(clean) == "" {
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(clean))); err != nil {
				w.Header().Set("Cache-Control", "no-cache")
				http.ServeFile(w, r, filepath.Join(dir, "index.html"))
				return
			}
		}
		if strings.HasPrefix(clean, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		files.ServeHTTP(w, r)
	})
}
