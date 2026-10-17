package instrumentprices

import (
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/http/response"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

const dateLayout = "2006-01-02"

// Get godoc
// @Summary      Hisse/Fon fiyatını getir (Faz 2.5)
// @Tags         instrument-prices
// @Produce      json
// @Security     BearerAuth
// @Param        instrument_type path string true "hisse veya fon"
// @Param        code path string true "Hisse/Fon kodu"
// @Param        date query string false "YYYY-MM-DD, verilmezse en güncel kayıt"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /instrument-prices/{instrument_type}/{code} [get]
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	instrumentType := chi.URLParam(r, "instrument_type")
	code := chi.URLParam(r, "code")

	var date *time.Time
	if raw := r.URL.Query().Get("date"); raw != "" {
		d, err := time.Parse(dateLayout, raw)
		if err != nil {
			response.Error(w, http.StatusBadRequest, apperr.InvalidDate.Field("date"))
			return
		}
		date = &d
	}

	p, err := h.svc.Get(r.Context(), instrumentType, code, date)
	if err != nil {
		switch err {
		case ErrInvalidInstrumentType:
			response.Error(w, http.StatusBadRequest, err)
		case ErrInstrumentPriceNotFound:
			response.Error(w, http.StatusNotFound, err)
		default:
			response.Fail(w, err)
		}
		return
	}

	response.OK(w, p, "Instrument price fetched")
}
