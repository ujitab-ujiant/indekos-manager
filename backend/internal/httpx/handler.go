package httpx

import (
	"net/http"

	"indekos/backend/internal/domain/devadmin"
	"indekos/backend/internal/domain/identitas"
	"indekos/backend/internal/domain/onboarding"
)

// APIHandler menyatukan seluruh handler endpoint OpenAPI ServerInterface.
type APIHandler struct {
	health       *HealthHandler
	identitas    *identitas.Service
	onboarding   *onboarding.Service
	devadmin     *devadmin.Service
	cookieSecure bool
}

func NewAPIHandler(
	pinger ReadinessPinger,
	identitasSvc *identitas.Service,
	onboardingSvc *onboarding.Service,
	devadminSvc *devadmin.Service,
	cookieSecure bool,
) *APIHandler {
	return &APIHandler{
		health:       NewHealthHandler(pinger),
		identitas:    identitasSvc,
		onboarding:   onboardingSvc,
		devadmin:     devadminSvc,
		cookieSecure: cookieSecure,
	}
}

func (h *APIHandler) GetHealthz(w http.ResponseWriter, r *http.Request) {
	h.health.GetHealthz(w, r)
}

func (h *APIHandler) GetReadyz(w http.ResponseWriter, r *http.Request) {
	h.health.GetReadyz(w, r)
}
