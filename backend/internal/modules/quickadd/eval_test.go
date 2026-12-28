//go:build eval

package quickadd

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"finans-app-backend/internal/llm"
	"finans-app-backend/internal/models"
	"finans-app-backend/internal/modules/apikeys"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Gerçek modelle değerlendirme (ücretli; CI'da çalışmaz):
//
//	EVAL_GEMINI_API_KEY=... go test -tags eval -run TestEval -v -count=1 -timeout 30m ./internal/modules/quickadd
//
// Ortam değişkenleri:
//
//	EVAL_CLAUDE_API_KEY / EVAL_GEMINI_API_KEY  ikisi de yoksa test atlanır (Claude önceliklidir)
//	EVAL_MODEL    boşsa uygulamanın varsayılanı
//	EVAL_LIMIT    yalnızca ilk N cümle (deneme için)
//	EVAL_RECORD   ham model yanıtlarının yazılacağı JSON dosyası; dosya varsa kalan cümlelerden sürer
//	EVAL_MAX_CALLS  en çok bu kadar gerçek çağrı yap (yinelemeler dahil)
//	EVAL_REPLAY   ağ yerine kayıtlı yanıtlarla yeniden puanla (anahtar gerekmez)
//	EVAL_REPORT   raporun yazılacağı .md (ör. ../../../../docs/evals/quick-add.md)
//	EVAL_LABEL    rapordaki bölüm adı; aynı addaki bölüm değiştirilir, diğer metne dokunulmaz

// evalNow sabittir: 18 Mart 2026 Çarşamba. Beklenen tarihler buna göre yazıldı.
var evalNow = time.Date(2026, 3, 18, 12, 0, 0, 0, istanbul)

// usdPerMTok (girdi, çıktı), standart katman. Kaynaklar (Aralık 2026):
// platform.claude.com/docs/en/about-claude/pricing ve ai.google.dev/gemini-api/docs/pricing.
// Listede olmayan model için maliyet yazılmaz.
var usdPerMTok = map[string][2]float64{
	"claude-opus-5-5":       {4, 20},
	"claude-haiku-5-5":      {0.10, 0.50},
	"gemini-3.1-flash-lite": {0.25, 1.50},
}

// pause ücretsiz kotanın dakika sınırına takılmamak için çağrılar arasına konur.
const (
	pause      = 5 * time.Second
	quotaWait  = 60 * time.Second
	maxRetries = 2
)

var evalFields = []string{"type", "transfer_direction", "amount", "currency", "transaction_date", "category", "account", "status", "missing"}

type evalCase struct {
	Text        string         `json:"text"`
	Unparseable bool           `json:"unparseable"`
	Expect      map[string]any `json:"expect"`
}

type evalReply struct {
	Text      string    `json:"text"`
	Usage     llm.Usage `json:"usage"`
	LatencyMS int64     `json:"latency_ms"`
}

type evalRecording struct {
	Model   string               `json:"model"`
	Prompt  string               `json:"prompt_sha256"`
	Date    string               `json:"date"`
	Retries int                  `json:"retries"`
	Replies map[string]evalReply `json:"replies"`
}

// evalGenerator calls the real provider (or replays) and keeps the raw reply.
type evalGenerator struct {
	real     llm.Generator
	replay   bool
	rec      *evalRecording
	current  string
	lastErr  error
	calls    int
	maxCalls int
}

func (g *evalGenerator) Generate(context.Context, string, string, string, string) (string, error) {
	return "", errors.New("eval Complete kullanır")
}

func (g *evalGenerator) Complete(ctx context.Context, req llm.Request) (llm.Result, error) {
	g.lastErr = nil
	if r, ok := g.rec.Replies[g.current]; ok {
		return llm.Result{Text: r.Text, Usage: r.Usage}, nil
	}
	if g.replay {
		g.lastErr = fmt.Errorf("kayıtta yok: %s", g.current)
		return llm.Result{}, g.lastErr
	}
	if g.maxCalls > 0 && g.calls >= g.maxCalls {
		g.lastErr = errors.New("EVAL_MAX_CALLS doldu")
		return llm.Result{}, g.lastErr
	}
	if g.calls > 0 {
		time.Sleep(pause)
		// Bekleme servisin zaman aşımından yemesin.
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.WithoutCancel(ctx), llmTimeout)
		defer cancel()
	}
	g.calls++
	g.rec.Model = req.Model
	start := time.Now()
	res, err := llm.Complete(ctx, g.real, req)
	if err != nil {
		g.lastErr = err
		return res, err
	}
	g.rec.Replies[g.current] = evalReply{Text: res.Text, Usage: res.Usage, LatencyMS: time.Since(start).Milliseconds()}
	return res, nil
}

type evalKeys struct{ cred apikeys.LLMCredential }

func (k evalKeys) Credential(context.Context, uuid.UUID) (*apikeys.LLMCredential, error) {
	c := k.cred
	return &c, nil
}

type evalCats []models.Category

func (l evalCats) ListByUser(context.Context, uuid.UUID, string) ([]models.Category, error) {
	return l, nil
}

type evalAccs []models.Account

func (l evalAccs) ListByUser(context.Context, uuid.UUID) ([]models.Account, error) { return l, nil }

// evalLookups mirrors the demo user's categories and accounts (ids are stable, so prompts are too).
func evalLookups() (evalCats, evalAccs, map[string]string) {
	names := map[string]string{}
	id := func(name string) uuid.UUID {
		u := uuid.NewSHA1(uuid.NameSpaceOID, []byte(name))
		names[u.String()] = name
		return u
	}
	var cats evalCats
	for _, g := range []struct {
		typ   string
		names []string
	}{
		{"income", []string{"Maaş", "Serbest Çalışma", "Temettü"}},
		{"expense", []string{"Kira", "Market", "Yemek", "Ulaşım", "Faturalar", "Abonelik", "Eğlence", "Sağlık"}},
		{"transfer", []string{"Yatırım"}},
	} {
		for _, n := range g.names {
			cats = append(cats, models.Category{ID: id(n), Name: n, Type: g.typ})
		}
	}
	var accs evalAccs
	for _, a := range [][2]string{{"Vadesiz Hesap", "TRY"}, {"Birikim Hesabı", "TRY"}, {"Dolar Hesabı", "USD"}} {
		accs = append(accs, models.Account{ID: id(a[0]), Name: a[0], Currency: a[1]})
	}
	return cats, accs, names
}

func readCases(t *testing.T) []evalCase {
	t.Helper()
	f, err := os.Open("testdata/eval.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []evalCase
	for sc := bufio.NewScanner(f); sc.Scan(); {
		var c evalCase
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		cases = append(cases, c)
	}
	if n, _ := strconv.Atoi(os.Getenv("EVAL_LIMIT")); n > 0 && n < len(cases) {
		cases = cases[:n]
	}
	return cases
}

// flatten turns a draft into the names used in eval.jsonl.
func flatten(t *testing.T, d *Draft, names map[string]string) map[string]any {
	t.Helper()
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for from, to := range map[string]string{"category_id": "category", "account_id": "account"} {
		m[to] = nil
		if id, ok := m[from].(string); ok {
			m[to] = names[id]
		}
	}
	return m
}

func TestEval(t *testing.T) {
	cred := apikeys.LLMCredential{Provider: llm.ProviderClaude, APIKey: os.Getenv("EVAL_CLAUDE_API_KEY"), Model: os.Getenv("EVAL_MODEL")}
	if cred.APIKey == "" {
		cred.Provider, cred.APIKey = llm.ProviderGemini, os.Getenv("EVAL_GEMINI_API_KEY")
	}
	rec := &evalRecording{Date: time.Now().Format(dateLayout), Replies: map[string]evalReply{}}
	promptHash := fmt.Sprintf("%x", sha256.Sum256([]byte(systemPrompt)))[:12]
	rec.Prompt = promptHash
	replay := os.Getenv("EVAL_REPLAY")
	switch {
	case replay != "":
		b, err := os.ReadFile(replay)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, rec); err != nil {
			t.Fatal(err)
		}
	case cred.APIKey == "":
		t.Skip("EVAL_CLAUDE_API_KEY / EVAL_GEMINI_API_KEY yok")
	case os.Getenv("EVAL_RECORD") != "":
		b, err := os.ReadFile(os.Getenv("EVAL_RECORD"))
		if errors.Is(err, os.ErrNotExist) {
			break
		}
		if err == nil {
			err = json.Unmarshal(b, rec)
		}
		if err != nil {
			t.Fatal(err)
		}
		if rec.Prompt != promptHash {
			t.Fatal("EVAL_RECORD başka bir prompt'a ait; yeni bir dosya ver")
		}
	}

	cats, accs, names := evalLookups()
	gen := &evalGenerator{real: llm.DefaultGenerators()[cred.Provider], replay: replay != "", rec: rec}
	svc := &service{keys: evalKeys{cred}, categories: cats, accounts: accs,
		generators: map[string]llm.Generator{cred.Provider: gen}, now: func() time.Time { return evalNow }}

	gen.maxCalls, _ = strconv.Atoi(os.Getenv("EVAL_MAX_CALLS"))
	cases := readCases(t)
	correct, total := map[string]int{}, map[string]int{}
	fullyCorrect, scored := 0, 0
	var usage llm.Usage
	var latencies []int64
	var mistakes []string

	for _, c := range cases {
		gen.current = c.Text
		var d *Draft
		var err error
		for try := 0; ; try++ {
			d, err = svc.Parse(context.Background(), uuid.Nil, c.Text)
			if gen.lastErr == nil || try == maxRetries {
				break
			}
			// Kota, zaman aşımı ve 5xx modelin yanlışı değildir: bekle, yinele, raporda say.
			var apiErr *llm.APIError
			if errors.As(gen.lastErr, &apiErr) && apiErr.Status == http.StatusTooManyRequests {
				time.Sleep(quotaWait)
			} else if !errors.Is(gen.lastErr, context.DeadlineExceeded) && (apiErr == nil || apiErr.Status < 500) {
				break
			}
			rec.Retries++
		}
		if gen.lastErr != nil {
			// Sağlayıcı hatası modelin yanlışı değildir; yanıltıcı bir sonuç yazmak yerine dur.
			rec.Retries++ // kayıttan sürdürülünce bu çağrı da yinelenir
			saveRecording(t, rec)
			t.Fatalf("%q: sağlayıcı hatası (%d çağrı): %v", c.Text, gen.calls, gen.lastErr)
		}
		r := rec.Replies[c.Text]
		usage.InputTokens += r.Usage.InputTokens
		usage.OutputTokens += r.Usage.OutputTokens
		latencies = append(latencies, r.LatencyMS)
		scored++

		var wrong []string
		total["unparseable"]++
		if errors.Is(err, ErrUnparseable) == c.Unparseable {
			correct["unparseable"]++
		} else {
			wrong = append(wrong, fmt.Sprintf("unparseable: beklenen %v", c.Unparseable))
		}
		if err != nil && !errors.Is(err, ErrUnparseable) {
			t.Fatalf("%q: %v", c.Text, err)
		}
		if !c.Unparseable {
			got := map[string]any{}
			if d != nil {
				got = flatten(t, d, names)
			}
			for _, f := range evalFields {
				total[f]++
				if d != nil && reflect.DeepEqual(got[f], c.Expect[f]) {
					correct[f]++
				} else if d != nil {
					wrong = append(wrong, fmt.Sprintf("%s: beklenen `%s`, gelen `%s`", f, show(c.Expect[f]), show(got[f])))
				}
			}
		}
		if len(wrong) == 0 {
			fullyCorrect++
		} else {
			mistakes = append(mistakes, fmt.Sprintf("- \"%s\" → %s", c.Text, strings.Join(wrong, "; ")))
		}
	}
	saveRecording(t, rec)

	var b strings.Builder
	fmt.Fprintf(&b, "Model `%s` · %s · %d cümle\n\n", rec.Model, rec.Date, scored)
	b.WriteString("| Alan | Doğru | Oran |\n|---|---|---|\n")
	for _, f := range append([]string{"unparseable"}, evalFields...) {
		if total[f] > 0 {
			fmt.Fprintf(&b, "| `%s` | %d/%d | %%%.0f |\n", f, correct[f], total[f], 100*float64(correct[f])/float64(total[f]))
		}
	}
	fmt.Fprintf(&b, "| **Tüm alanları doğru cümle** | **%d/%d** | **%%%.0f** |\n\n", fullyCorrect, scored, 100*float64(fullyCorrect)/float64(scored))
	slices.Sort(latencies)
	var latency int64
	for _, l := range latencies {
		latency += l
	}
	fmt.Fprintf(&b, "- Gecikme: ortalama %d ms, ortanca %d ms, en yüksek %d ms\n",
		latency/int64(scored), latencies[scored/2], latencies[scored-1])
	fmt.Fprintf(&b, "- Zaman aşımı ya da kota nedeniyle yinelenen çağrı: %d (gecikmeye dahil değil)\n", rec.Retries)
	fmt.Fprintf(&b, "- Token: %d girdi + %d çıktı (cümle başına %d + %d)\n", usage.InputTokens, usage.OutputTokens,
		usage.InputTokens/int64(scored), usage.OutputTokens/int64(scored))
	if p, ok := usdPerMTok[rec.Model]; ok {
		cost := (float64(usage.InputTokens)*p[0] + float64(usage.OutputTokens)*p[1]) / 1e6
		fmt.Fprintf(&b, "- Tahmini maliyet: %.5f USD (1.000 cümle için %.2f USD)\n", cost, 1000*cost/float64(scored))
	} else {
		b.WriteString("- Tahmini maliyet: fiyat tablosunda bu model yok\n")
	}
	if len(mistakes) > 0 {
		fmt.Fprintf(&b, "\nYanlışlar:\n\n%s\n", strings.Join(mistakes, "\n"))
	}
	t.Logf("%d gerçek çağrı\n%s", gen.calls, b.String())

	if path := os.Getenv("EVAL_REPORT"); path != "" {
		label := os.Getenv("EVAL_LABEL")
		if label == "" {
			label = "Son çalıştırma"
		}
		if err := writeSection(path, label, b.String()); err != nil {
			t.Fatal(err)
		}
	}
}

func show(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func saveRecording(t *testing.T, rec *evalRecording) {
	path := os.Getenv("EVAL_RECORD")
	if path == "" {
		return
	}
	b, err := json.MarshalIndent(rec, "", " ")
	if err == nil {
		err = os.WriteFile(path, b, 0o644)
	}
	if err != nil {
		t.Errorf("kayıt yazılamadı: %v", err)
	}
}

// writeSection replaces the labelled block in the report, or appends it, and
// leaves hand-written text alone.
func writeSection(path, label, body string) error {
	start, end := "<!-- eval:"+label+" -->", "<!-- /eval:"+label+" -->"
	block := start + "\n### " + label + "\n\n" + body + end
	old, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	s := string(old)
	if s == "" {
		s = "# Cümleyle işlem ekleme: eval\n"
	}
	i, j := strings.Index(s, start), strings.Index(s, end)
	if i >= 0 && j > i {
		s = s[:i] + block + s[j+len(end):]
	} else {
		s = strings.TrimRight(s, "\n") + "\n\n" + block + "\n"
	}
	return os.WriteFile(path, []byte(s), 0o644)
}
