package exchangerates

import (
	"encoding/json"
	"finans-app-backend/internal/http/response"
	"net/http"
	"time"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

const dateLayout = "2006-01-02"

// List godoc
// @Summary      Döviz kurlarını listele
// @Tags         exchange-rates
// @Produce      json
// @Security     BearerAuth
// @Param        currency_pair query string false "ör. USDTRY"
// @Success      200 {object} response.APIResponse
// @Router       /exchange-rates [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	currencyPair := r.URL.Query().Get("currency_pair")
	list, err := h.svc.List(r.Context(), currencyPair)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(w, list, "Exchange rates fetched")
}

// Latest godoc
// @Summary      En güncel döviz kurunu getir
// @Tags         exchange-rates
// @Produce      json
// @Security     BearerAuth
// @Param        currency_pair query string false "ör. USDTRY (varsayılan)"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /exchange-rates/latest [get]
func (h *Handler) Latest(w http.ResponseWriter, r *http.Request) {
	currencyPair := r.URL.Query().Get("currency_pair")
	e, err := h.svc.Latest(r.Context(), currencyPair)
	if err != nil {
		if err == ErrExchangeRateNotFound {
			response.Error(w, http.StatusNotFound, "Exchange rate not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(w, e, "Latest exchange rate fetched")
}

type exchangeRateReq struct {
	CurrencyPair  string  `json:"currency_pair"`
	Rate          float64 `json:"rate"`
	EffectiveDate string  `json:"effective_date"`
}

// Create godoc
// @Summary      Manuel döviz kuru girişi
// @Tags         exchange-rates
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body exchangeRateReq true "Kur bilgileri"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /exchange-rates [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req exchangeRateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	var effectiveDate time.Time
	if req.EffectiveDate != "" {
		var err error
		effectiveDate, err = time.Parse(dateLayout, req.EffectiveDate)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid effective_date, expected YYYY-MM-DD")
			return
		}
	}

	e, err := h.svc.Create(r.Context(), req.CurrencyPair, req.Rate, effectiveDate)
	if err != nil {
		switch err {
		case ErrInvalidRate, ErrEffectiveDateRequired:
			response.Error(w, http.StatusBadRequest, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	response.Created(w, e, "Exchange rate recorded")
}
