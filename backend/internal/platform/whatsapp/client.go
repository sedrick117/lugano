package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"lugano/internal/features/notifications"
)

// Client habla con el puente de WhatsApp (Baileys + PHP). Token, si existe,
// viaja en X-Bridge-Token para que el puente no acepte órdenes de terceros.
type Client struct {
	BridgeURL string
	Token     string
	HTTP      *http.Client
}

func (c Client) do(ctx context.Context, method, path string, in, out any, timeout time.Duration) error {
	base := strings.TrimRight(strings.TrimSpace(c.BridgeURL), "/")
	if base == "" {
		return errors.New("WA_BRIDGE_URL no configurado")
	}
	var body io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, base+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		req.Header.Set("X-Bridge-Token", c.Token)
	}
	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = &http.Client{Timeout: timeout, Transport: &http.Transport{Proxy: nil}}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("puente de WhatsApp sin respuesta (%s)", base)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	var envelope struct {
		OK    *bool  `json:"ok"`
		Error string `json:"error"`
	}
	_ = json.Unmarshal(raw, &envelope)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || (envelope.OK != nil && !*envelope.OK) {
		if envelope.Error != "" {
			return errors.New(envelope.Error)
		}
		return fmt.Errorf("puente HTTP %d", resp.StatusCode)
	}
	if out != nil {
		return json.Unmarshal(raw, out)
	}
	return nil
}

// SendText envía un mensaje de texto y devuelve el ID externo del mensaje.
func (c Client) SendText(ctx context.Context, to, body string) (string, error) {
	if strings.TrimSpace(to) == "" {
		return "", errors.New("destinatario de WhatsApp vacío")
	}
	if strings.TrimSpace(body) == "" {
		return "", errors.New("mensaje de WhatsApp vacío")
	}
	var out struct {
		ID string `json:"id"`
	}
	err := c.do(ctx, http.MethodPost, "/send", map[string]string{"to": to, "text": body}, &out, 20*time.Second)
	return out.ID, err
}

// Status consulta qué número está vinculado y, si hace falta, el QR para vincular.
func (c Client) Status(ctx context.Context) (notifications.BotStatus, error) {
	var out struct {
		State string `json:"state"`
		QR    string `json:"qr"`
		User  *struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"user"`
	}
	if err := c.do(ctx, http.MethodGet, "/status", nil, &out, 5*time.Second); err != nil {
		return notifications.BotStatus{State: "sin_conexion"}, err
	}
	st := notifications.BotStatus{State: out.State, QR: out.QR, Online: out.State == "connected"}
	if out.User != nil {
		st.Name = out.User.Name
		id := out.User.ID
		if i := strings.IndexAny(id, ":@"); i > 0 {
			id = id[:i]
		}
		if id != "" {
			st.Phone = "+" + id
		}
	}
	return st, nil
}

// Pair cierra la sesión actual y pide un código de vinculación para el número nuevo.
func (c Client) Pair(ctx context.Context, phone string) (string, error) {
	var out struct {
		Code string `json:"code"`
	}
	err := c.do(ctx, http.MethodPost, "/pair", map[string]string{"phone": phone}, &out, 45*time.Second)
	return out.Code, err
}

// Logout desvincula el número actual; el puente genera un QR nuevo.
func (c Client) Logout(ctx context.Context) error {
	return c.do(ctx, http.MethodPost, "/logout", map[string]string{}, nil, 20*time.Second)
}
