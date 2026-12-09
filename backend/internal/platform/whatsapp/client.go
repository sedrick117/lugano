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
)

// Client envía mensajes de WhatsApp a través del puente local HTTP.
type Client struct {
	BridgeURL string
	HTTP      *http.Client
}

type sendRequest struct {
	To   string `json:"to"`
	Text string `json:"text"`
}

type sendResponse struct {
	OK    bool   `json:"ok"`
	ID    string `json:"id"`
	Error string `json:"error"`
}

// SendText envía un mensaje de texto y devuelve el ID externo del mensaje.
func (c Client) SendText(ctx context.Context, to, body string) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(c.BridgeURL), "/")
	if base == "" {
		return "", errors.New("WA_BRIDGE_URL no configurado")
	}
	if strings.TrimSpace(to) == "" {
		return "", errors.New("destinatario de WhatsApp vacío")
	}
	if strings.TrimSpace(body) == "" {
		return "", errors.New("mensaje de WhatsApp vacío")
	}

	raw, err := json.Marshal(sendRequest{To: to, Text: body})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/send", bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout:   15 * time.Second,
			Transport: &http.Transport{Proxy: nil},
		}
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}

	var out sendResponse
	_ = json.Unmarshal(respBytes, &out)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || !out.OK {
		if out.Error != "" {
			return "", fmt.Errorf("whatsapp bridge HTTP %d: %s", resp.StatusCode, out.Error)
		}
		return "", fmt.Errorf("whatsapp bridge HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}
	return out.ID, nil
}
