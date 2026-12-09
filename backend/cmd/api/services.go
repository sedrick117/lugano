package main

import (
	"context"
	"fmt"
	"log"
	"lugano/internal/features/events"
	"lugano/internal/features/menu"
	"lugano/internal/features/notifications"
	"lugano/internal/features/payments"
	"lugano/internal/features/quotes"
	"lugano/internal/features/reports"
	"lugano/internal/features/reservations"
	"lugano/internal/features/settings"
	"lugano/internal/platform/auth"
	"lugano/internal/platform/stripe"
	"lugano/internal/platform/whatsapp"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func modules(mux *http.ServeMux, pool *pgxpool.Pool, zone *time.Location, resSvc reservations.Service) {
	admin := &auth.Admin{Pool: pool}
	if seeded, err := admin.EnsureDefaultUsers(context.Background()); err != nil {
		log.Fatal("No se pudieron inicializar los usuarios del panel: ", err)
	} else if len(seeded) > 0 {
		var sb strings.Builder
		sb.WriteString("Usuarios iniciales del panel de Lugano (contraseñas hasheadas con bcrypt en PostgreSQL)\n")
		sb.WriteString("====================================================================================\n")
		for _, u := range seeded {
			sb.WriteString(fmt.Sprintf("Usuario: %-12s | Rol: %-9s | Nombre: %-22s | Contraseña: %s\n", u.Username, u.Role, u.Nombre, u.Password))
		}
		outPath := filepath.Join("..", ".local", "usuarios-panel.txt")
		if err := os.MkdirAll(filepath.Dir(outPath), 0o700); err == nil {
			_ = os.WriteFile(outPath, []byte(sb.String()), 0o600)
		}
	}

	if spec := os.Getenv("PANEL_USERS"); strings.TrimSpace(spec) != "" {
		if users, err := admin.EnsureListedUsers(context.Background(), spec); err != nil {
			log.Print("[panel] usuarios de PANEL_USERS: ", err)
		} else {
			log.Printf("[panel] usuarios listos desde PANEL_USERS: %s", strings.Join(users, ", "))
		}
	}

	admin.Routes(mux)
	quotes.API{Pool: pool}.Routes(mux, admin)
	events.API{Pool: pool, Zone: zone, Now: time.Now}.Routes(mux, admin)
	mux.HandleFunc("GET /api/admin/agenda", admin.Guard(reports.Dashboard(reports.Repo{Pool: pool})))
	mux.HandleFunc("GET /admin", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "../frontend/dist/index.html")
	})

	bridgeURL := strings.TrimSpace(os.Getenv("WA_BRIDGE_URL"))
	if bridgeURL == "" {
		bridgeURL = "http://127.0.0.1:3001"
	}
	waClient := whatsapp.Client{BridgeURL: bridgeURL, Token: strings.TrimSpace(os.Getenv("WA_BRIDGE_TOKEN"))}
	notifRepo := notifications.Repo{Pool: pool}
	public := strings.TrimRight(os.Getenv("PUBLIC_BASE_URL"), "/")
	notifWorker := notifications.Worker{
		Store:      notifRepo,
		Sender:     waClient,
		Zone:       zone,
		Now:        time.Now,
		OwnerPhone: strings.TrimSpace(os.Getenv("OWNER_WHATSAPP_PHONE")),
		PublicURL:  public,
		Kick:       make(chan struct{}, 1),
	}
	go notifWorker.Run(context.Background())
	notifications.API{Store: notifRepo, Settings: notifRepo, Sender: waClient, Linker: waClient, Wake: notifWorker.Wake, Fallback: notifWorker.OwnerPhone}.Routes(mux, admin)

	repo := payments.Repo{Pool: pool}
	service := payments.Service{Ledger: repo, Notify: notifWorker.Wake}
	u, e := url.Parse(public)
	token := os.Getenv("STRIPE_SECRET_KEY")
	secret := os.Getenv("STRIPE_WEBHOOK_SECRET")
	var closer func(context.Context, string) error
	if strings.HasPrefix(token, "sk_test_") && e == nil && (u.Scheme == "https" || (u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"))) && u.Host != "" && u.User == nil && u.RawQuery == "" && u.Fragment == "" {
		client := stripe.Client{Token: token, PublicURL: public, HTTP: &http.Client{Timeout: 10 * time.Second}}
		service.Gateway = client
		closer = client.Expire
		go service.Poll(context.Background(), repo, client)
	}
	service.Routes(mux, repo, secret)
	service.AdminRoutes(mux, admin, repo)
	resSvc.Notify = notifWorker.Wake
	resSvc.AdminRoutes(mux, admin, pool, closer)
	settings.API{
		Pool:          pool,
		StripeActivo:  service.Gateway != nil,
		WebhookActivo: secret != "",
	}.Routes(mux, admin)

	menu.API{Pool: pool}.Routes(mux, admin)
}
