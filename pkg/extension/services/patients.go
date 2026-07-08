package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients"
	patientsmodels "github.com/Nexus-Labs-254/Tabibu-Server/modules/patients/models"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/auth"
)

// PatientsDispatcher handles extension service_req messages for the patients domain.
type PatientsDispatcher struct {
	Service patients.Service
}

type listPatientsPayload struct {
	Query string `json:"query"`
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
		result, err := d.Service.ListPatients(ctx, p.Query)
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
