package handlers

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/auth"
	"github.com/gorilla/websocket"
)

// ProxyUI forwards GET /v1/ui/:name/* to the extension's UI server.
//
// Auth: the caller must supply the extension JWT via ?token= or Authorization: Bearer.
// The token is issued by GET /v1/extensions/:name/token (user JWT auth flow).
func (h *Handler) ProxyUI(c *pine.Ctx) error {
	name := c.Params("name")
	// Validate the extension token.
	tok := c.Query("token")
	if tok == "" {
		tok = strings.TrimPrefix(c.Header("Authorization"), "Bearer ")
	}
	if tok == "" {
		return c.Status(http.StatusUnauthorized).JSON(map[string]string{"error": "token required"})
	}
	claims, err := auth.ParseExtensionToken(tok, h.extViewSecret)
	if err != nil || claims.Subject != name {
		return c.Status(http.StatusUnauthorized).JSON(map[string]string{"error": "invalid token"})
	}

	// Fetch the extension so we have its dev-mode port.
	ext, err := h.repo.GetExtension(c.Context(), name)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(map[string]string{"error": "extension not found"})
	}

	allocatedPort, _ := h.runtime.PortFor(name)
	target := h.resolveUIHost(name, ext.UIPort, allocatedPort)
	proxy := h.cachedProxy(target)

	// Strip the /v1/ui/:name prefix so the extension sees paths from /.
	originalPath := c.Request.URL.Path
	prefix := "/v1/ui/" + name
	c.Request.URL.Path = strings.TrimPrefix(originalPath, prefix)
	if c.Request.URL.Path == "" {
		c.Request.URL.Path = "/"
	}

	proxy.ServeHTTP(c.Response, c.Request)
	return nil
}

// LogsWS proxies GET /v1/extensions/:name/logs/ws to the extension's
// /ws/logs WebSocket endpoint on the backend port.
func (h *Handler) LogsWS(c *pine.Ctx) error {
	name := c.Params("name")

	allocatedPort, ok := h.runtime.PortFor(name)
	if !ok {
		return c.Status(http.StatusNotFound).JSON(map[string]string{"error": "extension not running"})
	}
	backendHost := h.resolveExtensionHost(name, allocatedPort)
	wsURL := "ws" + strings.TrimPrefix(backendHost, "http") + "/ws/logs"

	// Upgrade the inbound connection.
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
	inbound, err := upgrader.Upgrade(c.Response, c.Request, nil)
	if err != nil {
		logger.Error("logs ws: upgrade failed: " + err.Error())
		return nil
	}
	defer inbound.Close()

	// Dial the extension.
	outbound, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		logger.Error("logs ws: dial extension failed: " + err.Error())
		inbound.WriteMessage(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseInternalServerErr, "extension unavailable"))
		return nil
	}
	defer outbound.Close()

	// Pipe frames bidirectionally until either side closes.
	done := make(chan struct{}, 2)

	forward := func(src, dst *websocket.Conn) {
		defer func() { done <- struct{}{} }()
		for {
			mt, msg, err := src.ReadMessage()
			if err != nil {
				return
			}
			if err := dst.WriteMessage(mt, msg); err != nil {
				return
			}
		}
	}

	go forward(outbound, inbound)
	go forward(inbound, outbound)
	<-done
	return nil
}

// resolveUIHost returns the target base URL for UI traffic.
// Dev: routes to Vite dev server on UIPort (manifest extension.ui.dev_port, stored in DB).
// Prod: routes to the extension binary's Pine server which serves ui/dist/ as a SPA.
// Extensions always run as child processes on localhost — container DNS is never used.
func (h *Handler) resolveUIHost(_ string, uiPort *int, backendPort int) string {
	if h.devMode {
		port := 5173 // Vite default; overridden by manifest extension.ui.dev_port
		if uiPort != nil {
			port = *uiPort
		}
		return fmt.Sprintf("http://localhost:%d", port)
	}
	return fmt.Sprintf("http://localhost:%d", backendPort)
}

// resolveExtensionHost returns the target base URL for the extension's Go binary.
// Extensions are child processes — always on localhost regardless of deployment mode.
func (h *Handler) resolveExtensionHost(_ string, backendPort int) string {
	return fmt.Sprintf("http://localhost:%d", backendPort)
}

// cachedProxy returns a cached httputil.ReverseProxy for the given target URL.
func (h *Handler) cachedProxy(target string) *httputil.ReverseProxy {
	if v, ok := h.proxies.Load(target); ok {
		return v.(*httputil.ReverseProxy)
	}
	t, _ := url.Parse(target)
	proxy := httputil.NewSingleHostReverseProxy(t)
	actual, _ := h.proxies.LoadOrStore(target, proxy)
	return actual.(*httputil.ReverseProxy)
}
