// Package apierr provides a single shared shape for handler error responses
// so every module returns { "error": "...", "code": "..." } instead of each
// handler building an ad hoc map literal. Prefer Error/h.Error (codes.go,
// responder.go) for everything, including internal errors — pass the real
// error as the optional trailing argument (e.g. h.Error(c, apierr.CodeInternal, err))
// and it's logged server-side without leaking into the client response.
// Respond is the low-level primitive Error builds on, and stays public only
// as an escape hatch for messages that are genuinely dynamic at runtime
// (forwarded upstream errors, echoed invalid input).
package apierr

import "github.com/BryanMwangi/pine"

type response struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

// Respond writes a structured error response with a stable, machine-readable
// code alongside the human-readable message.
func Respond(c *pine.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(response{Error: message, Code: code})
}
