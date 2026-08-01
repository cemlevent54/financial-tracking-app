package investments

import (
	"context"
	"encoding/json"
	"finans-app-backend/infrastructure/externalapi"
	"finans-app-backend/internal/http/middleware"
	"finans-app-backend/internal/http/response"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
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

type investmentTypeReq struct {
	Name     string `json:"name"`
	ColorHex string `json:"color_hex"`
}

// ListTypes godoc
// @Summary      Yatırım türlerini listele
// @Tags         investment-types
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.APIResponse
// @Router       /investment-types [get]
func (h *Handler) ListTypes(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	list, err := h.svc.ListTypes(r.Context(), userID)
	if err != nil {
		response.InternalError(w, err)
		return
	}
	response.OK(w, list, "Investment types fetched")
}

// CreateType godoc
// @Summary      Yatırım türü oluştur
// @Tags         investment-types
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body investmentTypeReq true "Tür bilgileri"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /investment-types [post]
func (h *Handler) CreateType(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req investmentTypeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	t, err := h.svc.CreateType(r.Context(), userID, req.Name, req.ColorHex)
	if err != nil {
		switch err {
		case ErrNameRequired, ErrColorHexRequired:
			response.Error(w, http.StatusBadRequest, err.Error())
		default:
			response.InternalError(w, err)
		}
		return
	}

	response.Created(w, t, "Investment type created")
}

// UpdateType godoc
// @Summary      Yatırım türü güncelle
// @Tags         investment-types
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Tür ID"
// @Param        body body investmentTypeReq true "Tür bilgileri"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /investment-types/{id} [put]
func (h *Handler) UpdateType(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid investment type id")
		return
	}

	var req investmentTypeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	t, err := h.svc.UpdateType(r.Context(), id, userID, req.Name, req.ColorHex)
	if err != nil {
		switch err {
		case ErrNameRequired, ErrColorHexRequired:
			response.Error(w, http.StatusBadRequest, err.Error())
		case ErrInvestmentTypeNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.InternalError(w, err)
		}
		return
	}

	response.OK(w, t, "Investment type updated")
}

type investmentReq struct {
	InvestmentTypeID string  `json:"investment_type_id"`
	Name             string  `json:"name"`
	CustodyName      *string `json:"custody_name"`
	Currency         string  `json:"currency"`
	SymbolCode       *string `json:"symbol_code"`
	InstrumentMarket *string `json:"instrument_market"`
	Note             *string `json:"note"`
}

func normalizeOptional(s *string) *string {
	if s == nil || *s == "" {
		return nil
	}
	return s
}

// List godoc
// @Summary      Yatırımları listele
// @Tags         investments
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.APIResponse
// @Router       /investments [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	list, err := h.svc.List(r.Context(), userID)
	if err != nil {
		response.InternalError(w, err)
		return
	}
	response.OK(w, list, "Investments fetched")
}

// Create godoc
// @Summary      Yatırım oluştur
// @Tags         investments
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body investmentReq true "Yatırım bilgileri"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /investments [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req investmentReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	typeID, err := uuid.Parse(req.InvestmentTypeID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid investment_type_id")
		return
	}

	inv, err := h.svc.Create(r.Context(), userID, typeID, req.Name, req.CustodyName, req.Currency,
		normalizeOptional(req.SymbolCode), normalizeOptional(req.InstrumentMarket), req.Note)
	if err != nil {
		switch err {
		case ErrNameRequired, ErrInvestmentTypeRequired, ErrInvalidCurrency,
			ErrInstrumentMarketRequired, ErrInstrumentMarketNotAllowed, ErrInvalidInstrumentMarket:
			response.Error(w, http.StatusBadRequest, err.Error())
		default:
			response.InternalError(w, err)
		}
		return
	}

	response.Created(w, inv, "Investment created")
}

// Get godoc
// @Summary      Yatırım getir
// @Tags         investments
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Yatırım ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /investments/{id} [get]
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid investment id")
		return
	}

	inv, err := h.svc.Get(r.Context(), id, userID)
	if err != nil {
		if err == ErrInvestmentNotFound {
			response.Error(w, http.StatusNotFound, "Investment not found")
			return
		}
		response.InternalError(w, err)
		return
	}

	response.OK(w, inv, "Investment fetched")
}

// Update godoc
// @Summary      Yatırım güncelle
// @Tags         investments
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Yatırım ID"
// @Param        body body investmentReq true "Yatırım bilgileri"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /investments/{id} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid investment id")
		return
	}

	var req investmentReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	typeID, err := uuid.Parse(req.InvestmentTypeID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid investment_type_id")
		return
	}

	inv, err := h.svc.Update(r.Context(), id, userID, typeID, req.Name, req.CustodyName, req.Currency,
		normalizeOptional(req.SymbolCode), normalizeOptional(req.InstrumentMarket), req.Note)
	if err != nil {
		switch err {
		case ErrNameRequired, ErrInvestmentTypeRequired, ErrInvalidCurrency,
			ErrInstrumentMarketRequired, ErrInstrumentMarketNotAllowed, ErrInvalidInstrumentMarket:
			response.Error(w, http.StatusBadRequest, err.Error())
		case ErrInvestmentNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.InternalError(w, err)
		}
		return
	}

	response.OK(w, inv, "Investment updated")
}

// Delete godoc
// @Summary      Yatırım sil (soft delete)
// @Tags         investments
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Yatırım ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /investments/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid investment id")
		return
	}

	if err := h.svc.Delete(r.Context(), id, userID); err != nil {
		if err == ErrInvestmentNotFound {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.InternalError(w, err)
		return
	}

	response.OK(w, nil, "Investment deleted")
}

type investmentValueReq struct {
	Value     float64 `json:"value"`
	ValueDate string  `json:"value_date"`
	Note      *string `json:"note"`
}

// ListValues godoc
// @Summary      Yatırım değer geçmişi
// @Tags         investments
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Yatırım ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /investments/{id}/values [get]
func (h *Handler) ListValues(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	investmentID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid investment id")
		return
	}

	list, err := h.svc.ListValues(r.Context(), investmentID, userID)
	if err != nil {
		if err == ErrInvestmentNotFound {
			response.Error(w, http.StatusNotFound, "Investment not found")
			return
		}
		response.InternalError(w, err)
		return
	}

	response.OK(w, list, "Investment values fetched")
}

// CreateValue godoc
// @Summary      Yeni değer girişi ekle
// @Tags         investments
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Yatırım ID"
// @Param        body body investmentValueReq true "Değer bilgileri"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /investments/{id}/values [post]
func (h *Handler) CreateValue(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	investmentID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid investment id")
		return
	}

	var req investmentValueReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	var valueDate time.Time
	if req.ValueDate != "" {
		valueDate, err = time.Parse(dateLayout, req.ValueDate)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid value_date, expected YYYY-MM-DD")
			return
		}
	} else {
		valueDate = time.Now()
	}

	v, err := h.svc.AddValue(r.Context(), investmentID, userID, req.Value, valueDate, req.Note)
	if err != nil {
		switch err {
		case ErrInvalidValue:
			response.Error(w, http.StatusBadRequest, err.Error())
		case ErrInvestmentNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.InternalError(w, err)
		}
		return
	}

	response.Created(w, v, "Investment value recorded")
}

// UpdateValue godoc
// @Summary      Değer girişini düzenle
// @Tags         investments
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Yatırım ID"
// @Param        valueId path string true "Değer ID"
// @Param        body body investmentValueReq true "Değer bilgileri"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /investments/{id}/values/{valueId} [put]
func (h *Handler) UpdateValue(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	investmentID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid investment id")
		return
	}
	valueID, err := uuid.Parse(chi.URLParam(r, "valueId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid value id")
		return
	}

	var req investmentValueReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	var valueDate time.Time
	if req.ValueDate != "" {
		valueDate, err = time.Parse(dateLayout, req.ValueDate)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid value_date, expected YYYY-MM-DD")
			return
		}
	}

	v, err := h.svc.UpdateValue(r.Context(), investmentID, valueID, userID, req.Value, valueDate, req.Note)
	if err != nil {
		switch err {
		case ErrInvalidValue:
			response.Error(w, http.StatusBadRequest, err.Error())
		case ErrInvestmentNotFound, ErrInvestmentValueNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.InternalError(w, err)
		}
		return
	}

	response.OK(w, v, "Investment value updated")
}

// DeleteValue godoc
// @Summary      Değer girişini sil
// @Tags         investments
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Yatırım ID"
// @Param        valueId path string true "Değer ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /investments/{id}/values/{valueId} [delete]
func (h *Handler) DeleteValue(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	investmentID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid investment id")
		return
	}
	valueID, err := uuid.Parse(chi.URLParam(r, "valueId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid value id")
		return
	}

	if err := h.svc.DeleteValue(r.Context(), investmentID, valueID, userID); err != nil {
		switch err {
		case ErrInvestmentNotFound, ErrInvestmentValueNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.InternalError(w, err)
		}
		return
	}

	response.OK(w, nil, "Investment value deleted")
}

type unitTransactionReq struct {
	QuantityDelta   float64 `json:"quantity_delta"`
	TransactionDate string  `json:"transaction_date"`
	Note            *string `json:"note"`
}

// ListUnitTransactions godoc
// @Summary      Hisse/Fon adet hareketi geçmişi (Faz 2.5)
// @Tags         investments
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Yatırım ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /investments/{id}/unit-transactions [get]
func (h *Handler) ListUnitTransactions(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	investmentID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid investment id")
		return
	}

	list, err := h.svc.ListUnitTransactions(r.Context(), investmentID, userID)
	if err != nil {
		if err == ErrInvestmentNotFound {
			response.Error(w, http.StatusNotFound, "Investment not found")
			return
		}
		response.InternalError(w, err)
		return
	}

	response.OK(w, list, "Unit transactions fetched")
}

// CreateUnitTransaction godoc
// @Summary      Hisse/Fon adet hareketi ekle (Faz 2.5)
// @Tags         investments
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Yatırım ID"
// @Param        body body unitTransactionReq true "Adet hareketi (pozitif=alım, negatif=satım)"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /investments/{id}/unit-transactions [post]
func (h *Handler) CreateUnitTransaction(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	investmentID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid investment id")
		return
	}

	var req unitTransactionReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	var transactionDate time.Time
	if req.TransactionDate != "" {
		transactionDate, err = time.Parse(dateLayout, req.TransactionDate)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid transaction_date, expected YYYY-MM-DD")
			return
		}
	} else {
		transactionDate = time.Now()
	}

	t, err := h.svc.AddUnitTransaction(r.Context(), investmentID, userID, req.QuantityDelta, transactionDate, req.Note)
	if err != nil {
		switch err {
		case ErrInvalidQuantityDelta, ErrSymbolCodeRequired:
			response.Error(w, http.StatusBadRequest, err.Error())
		case ErrInvestmentNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.InternalError(w, err)
		}
		return
	}

	response.Created(w, t, "Unit transaction recorded")
}

// ComputeValue godoc
// @Summary      Hisse/Fon güncel değerini şimdi hesapla (Faz 2.5)
// @Tags         investments
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Yatırım ID"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /investments/{id}/compute-value [post]
func (h *Handler) ComputeValue(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	investmentID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid investment id")
		return
	}

	v, err := h.svc.ComputeValue(r.Context(), investmentID, userID)
	if err != nil {
		switch err {
		case ErrSymbolCodeRequired, ErrNotInstrumentBacked, ErrNoQuantity, ErrPriceNotAvailable:
			response.Error(w, http.StatusBadRequest, err.Error())
		case ErrInvestmentNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.InternalError(w, err)
		}
		return
	}

	response.OK(w, v, "Value computed")
}

// TestFinnhub godoc
// @Summary      Test Finnhub US Stock/ETF API
// @Tags         investments
// @Produce      json
// @Param        symbol query string true "Stock symbol"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /investments/test-finnhub [get]
func (h *Handler) TestFinnhub(w http.ResponseWriter, r *http.Request) {
	symbol := r.URL.Query().Get("symbol")
	if symbol == "" {
		response.Error(w, http.StatusBadRequest, "symbol is required")
		return
	}

	quote, err := externalapi.FetchUSStockPrice(r.Context(), symbol)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.OK(w, quote, "Finnhub quote fetched successfully")
}

// ComputeAllAsync godoc
// @Summary      Tüm yatırımların değerini arka planda asenkron olarak hesapla
// @Tags         investments
// @Produce      json
// @Security     BearerAuth
// @Success      202 {object} response.APIResponse
// @Router       /investments/compute-all [post]
func (h *Handler) ComputeAllAsync(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	taskID := uuid.New().String()
	// Toplam sayı arka planda doldurulacak
	CreateComputeTask(taskID, 0)

	// Goroutine ile arka plan işlemini başlat
	go h.svc.ProcessComputeAllAsync(context.Background(), taskID, userID)

	response.OK(w, map[string]string{"task_id": taskID}, "Background compute task started")
}

// GetComputeAllStatus godoc
// @Summary      Asenkron hesaplama görevinin durumunu sorgula
// @Tags         investments
// @Produce      json
// @Security     BearerAuth
// @Param        taskID path string true "Task ID"
// @Success      200 {object} response.APIResponse
// @Router       /investments/compute-all/{taskID} [get]
func (h *Handler) GetComputeAllStatus(w http.ResponseWriter, r *http.Request) {
	_, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	taskID := chi.URLParam(r, "taskID")
	if taskID == "" {
		response.Error(w, http.StatusBadRequest, "taskID is required")
		return
	}

	task, exists := GetComputeTask(taskID)
	if !exists {
		response.Error(w, http.StatusNotFound, "Task not found")
		return
	}

	response.OK(w, task, "Task status fetched")
}
