package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/patients"
	patientsmodels "github.com/tabibumrs/tabibu-server/modules/patients/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// PatientsDispatcher handles extension service_req messages for the patients domain.
type PatientsDispatcher struct {
	Service patients.Service
}

type listPatientsPayload struct {
	Query      string `json:"query"`
	Identifier string `json:"identifier"`
	Page       int    `json:"page"`
	PerPage    int    `json:"per_page"`
	Sort       string `json:"sort"`
	Order      string `json:"order"`
}

// listParams applies the same defaults ParseParams would (extensions talk
// JSON-RPC over stdio, not HTTP, so there's no *pine.Ctx to parse a query
// string from) — no HTTP-shaped validation errors here, an out-of-range
// value is just clamped/defaulted rather than rejected.
func (p listPatientsPayload) listParams() listquery.Params {
	page, perPage := p.Page, p.PerPage
	if page < 1 {
		page = listquery.DefaultPage
	}
	if perPage < 1 {
		perPage = listquery.DefaultPerPage
	}
	if perPage > listquery.MaxPerPage {
		perPage = listquery.MaxPerPage
	}
	sort := p.Sort
	if sort == "" {
		sort = "created_at"
	}
	order := listquery.SortOrder(p.Order)
	if order != listquery.OrderAsc && order != listquery.OrderDesc {
		order = listquery.OrderDesc
	}
	return listquery.Params{Page: page, PerPage: perPage, Sort: sort, Order: order}
}

type getPatientPayload struct {
	ID string `json:"id"`
}

func (d *PatientsDispatcher) Dispatch(ctx context.Context, method string, payload json.RawMessage) (json.RawMessage, error) {
	if d.Service == nil {
		return nil, fmt.Errorf("patients service not wired into Extension Runtime")
	}
	switch method {
	case "list":
		var p listPatientsPayload
		if len(payload) > 0 {
			if err := json.Unmarshal(payload, &p); err != nil {
				return nil, fmt.Errorf("patients.list: bad payload: %w", err)
			}
		}
		filters := patientsmodels.ListFilters{Query: p.Query, Identifier: p.Identifier}
		result, err := d.Service.ListPatients(ctx, filters, p.listParams(), nil)
		if err != nil {
			return nil, err
		}
		return json.Marshal(result)

	case "get":
		var p getPatientPayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return nil, fmt.Errorf("patients.get: bad payload: %w", err)
		}
		if p.ID == "" {
			return nil, fmt.Errorf("patients.get: id is required")
		}
		result, err := d.Service.GetPatient(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		return json.Marshal(result)

	case "register":
		var req patientsmodels.RegisterRequest
		if err := json.Unmarshal(payload, &req); err != nil {
			return nil, fmt.Errorf("patients.register: bad payload: %w", err)
		}
		result, err := d.Service.Register(ctx, auth.Claims{UserID: auth.SystemUserID, IsSuperAdmin: true}, req)
		if err != nil {
			return nil, err
		}
		return json.Marshal(result)

	default:
		return nil, fmt.Errorf("patients: unknown method %q", method)
	}
}
