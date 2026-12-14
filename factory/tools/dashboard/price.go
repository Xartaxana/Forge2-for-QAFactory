// card: C4-6

package dashboard

import (
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"factory/tools/local"
)

const maxTokens = 1_000_000_000_000

var tokenFields = []string{"in", "out", "cache_read", "cache_write", "cache_write_1h"}
var decimal = regexp.MustCompile(`^[0-9]{1,12}(\.[0-9]{1,12})?$`)
var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

type Rate struct {
	Model      string      `json:"model"`
	Speed      string      `json:"speed,omitempty"`
	PromptOver int64       `json:"prompt_over,omitempty"`
	Currency   string      `json:"currency"`
	TariffDate string      `json:"tariff_date"`
	Source     string      `json:"source"`
	Basis      string      `json:"basis"`
	In         json.Number `json:"in"`
	Out        json.Number `json:"out"`
	Read       json.Number `json:"cache_read"`
	Write      json.Number `json:"cache_write"`
	Write1h    json.Number `json:"cache_write_1h,omitempty"`
}

type Quote struct {
	Currency, From, To, TariffDate, Source, Reason string
}

func (r Rate) rates() []json.Number { return []json.Number{r.In, r.Out, r.Read, r.Write, r.Write1h} }

func LoadRates(root string) ([]Rate, error) {
	file, err := os.Open(filepath.Join(root, "data", "rates.yaml"))
	if err != nil {
		return nil, errors.New("no rate list")
	}
	const capBytes = 1 << 20
	data, err := io.ReadAll(io.LimitReader(file, capBytes+1))
	closeErr := file.Close()
	var src struct {
		Rows []Rate `json:"rows"`
	}
	if err != nil || closeErr != nil || len(data) > capBytes || local.DecodeJSON(data, &src) != nil || src.Rows == nil {
		return nil, errors.New("invalid rate list")
	}
	for _, r := range src.Rows {
		if !validRate(r) {
			return nil, errors.New("invalid rate row")
		}
	}
	return src.Rows, nil
}

func validRate(r Rate) bool {
	d, err := time.Parse(time.DateOnly, r.TariffDate)
	return r.Basis == "list_price" && strings.TrimSpace(r.Model) != "" &&
		currencyCode.MatchString(r.Currency) && strings.TrimSpace(r.Source) != "" &&
		err == nil && d.Format(time.DateOnly) == r.TariffDate && r.PromptOver >= 0 &&
		validRateSpeed(r.Speed) && validRates(r.rates())
}

func validRateSpeed(speed string) bool { return speed == "" || speed == "standard" || speed == "fast" }

func validRates(r []json.Number) bool {
	for _, n := range r {
		if n != "" && !decimal.MatchString(string(n)) {
			return false
		}
	}
	return true
}

// Price keys by model, speed and the largest strictly exceeded prompt tier.
// It uses the project correction instead of (never in addition to) that
// model's reference rows. Any actual billing data is outside this calculation.
func Price(rates []Rate, model, speed string, counts map[string]int64, incomplete string, serverToolCalls int64) Quote {
	if incomplete != "" {
		return Quote{Reason: incomplete}
	}
	if serverToolCalls < 0 {
		return Quote{Reason: "server-tool usage unmeasured"}
	}
	if serverToolCalls > 0 {
		return Quote{Reason: "server-tool charges not priced"}
	}
	if speed == "" {
		speed = "standard"
	}
	lo, hi, why := requestTokens(counts)
	if why != "" {
		return Quote{Reason: why}
	}
	prompt := lo[0] + lo[2] + lo[3] + lo[4]
	r, ok := pickRate(rates, model, speed, prompt)
	if !ok {
		return Quote{Reason: "no matching rate"}
	}
	a, okA := amount(r, lo)
	b, okB := amount(r, hi)
	if !okA || !okB {
		return Quote{Reason: "no rate for a token kind"}
	}
	if a.Cmp(b) > 0 {
		a, b = b, a
	}
	return Quote{Currency: r.Currency, From: money(a), To: money(b), TariffDate: r.TariffDate, Source: r.Source}
}

func requestTokens(counts map[string]int64) (lo, hi [5]int64, why string) {
	for k, n := range counts {
		if k != "cache_write_total" && !slices.Contains(tokenFields, k) {
			return lo, hi, "unrecognized token kind"
		}
		if n < 0 || n > maxTokens {
			return lo, hi, "invalid token count: " + k
		}
	}
	for i, k := range tokenFields[:3] {
		n, ok := counts[k]
		if !ok {
			return lo, hi, "missing token count: " + k
		}
		lo[i], hi[i] = n, n
	}
	return cacheWriteBounds(counts, lo, hi)
}

func cacheWriteBounds(counts map[string]int64, lo, hi [5]int64) ([5]int64, [5]int64, string) {
	a, aOK := counts["cache_write"]
	b, bOK := counts["cache_write_1h"]
	t, tOK := counts["cache_write_total"]
	switch {
	case aOK && bOK:
		if tOK && a+b != t {
			return lo, hi, "cache write total disagrees with split"
		}
		lo[3], lo[4], hi[3], hi[4] = a, b, a, b
	case tOK && (!aOK || a <= t) && (!bOK || b <= t):
		lo[3], hi[4] = t, t
	default:
		return lo, hi, "missing cache write split"
	}
	return lo, hi, ""
}

func pickRate(rates []Rate, model, speed string, prompt int64) (Rate, bool) {
	project := slices.ContainsFunc(rates, func(r Rate) bool { return r.Model == model && r.Basis == "project" })
	sameModel := func(r Rate) bool { return r.Model == model && (r.Basis == "project") == project }
	var tier int64
	for _, r := range rates {
		if sameModel(r) && r.PromptOver < prompt && r.PromptOver > tier {
			tier = r.PromptOver
		}
	}
	var pick Rate
	for _, r := range rates {
		s := r.Speed
		if s == "" {
			s = "standard"
		}
		if sameModel(r) && s == speed && r.PromptOver == tier && r.TariffDate > pick.TariffDate {
			pick = r
		}
	}
	return pick, pick.Model != ""
}

func amount(row Rate, n [5]int64) (*big.Rat, bool) {
	value := new(big.Rat)
	for i, raw := range row.rates() {
		if n[i] == 0 {
			continue
		}
		if !decimal.MatchString(string(raw)) {
			return nil, false
		}
		rate, _ := new(big.Rat).SetString(string(raw))
		value.Add(value, rate.Mul(rate, big.NewRat(n[i], 1_000_000)))
	}
	return value, true
}

func money(v *big.Rat) string {
	s := strings.TrimRight(strings.TrimRight(v.FloatString(18), "0"), ".")
	if !strings.Contains(s, ".") {
		s += ".00"
	}
	return s
}

type moneyRange struct{ from, to *big.Rat }

// SummarizePrice never adds currencies to each other or substitutes zero for
// an unknown request. The known part contains only independently priced rows.
func SummarizePrice(quotes []Quote) string {
	known := make(map[string]moneyRange)
	var reasons []string
	if len(quotes) == 0 {
		return "unmeasured: no priced requests"
	}
	for _, q := range quotes {
		if q.Reason != "" {
			if !slices.Contains(reasons, q.Reason) {
				reasons = append(reasons, q.Reason)
			}
			continue
		}
		lo, validLo := new(big.Rat).SetString(q.From)
		hi, validHi := new(big.Rat).SetString(q.To)
		if !validLo || !validHi || !currencyCode.MatchString(q.Currency) {
			if !slices.Contains(reasons, "invalid price") {
				reasons = append(reasons, "invalid price")
			}
			continue
		}
		if r, ok := known[q.Currency]; ok {
			lo.Add(lo, r.from)
			hi.Add(hi, r.to)
		}
		known[q.Currency] = moneyRange{lo, hi}
	}
	return showSum(known, reasons)
}

func showSum(known map[string]moneyRange, reasons []string) string {
	slices.Sort(reasons)
	if len(known) == 0 {
		return "unmeasured: " + strings.Join(reasons, "; ")
	}
	currencies := make([]string, 0, len(known))
	for currency := range known {
		currencies = append(currencies, currency)
	}
	slices.Sort(currencies)
	var parts []string
	for _, c := range currencies {
		r := known[c]
		part := money(r.from)
		if r.from.Cmp(r.to) != 0 {
			part = "from " + part + " to " + money(r.to)
		}
		parts = append(parts, part+" "+c)
	}
	total := strings.Join(parts, " + ")
	if len(reasons) > 0 {
		return "incomplete: " + strings.Join(reasons, "; ") + "; known part: " + total
	}
	return total
}
