package quickadd

import (
	"encoding/json"
	"finans-app-backend/internal/models"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
)

const (
	// maxAmount is the largest value transactions.amount (NUMERIC(14,2)) holds.
	maxAmount     = 999_999_999_999.99
	maxNoteLength = 120

	missingMultiple = "multiple_transactions"
)

// modelMissing are the names accepted from the model's own "missing" list.
// account_id is left out: the account is optional, so not naming one is normal.
var modelMissing = []string{"type", "transfer_direction", "amount", "transaction_date", "category_id", "currency", missingMultiple}

// extractJSON finds the first JSON object in the model's reply (bare, in a code
// block, or inside an array). multiple is true when an array held several objects.
func extractJSON(text string) (obj map[string]any, multiple, ok bool) {
	for i := strings.IndexByte(text, '{'); i >= 0; {
		dec := json.NewDecoder(strings.NewReader(text[i:]))
		dec.UseNumber()
		if dec.Decode(&obj) == nil {
			rest := strings.TrimSpace(text[i+int(dec.InputOffset()):])
			inArray := strings.HasSuffix(strings.TrimSpace(text[:i]), "[")
			return obj, inArray && strings.HasPrefix(rest, ","), true
		}
		obj = nil
		next := strings.IndexByte(text[i+1:], '{')
		if next < 0 {
			break
		}
		i += 1 + next
	}
	return nil, false, false
}

func str(raw map[string]any, key string) string {
	s, _ := raw[key].(string)
	s = strings.TrimSpace(s)
	if strings.EqualFold(s, "null") {
		return ""
	}
	return s
}

// amount accepts a number or a numeric string and rejects anything the
// transactions table can't store.
func amount(raw map[string]any) *float64 {
	var s string
	switch v := raw["amount"].(type) {
	case json.Number:
		s = v.String()
	case string:
		s = strings.TrimSpace(v)
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) {
		return nil
	}
	f = math.Round(f*100) / 100
	if f <= 0 || f > maxAmount {
		return nil
	}
	return &f
}

func normalizeCurrency(s string) string {
	switch s = strings.ToUpper(s); s {
	case "TL", "₺":
		return "TRY"
	case "$":
		return "USD"
	}
	return s
}

func cleanNote(s string) *string {
	s = strings.Join(strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
	if r := []rune(s); len(r) > maxNoteLength {
		s = strings.TrimSpace(string(r[:maxNoteLength]))
	}
	if s == "" {
		return nil
	}
	return &s
}

// buildDraft validates the model's answer. Nothing in raw is trusted: ids must
// belong to the given (user's own) lists and every value must be storable.
func buildDraft(raw map[string]any, multiple bool, today time.Time, cats []models.Category, accs []models.Account) (*Draft, error) {
	d := &Draft{Amount: amount(raw)}
	missing := map[string]bool{missingMultiple: multiple}
	if list, ok := raw["missing"].([]any); ok {
		for _, v := range list {
			if name, ok := v.(string); ok && slices.Contains(modelMissing, name) {
				missing[name] = true
			}
		}
	}

	if t := str(raw, "type"); t == "income" || t == "expense" || t == "transfer" {
		d.Type = &t
	}
	if d.Type == nil && d.Amount == nil {
		return nil, ErrUnparseable
	}

	if id, err := uuid.Parse(str(raw, "category_id")); err == nil {
		i := slices.IndexFunc(cats, func(c models.Category) bool { return c.ID == id })
		if i >= 0 && (d.Type == nil || *d.Type == cats[i].Type) {
			d.CategoryID = &cats[i].ID
			d.Type = &cats[i].Type
		}
	}
	missing["type"] = missing["type"] || d.Type == nil
	missing["amount"] = missing["amount"] || d.Amount == nil
	missing["category_id"] = missing["category_id"] || d.CategoryID == nil

	if d.Type != nil && *d.Type == "transfer" {
		if dir := str(raw, "transfer_direction"); dir == "in" || dir == "out" {
			d.TransferDirection = &dir
		}
		missing["transfer_direction"] = missing["transfer_direction"] || d.TransferDirection == nil
	} else {
		delete(missing, "transfer_direction")
	}

	accountCurrency := ""
	if s := str(raw, "account_id"); s != "" {
		id, err := uuid.Parse(s)
		i := slices.IndexFunc(accs, func(a models.Account) bool { return err == nil && a.ID == id })
		if i >= 0 {
			d.AccountID = &accs[i].ID
			accountCurrency = accs[i].Currency
		} else {
			missing["account_id"] = true
		}
	}

	switch cur := normalizeCurrency(str(raw, "currency")); cur {
	case "TRY", "USD":
		d.Currency = &cur
	case "":
		// Cümlede birim yok: hesabın birimi, o da yoksa TRY. Varsayılan olduğu için eksik sayılmaz.
		cur = accountCurrency
		if cur == "" {
			cur = "TRY"
		}
		d.Currency = &cur
		delete(missing, "currency")
	default:
		// Desteklenmeyen birim (ör. EUR) sessizce TRY'ye çevrilmez.
		missing["currency"] = true
	}

	if date, err := time.Parse(dateLayout, str(raw, "transaction_date")); err == nil &&
		!date.Before(today.AddDate(-1, 0, 0)) && !date.After(today.AddDate(1, 0, 0)) {
		s, status := date.Format(dateLayout), "paid"
		if date.After(today) {
			status = "pending"
		}
		d.TransactionDate, d.Status = &s, &status
	} else {
		missing["transaction_date"] = true
	}

	d.Note = cleanNote(str(raw, "note"))

	d.Missing = []string{}
	for _, name := range []string{"type", "transfer_direction", "amount", "currency", "transaction_date", "category_id", "account_id", missingMultiple} {
		if missing[name] {
			d.Missing = append(d.Missing, name)
		}
	}
	return d, nil
}
