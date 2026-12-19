// card: C4-6

// Package dashboard prices what a request used: tokens times a dated rate row (the rules of measure/tools/price.py).
package dashboard

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math/big"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
)

// kinds are the token kinds a rate row prices; cache_write is the 5-minute writes ONLY, a total in it would price the 1-hour writes twice.
var kinds = []string{"in", "out", "cache_read", "cache_write", "cache_write_1h"}

// maxTokens: a count above it is unmeasured, so 10^12 x 12 digits stays exact (price.py N2).
const maxTokens = 1_000_000_000_000

// numberMask is the one mask of a rate: digits, optional .digits, at most 12 each side (price.py NUMBER).
var numberMask = regexp.MustCompile(`^[0-9]{1,12}(\.[0-9]{1,12})?$`)

// Rate is one rate row, per million tokens, exact.
type Rate struct {
	Model, Speed, Currency, TariffDate string
	PromptOver                         int64
	Per                                map[string]*big.Rat
}

// Tokens is one bucket's token counts by kind; an absent kind is unknown, never 0 (cache_write_1h alone is optional).
type Tokens map[string]int64

// Result is one bucket priced: Why set means `unmeasured: <Why>`, never 0.
type Result struct {
	Price          *big.Rat
	Currency, Date string
	Why            string
}

func validDay(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil && len(s) == 10
}

func rowID(model, speed string, over int64) string {
	id := model
	if speed != "standard" {
		id += "@" + speed
	}
	if over > 0 {
		id += fmt.Sprintf(">%d", over)
	}
	return id
}

func (r Rate) key() string { return rowID(r.Model, r.Speed, r.PromptOver) }

// rowJSON is one rate row as written (measure/rates.yaml form); numbers stay raw text so a rate is exact.
type rowJSON struct {
	Model      string                     `json:"model"`
	Currency   string                     `json:"currency"`
	TariffDate string                     `json:"tariff_date"`
	Speed      string                     `json:"speed"`
	PromptOver *int64                     `json:"prompt_over"`
	Rates      map[string]json.RawMessage `json:"-"`
}

func (j *rowJSON) UnmarshalJSON(b []byte) error {
	type plain rowJSON
	if err := decode(b, (*plain)(j)); err != nil {
		return err
	}
	return decode(b, &j.Rates)
}

// rate checks every field a reader uses (price.py row_why) and returns the row.
func (j rowJSON) rate() (Rate, error) {
	r := Rate{Model: j.Model, Currency: j.Currency, TariffDate: j.TariffDate, Speed: cmp.Or(j.Speed, "standard"), Per: map[string]*big.Rat{}}
	switch {
	case j.Model == "" || j.Currency == "":
		return r, errors.New("rate row lacks model or currency")
	case !validDay(j.TariffDate):
		return r, fmt.Errorf("tariff_date %q is not a date YYYY-MM-DD", j.TariffDate)
	case j.PromptOver != nil && *j.PromptOver <= 0:
		return r, fmt.Errorf("prompt_over %d is not a positive integer", *j.PromptOver)
	}
	if j.PromptOver != nil {
		r.PromptOver = *j.PromptOver
	}
	for _, k := range kinds {
		if n, ok := j.Rates[k]; ok {
			rat, good := new(big.Rat).SetString(string(n))
			if !good || !numberMask.MatchString(string(n)) {
				return r, fmt.Errorf("rate %s %s is not digits with optional .digits, at most 12 each side", k, n)
			}
			r.Per[k] = rat
		}
	}
	return r, nil
}

// ParseRates reads the list form `{"rows": [...]}` or the correction form, one `- {JSON object}` per line (measure/rates.yaml).
func ParseRates(data []byte) ([]Rate, error) {
	var rows []rowJSON
	var err error
	if t := bytes.TrimSpace(data); bytes.HasPrefix(t, []byte("{")) {
		var doc struct{ Rows []rowJSON }
		err = decode(t, &doc)
		rows = doc.Rows
	} else {
		rows, err = lineRows(data)
	}
	rates := make([]Rate, len(rows))
	for i := 0; err == nil && i < len(rows); i++ {
		if rates[i], err = rows[i].rate(); err != nil {
			err = fmt.Errorf("row %d: %w", i+1, err)
		}
	}
	return rates, err
}

// lineRows reads the correction form: one `- {JSON object}` per line, blanks and `#` lines skipped.
func lineRows(data []byte) ([]rowJSON, error) {
	var rows []rowJSON
	for n, line := range strings.Split(string(data), "\n") {
		if line = strings.TrimSpace(line); line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		var j rowJSON
		if err := decode([]byte(strings.TrimPrefix(line, "-")), &j); err != nil {
			return nil, fmt.Errorf("line %d: not a rate row (%w)", n+1, err)
		}
		rows = append(rows, j)
	}
	return rows, nil
}

func decode(b []byte, into any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	return d.Decode(into)
}

// Loaded is the rate rows a page prices with: Why set means no list (`unmeasured: no rate list`, tokens still shown); Notes name a correction that could not be read.
type Loaded struct {
	Rates []Rate
	Why   string
	Notes []string
}

// Load reads the package list and the person's correction file. A correction replaces every list row of its model, whatever the dates (bucket and pick then run over its rows alone).
func Load(listPath, correctionPath string) Loaded {
	data, err := os.ReadFile(listPath)
	if err == nil {
		var list []Rate
		if list, err = ParseRates(data); err == nil {
			return withCorrection(list, correctionPath)
		}
	}
	return Loaded{Why: "no rate list: " + err.Error()}
}

func withCorrection(list []Rate, path string) Loaded {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Loaded{Rates: list}
	}
	var corr []Rate
	if err == nil {
		corr, err = ParseRates(data)
	}
	if err != nil {
		return Loaded{Rates: list, Notes: []string{"correction unreadable, the list alone: " + err.Error()}}
	}
	own := map[string]bool{}
	for _, c := range corr {
		own[c.Model] = true
	}
	out := slices.Clone(corr)
	for _, r := range list {
		if !own[r.Model] {
			out = append(out, r)
		}
	}
	return Loaded{Rates: out}
}

// Bucket is the id of the rate bucket one usage belongs to: exact model, the tier by the model's own prompt_over whatever the speed (price.py F4).
func Bucket(rates []Rate, model, speed string, prompt int64) string {
	if speed == "" {
		speed = "standard"
	}
	var hit int64
	for _, r := range rates {
		if r.Model == model && r.PromptOver > hit && prompt > r.PromptOver {
			hit = r.PromptOver
		}
	}
	return rowID(model, speed, hit)
}

// pick is the latest row of the bucket that is not after `at` ("" = no limit).
func pick(rates []Rate, key, at string) *Rate {
	var best *Rate
	for i, r := range rates {
		if r.key() == key && (at == "" || r.TariffDate <= at) && (best == nil || r.TariffDate > best.TariffDate) {
			best = &rates[i]
		}
	}
	return best
}

// tokenWhy says why one bucket's tokens cannot be priced: an unknown field is never read as zero (price.py token_why).
func tokenWhy(key string, tok Tokens) string {
	for _, k := range slices.Sorted(maps.Keys(tok)) {
		if !slices.Contains(kinds, k) {
			return fmt.Sprintf("unknown token field %s of %s", k, key)
		}
	}
	for _, k := range kinds {
		v, ok := tok[k]
		switch {
		case !ok && k != "cache_write_1h", v < 0:
			return fmt.Sprintf("token field %s of %s", k, key)
		case v > maxTokens:
			return fmt.Sprintf("token field %s of %s is over %d", k, key, int64(maxTokens))
		}
	}
	return ""
}

// Compute prices one bucket: tokens x the picked row, per million, exact. A bucket with no row, or a kind with tokens and no rate, is unmeasured.
func Compute(rates []Rate, key string, tok Tokens, at string) Result {
	if at != "" && !validDay(at) {
		return Result{Why: fmt.Sprintf("at %q is not a date YYYY-MM-DD", at)}
	}
	if why := tokenWhy(key, tok); why != "" {
		return Result{Why: why}
	}
	row := pick(rates, key, at)
	if row == nil {
		return Result{Why: "no rate for " + key}
	}
	total := new(big.Rat)
	for _, k := range kinds {
		if tok[k] == 0 {
			continue
		}
		if row.Per[k] == nil {
			return Result{Why: fmt.Sprintf("no rate for %s (%s)", key, k)}
		}
		total.Add(total, new(big.Rat).Mul(row.Per[k], big.NewRat(tok[k], 1_000_000)))
	}
	return Result{Price: total, Currency: row.Currency, Date: row.TariffDate}
}

// Request is one request's usage as the capture read it.
type Request struct {
	Model           string `json:"model"`
	Speed           string `json:"speed"`
	Tokens          Tokens `json:"tokens"`
	CacheWriteTotal *int64 `json:"cache_write_total"` // writes with no 5m/1h split
	ServerTools     int64  `json:"server_tools"`      // server-tool uses, which no rate prices
	Incomplete      string `json:"incomplete"`        // `<field>=<value>` of a field that is not price-neutral
}

// Part is one request's money: From..To (equal unless the cache write has no split) in Currency, the known part when Why names a gap.
type Part struct {
	Currency, Date string
	From, To       *big.Rat
	Why            []string
}

// Price prices one request by Bucket, pick and Compute; a gap is named in Why, the known part stays, nothing is 0 or exact.
func Price(rates []Rate, r Request, at string) Part {
	tok, why := Tokens{}, []string{}
	for k, v := range r.Tokens {
		tok[k] = v
	}
	for _, k := range []string{"in", "out", "cache_read"} {
		if _, ok := tok[k]; !ok {
			why, tok[k] = append(why, k+" unknown"), 0
		}
	}
	hi := cacheSplit(tok, r.CacheWriteTotal, &why)
	if r.ServerTools > 0 {
		why = append(why, fmt.Sprintf("%d server tool uses with no rate", r.ServerTools))
	}
	if r.Incomplete != "" {
		why = append(why, r.Incomplete)
	}
	prompt := tok["in"] + tok["cache_read"] + tok["cache_write"] + tok["cache_write_1h"]
	key := Bucket(rates, r.Model, r.Speed, prompt)
	lo := Compute(rates, key, tok, at)
	up := lo
	if hi != nil {
		up = Compute(rates, key, hi, at)
	}
	if lo.Why != "" || up.Why != "" {
		return Part{Why: append(why, cmp.Or(lo.Why, up.Why))}
	}
	return Part{Currency: lo.Currency, Date: lo.Date, From: lo.Price, To: up.Price, Why: why}
}

// cacheSplit settles the writes: a split stands; no split with a total is a range (all 5m .. all 1h, hi returned); neither is cache_write unknown.
func cacheSplit(tok Tokens, total *int64, why *[]string) Tokens {
	if _, split := tok["cache_write"]; split {
		return nil
	}
	if total == nil {
		*why, tok["cache_write"] = append(*why, "cache_write unknown"), 0
		return nil
	}
	hi := Tokens{}
	for k, v := range tok {
		hi[k] = v
	}
	tok["cache_write"], hi["cache_write"], hi["cache_write_1h"] = *total, 0, *total
	return hi
}

// Total is a sum of requests: money per currency (never added across currencies), the tariff dates behind it, and every gap named.
type Total struct {
	Money map[string][2]*big.Rat
	Dates []string
	Why   []string
}

// Sum is the page's SUM RULE: the known parts per currency; any gap makes the sum `incomplete: <what>` (Why), the known part shown.
func Sum(parts []Part) Total {
	t := Total{Money: map[string][2]*big.Rat{}}
	for _, p := range parts {
		t.Why = append(t.Why, p.Why...)
		if p.From == nil {
			continue
		}
		m, ok := t.Money[p.Currency]
		if !ok {
			m = [2]*big.Rat{new(big.Rat), new(big.Rat)}
		}
		t.Money[p.Currency] = [2]*big.Rat{m[0].Add(m[0], p.From), m[1].Add(m[1], p.To)}
		if !slices.Contains(t.Dates, p.Date) {
			t.Dates = append(t.Dates, p.Date)
		}
	}
	slices.Sort(t.Dates)
	return t
}
