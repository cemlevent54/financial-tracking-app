package networth

import (
	"encoding/json"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/http/middleware"
	"finans-app-backend/internal/http/response"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func userIDFromContext(r *http.Request) (uuid.UUID, bool) {
	idStr, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok {
		return uuid.UUID{}, false
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.UUID{}, false
	}
	return id, true
}

const dateLayout = "2006-01-02"
const manualSource = "manual"

// List godoc
// @Summary      Net varlık geçmişini listele
// @Tags         net-worth
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.APIResponse
// @Router       /net-worth-snapshots [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, apperr.Unauthorized)
		return
	}

	list, err := h.svc.List(r.Context(), userID)
	if err != nil {
		response.Fail(w, err)
		return
	}
	response.OK(w, list, "Net worth snapshots fetched")
}

// Latest godoc
// @Summary      Güncel net varlığı getir
// @Tags         net-worth
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /net-worth-snapshots/latest [get]
func (h *Handler) Latest(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, apperr.Unauthorized)
		return
	}

	s, err := h.svc.Latest(r.Context(), userID)
	if err != nil {
		if err == ErrSnapshotNotFound {
			response.Error(w, http.StatusNotFound, err)
			return
		}
		response.Fail(w, err)
		return
	}
	response.OK(w, s, "Latest net worth snapshot fetched")
}

type createReq struct {
	SnapshotDate string  `json:"snapshot_date"`
	Note         *string `json:"note"`
}

// Create godoc
// @Summary      Manuel net varlık anlık görüntüsü oluştur
// @Tags         net-worth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body createReq false "Anlık görüntü bilgileri (opsiyonel)"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /net-worth-snapshots [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, apperr.Unauthorized)
		return
	}

	var req createReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		response.Error(w, http.StatusBadRequest, apperr.InvalidJSON)
		return
	}

	var snapshotDate time.Time
	if req.SnapshotDate != "" {
		var err error
		snapshotDate, err = time.Parse(dateLayout, req.SnapshotDate)
		if err != nil {
			response.Error(w, http.StatusBadRequest, apperr.InvalidDate.Field("snapshot_date"))
			return
		}
	} else {
		snapshotDate = time.Now()
	}

	s, err := h.svc.Compute(r.Context(), userID, snapshotDate, manualSource, req.Note)
	if err != nil {
		if err == ErrExchangeRateRequired {
			response.Error(w, http.StatusBadRequest, err)
			return
		}
		response.Fail(w, err)
		return
	}

	response.Created(w, s, "Net worth snapshot created")
}
