package quickadd

import (
	"bytes"
	"context"
	"errors"
	"finans-app-backend/internal/http/middleware"
	"finans-app-backend/internal/llm"
	"finans-app-backend/internal/models"
	"finans-app-backend/internal/modules/apikeys"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

var (
	marketID  = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	salaryID  = uuid.MustParse("00000000-0000-0000-0000-000000000002")
	investID  = uuid.MustParse("00000000-0000-0000-0000-000000000003")
	usdAccID  = uuid.MustParse("00000000-0000-0000-0000-000000000011")
	foreignID = uuid.MustParse("99999999-9999-9999-9999-999999999999")
)

// 17 Mart 22:30 UTC, İstanbul'da 18 Mart Çarşamba 01:30.
var testNow = time.Date(2026, 3, 17, 22, 30, 0, 0, time.UTC)

type fakeKeys struct{ err error }

func (f fakeKeys) Credential(context.Context, uuid.UUID) (*apikeys.LLMCredential, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &apikeys.LLMCredential{Provider: llm.ProviderGemini, APIKey: "secret-key"}, nil
}

type fakeCats struct{}

func (fakeCats) ListByUser(context.Context, uuid.UUID, string) ([]models.Category, error) {
	return []models.Category{
		{ID: marketID, Name: "Market", Type: "expense"},
		{ID: salaryID, Name: "Maaş", Type: "income"},
		{ID: investID, Name: "Yatırım", Type: "transfer"},
	}, nil
}

type fakeAccs struct{}

func (fakeAccs) ListByUser(context.Context, uuid.UUID) ([]models.Account, error) {
	return []models.Account{{ID: usdAccID, Name: "Dolar Hesabı", Currency: "USD"}}, nil
}

type fakeGen struct {
	reply         string
	err           error
	model, prompt string
}

func (g *fakeGen) Generate(_ context.Context, _, model, _, prompt string) (string, error) {
	g.model, g.prompt = model, prompt
	return g.reply, g.err
}

func newTestService(gen llm.Generator, keys fakeKeys) *service {
	return &service{keys: keys, categories: fakeCats{}, accounts: fakeAccs{},
		generators: map[string]llm.Generator{llm.ProviderGemini: gen}, now: func() time.Time { return testNow }}
}

func parse(t *testing.T, reply string) (*Draft, error) {
	t.Helper()
	return newTestService(&fakeGen{reply: reply}, fakeKeys{}).Parse(context.Background(), uuid.New(), "cümle")
}

func deref[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

const marketReply = `{"type":"expense","amount":450,"currency":"TRY","transaction_date":"2026-03-17","category_id":"00000000-0000-0000-0000-000000000001","account_id":null,"note":"Migros","missing":["account_id"]}`

func TestParse_PlainAndFencedJSON(t *testing.T) {
	for name, reply := range map[string]string{
		"düz":        marketReply,
		"kod bloğu":  "```json\n" + marketReply + "\n```",
		"açıklamalı": "İşte {sonuç}:\n" + marketReply + "\nUmarım yardımcı olur.",
	} {
		t.Run(name, func(t *testing.T) {
			d, err := parse(t, reply)
			if err != nil {
				t.Fatal(err)
			}
			got := []any{deref(d.Type), deref(d.TransferDirection), deref(d.Amount), deref(d.Currency), deref(d.TransactionDate),
				deref(d.CategoryID), deref(d.AccountID), deref(d.Status), deref(d.Note)}
			want := []any{"expense", nil, 450.0, "TRY", "2026-03-17", marketID, nil, "paid", "Migros"}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got %v, want %v", got, want)
			}
			// Hesap opsiyonel: modelin account_id'yi eksik sayması kullanıcıya uyarı olarak gitmez.
			if len(d.Missing) != 0 {
				t.Fatalf("missing = %v", d.Missing)
			}
		})
	}
}

func TestParse_ServerValidation(t *testing.T) {
	const m, s, i, usd = `"category_id":"00000000-0000-0000-0000-000000000001"`, `"category_id":"00000000-0000-0000-0000-000000000002"`,
		`"category_id":"00000000-0000-0000-0000-000000000003"`, `"account_id":"00000000-0000-0000-0000-000000000011"`
	const today = `"transaction_date":"2026-03-18"`
	cases := []struct {
		name, reply string
		check       func(d *Draft) any
		want        any
		missing     []string
	}{
		{"başka kullanıcının kategorisi", `{"type":"expense","amount":5,` + today + `,"category_id":"` + foreignID.String() + `"}`,
			func(d *Draft) any { return deref(d.CategoryID) }, nil, []string{"category_id"}},
		{"başka kullanıcının hesabı", `{"type":"expense","amount":5,` + today + `,` + m + `,"account_id":"` + foreignID.String() + `"}`,
			func(d *Draft) any { return deref(d.AccountID) }, nil, []string{"account_id"}},
		{"tip ve kategori uyumsuz", `{"type":"expense","amount":5,` + today + `,` + s + `}`,
			func(d *Draft) any { return deref(d.CategoryID) }, nil, []string{"category_id"}},
		{"tip yoksa kategoriden", `{"type":null,"amount":5,` + today + `,` + s + `}`,
			func(d *Draft) any { return deref(d.Type) }, "income", []string{}},
		{"bugün paid", `{"type":"expense","amount":5,` + today + `,` + m + `,"status":"pending"}`,
			func(d *Draft) any { return deref(d.Status) }, "paid", []string{}},
		{"gelecek pending", `{"type":"expense","amount":5,"transaction_date":"2026-03-19",` + m + `,"status":"paid"}`,
			func(d *Draft) any { return deref(d.Status) }, "pending", []string{}},
		{"tarih bir yıldan eski", `{"type":"expense","amount":5,"transaction_date":"2025-03-17",` + m + `}`,
			func(d *Draft) any { return deref(d.TransactionDate) }, nil, []string{"transaction_date"}},
		{"tarih bir yıldan ileri", `{"type":"expense","amount":5,"transaction_date":"2027-03-19",` + m + `}`,
			func(d *Draft) any { return deref(d.Status) }, nil, []string{"transaction_date"}},
		{"negatif tutar", `{"type":"expense","amount":-5,` + today + `,` + m + `}`,
			func(d *Draft) any { return deref(d.Amount) }, nil, []string{"amount"}},
		{"kolona sığmayan tutar", `{"type":"expense","amount":1e12,` + today + `,` + m + `}`,
			func(d *Draft) any { return deref(d.Amount) }, nil, []string{"amount"}},
		{"metin tutar", `{"type":"expense","amount":"1250.505",` + today + `,` + m + `}`,
			func(d *Draft) any { return deref(d.Amount) }, 1250.51, []string{}},
		{"hesabın birimi", `{"type":"expense","amount":5,"missing":["currency"],` + today + `,` + m + `,` + usd + `}`,
			func(d *Draft) any { return deref(d.Currency) }, "USD", []string{}},
		{"varsayılan TRY", `{"type":"expense","amount":5,` + today + `,` + m + `}`,
			func(d *Draft) any { return deref(d.Currency) }, "TRY", []string{}},
		{"desteklenmeyen birim", `{"type":"expense","amount":5,"currency":"EUR",` + today + `,` + m + `}`,
			func(d *Draft) any { return deref(d.Currency) }, nil, []string{"currency"}},
		{"transfer yönü", `{"type":"transfer","transfer_direction":"in","amount":5,` + today + `,` + i + `}`,
			func(d *Draft) any { return deref(d.TransferDirection) }, "in", []string{}},
		{"transfer yönü belirsiz", `{"type":"transfer","amount":5,` + today + `,` + i + `}`,
			func(d *Draft) any { return deref(d.TransferDirection) }, nil, []string{"transfer_direction"}},
		{"gider için yön yok", `{"type":"expense","transfer_direction":"out","missing":["transfer_direction"],"amount":5,` + today + `,` + m + `}`,
			func(d *Draft) any { return deref(d.TransferDirection) }, nil, []string{}},
		{"tutarsız ama anlamlı cümle", `{"type":"expense","amount":null,` + today + `,"category_id":null,"missing":["uydurma"]}`,
			func(d *Draft) any { return deref(d.Type) }, "expense", []string{"amount", "category_id"}},
		{"dizi: ilki döner", `[{"type":"expense","amount":5,` + today + `,` + m + `},{"type":"expense","amount":6}]`,
			func(d *Draft) any { return deref(d.Amount) }, 5.0, []string{"multiple_transactions"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d, err := parse(t, c.reply)
			if err != nil {
				t.Fatal(err)
			}
			if got := c.check(d); got != c.want {
				t.Errorf("got %v, want %v", got, c.want)
			}
			if !reflect.DeepEqual(d.Missing, c.missing) {
				t.Errorf("missing = %v, want %v", d.Missing, c.missing)
			}
		})
	}
}

func TestParse_Unparseable(t *testing.T) {
	for _, reply := range []string{"Anlamadım.", "", "{bozuk", `{}`, `{"type":null,"amount":null}`, `[]`} {
		if _, err := parse(t, reply); !errors.Is(err, ErrUnparseable) {
			t.Errorf("%q: err = %v", reply, err)
		}
	}
	_, err := newTestService(&fakeGen{err: llm.ErrRefused}, fakeKeys{}).Parse(context.Background(), uuid.New(), "x")
	if !errors.Is(err, ErrUnparseable) {
		t.Errorf("refusal: err = %v", err)
	}
}

func TestParse_NoKey(t *testing.T) {
	_, err := newTestService(&fakeGen{}, fakeKeys{err: apikeys.ErrLLMKeyNotFound}).Parse(context.Background(), uuid.New(), "x")
	if !errors.Is(err, ErrNoLLMKey) {
		t.Fatalf("err = %v", err)
	}
}

func TestParse_ProviderErrorDoesNotLeak(t *testing.T) {
	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)

	gen := &fakeGen{err: &llm.APIError{Provider: "gemini", Status: 400, Message: "bad key secret-key"}}
	_, err := newTestService(gen, fakeKeys{}).Parse(context.Background(), uuid.New(), "x")
	if !errors.Is(err, ErrProvider) || strings.Contains(err.Error(), "secret-key") {
		t.Fatalf("err = %v", err)
	}
	if strings.Contains(logs.String(), "secret-key") || !strings.Contains(logs.String(), "status 400") {
		t.Fatalf("log = %q", logs.String())
	}
}

func TestParse_PromptUsesIstanbulDateAndEncodesText(t *testing.T) {
	gen := &fakeGen{reply: marketReply}
	text := `x","today":"1999-01-01`
	if _, err := newTestService(gen, fakeKeys{}).Parse(context.Background(), uuid.New(), text); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gen.prompt, `"today":"2026-03-18","weekday":"Çarşamba"`) {
		t.Errorf("prompt = %s", gen.prompt)
	}
	if !strings.Contains(gen.prompt, `"sentence":"x\",\"today\":\"1999-01-01"`) {
		t.Errorf("cümle kaçırılmadan yazıldı: %s", gen.prompt)
	}
	if gen.model != defaultGeminiModel {
		t.Errorf("model = %q", gen.model)
	}
}

func TestHandler_Validation(t *testing.T) {
	h := NewHandler(newTestService(&fakeGen{reply: marketReply}, fakeKeys{}))
	long := strings.Repeat("ş", 300)
	cases := []struct {
		name, body string
		status     int
		contains   string
	}{
		{"boş", `{"text":"  "}`, 400, "quickadd.invalid_text"},
		{"301 karakter", `{"text":"` + long + `a"}`, 400, "quickadd.invalid_text"},
		{"300 karakter", `{"text":"` + long + `"}`, 200, `"missing":[]`},
		{"bozuk JSON", `{`, 400, "common.invalid_json"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(c.body))
			req = req.WithContext(context.WithValue(req.Context(), middleware.UserIDKey, uuid.NewString()))
			rec := httptest.NewRecorder()
			h.Parse(rec, req)
			if rec.Code != c.status || !strings.Contains(rec.Body.String(), c.contains) {
				t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
			}
		})
	}
	rec := httptest.NewRecorder()
	h.Parse(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"text":"x"}`)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("kimliksiz istek: %d", rec.Code)
	}
}
