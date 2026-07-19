package analytics

import (
	"finans-app-backend/internal/http/middleware"
	"finans-app-backend/internal/http/response"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
)

const dateLayout = "2006-01-02"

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

func parseRange(r *http.Request) (from, to time.Time, err error) {
	q := r.URL.Query()
	fromStr := q.Get("from")
	toStr := q.Get("to")

	if fromStr != "" {
		from, err = time.Parse(dateLayout, fromStr)
		if err != nil {
			return from, to, err
		}
	} else {
		from = time.Now().AddDate(0, -6, 0)
	}

	if toStr != "" {
		to, err = time.Parse(dateLayout, toStr)
		if err != nil {
			return from, to, err
		}
		to = to.AddDate(0, 0, 1)
	} else {
		to = time.Now().AddDate(0, 0, 1)
	}

	return from, to, nil
}

// ExpensesByCategory godoc
// @Summary      Kategoriye göre harcama analizi
// @Tags         analytics
// @Produce      json
// @Security     BearerAuth
// @Param        from query string false "YYYY-MM-DD (varsayılan: 6 ay önce)"
// @Param        to query string false "YYYY-MM-DD (varsayılan: bugün)"
// @Param        group_by query string false "week|month (varsayılan: month)"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /analytics/expenses-by-category [get]
func (h *Handler) ExpensesByCategory(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	from, to, err := parseRange(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid from/to, expected YYYY-MM-DD")
		return
	}

	groupBy := r.URL.Query().Get("group_by")
	result, err := h.svc.ExpensesByCategory(r.Context(), userID, from, to, groupBy)
	if err != nil {
		switch err {
		case ErrInvalidGroupBy, ErrInvalidRange:
			response.Error(w, http.StatusBadRequest, err.Error())
		default:
			response.InternalError(w, err)
		}
		return
	}

	response.OK(w, result, "Expenses by category fetched")
}

// MonthlyOverview godoc
// @Summary      Aylık genel bakış
// @Tags         analytics
// @Produce      json
// @Security     BearerAuth
// @Param        year query int true "ör. 2026"
// @Param        month query int true "1-12"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /analytics/monthly-overview [get]
func (h *Handler) MonthlyOverview(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	q := r.URL.Query()
	year, err := strconv.Atoi(q.Get("year"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid year")
		return
	}
	month, err := strconv.Atoi(q.Get("month"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid month")
		return
	}

	result, err := h.svc.MonthlyOverview(r.Context(), userID, year, month)
	if err != nil {
		if err == ErrInvalidMonth {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.InternalError(w, err)
		return
	}

	response.OK(w, result, "Monthly overview fetched")
}

// IncomeSources godoc
// @Summary      Gelir kaynak dağılımı
// @Tags         analytics
// @Produce      json
// @Security     BearerAuth
// @Param        from query string false "YYYY-MM-DD (varsayılan: 6 ay önce)"
// @Param        to query string false "YYYY-MM-DD (varsayılan: bugün)"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /analytics/income-sources [get]
func (h *Handler) IncomeSources(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	from, to, err := parseRange(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid from/to, expected YYYY-MM-DD")
		return
	}

	result, err := h.svc.IncomeSources(r.Context(), userID, from, to)
	if err != nil {
		if err == ErrInvalidRange {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.InternalError(w, err)
		return
	}

	response.OK(w, result, "Income sources fetched")
}

// NetWorthHistory godoc
// @Summary      Net varlık trend geçmişi
// @Tags         analytics
// @Produce      json
// @Security     BearerAuth
// @Param        from query string false "YYYY-MM-DD (varsayılan: 6 ay önce)"
// @Param        to query string false "YYYY-MM-DD (varsayılan: bugün)"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /analytics/net-worth-history [get]
func (h *Handler) NetWorthHistory(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	from, to, err := parseRange(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid from/to, expected YYYY-MM-DD")
		return
	}

	result, err := h.svc.NetWorthHistory(r.Context(), userID, from, to)
	if err != nil {
		if err == ErrInvalidRange {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.InternalError(w, err)
		return
	}

	response.OK(w, result, "Net worth history fetched")
}

// @Summary      Portföy geçmişi (yatırım bazlı + toplam + net varlık)
// @Tags         analytics
// @Produce      json
// @Security     BearerAuth
// @Param        from query string false "YYYY-MM-DD (varsayılan: 6 ay önce)"
// @Param        to query string false "YYYY-MM-DD (varsayılan: bugün)"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /analytics/portfolio-history [get]
func (h *Handler) PortfolioHistory(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	from, to, err := parseRange(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid from/to, expected YYYY-MM-DD")
		return
	}

	result, err := h.svc.PortfolioHistory(r.Context(), userID, from, to)
	if err != nil {
		if err == ErrInvalidRange {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.InternalError(w, err)
		return
	}

	response.OK(w, result, "Portfolio history fetched")
}
