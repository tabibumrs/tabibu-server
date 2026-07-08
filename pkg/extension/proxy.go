package extension

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/extension/services"
)

// ServiceProxy dispatches service_req messages from extensions to the
// appropriate domain service. Domain service implementations are injected via
// NewServiceProxy when the Runtime is constructed.
type ServiceProxy struct {
	patients *services.PatientsDispatcher
}

func NewServiceProxy(patientsService patients.Service) *ServiceProxy {
	return &ServiceProxy{
		patients: &services.PatientsDispatcher{Service: patientsService},
	}
}

// Dispatch handles an inbound service_req from an extension and returns the
// response payload to write back as a service_res.
func (p *ServiceProxy) Dispatch(ctx context.Context, req ServiceReqPayload) (json.RawMessage, error) {
	switch req.Service {
	case "patients":
		return p.patients.Dispatch(ctx, req.Method, req.Payload)
	default:
		return nil, fmt.Errorf("service %q not yet implemented in Extension Runtime", req.Service)
	}
}
