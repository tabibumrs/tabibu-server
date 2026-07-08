package apierr

import "github.com/BryanMwangi/pine"

// Responder is embedded anonymously in every module's Handler struct so
// handlers can call h.Error(c, code) instead of apierr.Error(c, code) —
// purely ergonomic, same underlying function. Middleware has no Handler
// struct to embed into, so it calls apierr.Error(c, code) directly.
type Responder struct{}

func (Responder) Error(c *pine.Ctx, code Code, errs ...error) error {
	return Error(c, code, errs...)
}
