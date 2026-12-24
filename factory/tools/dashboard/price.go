// card: C4-6

// Package dashboard prices what a request used: tokens times a dated rate row (the rules of measure/tools/price.py).
package dashboard

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"factory/tools/journal"
	"factory/tools/local"
	"fmt"
	"io/fs"
	"maps"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// kinds are the token kinds a rate row prices; cache_write is the 5-minute writes ONLY, a total in it would price the 1-hour writes twice.
// They are journal.TokenKinds itself, the one list (re-review t-10606LOQ R3): fill and cacheSplit cut it at 3.
var kinds = journal.TokenKinds

// promptKinds are the kinds of a prompt, one home for the tier of Price and the page's hot-cache share: the spec closes
// "prompt tokens = in + cache read + both writes" as `estimate, not verified`, so a correction lands here once (re-review
// t-10662LOQ R3).
var promptKinds = []string{"in", "cache_read", "cache_write", "cache_write_1h"}

func promptTokens(tok map[string]int64) (n int64) {
	for _, k := range promptKinds {
		n += tok[k]
	}
	return n
}

// maxTokens: a count above it is unmeasured, so 10^12 x 12 digits stays exact (price.py N2).
const maxTokens = journal.MaxTokens // the one constant (journal.go)

// numberMask is the one mask of a rate: digits, optional .digits, at most 12 each side (price.py NUMBER).
var numberMask = regexp.MustCompile(`^[0-9]{1,12}(\.[0-9]{1,12})?$`)

// Rate is one rate row, per million tokens, exact.
type Rate struct {
	Model, Speed, Currency, TariffDate string
	PromptOver                         int64
	Per                                map[string]*big.Rat
	OffPeak                            *big.Rat // the share of the peak price charged off peak; nil: one price at every hour
}

// Tokens is one bucket's token counts by kind; an absent kind is unknown, never 0 (cache_write_1h alone is optional).
type Tokens map[string]int64

// Result is one bucket priced: Why set means `unmeasured: <Why>`, never 0. Low is the price off peak, Price itself for a row with none.
type Result struct {
	Price, Low     *big.Rat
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

// rowJSON is one rate row as written (measure/rates.yaml form); Raw keeps every value as text so a rate is exact.
type rowJSON struct {
	Model, Currency, Speed string
	TariffDate             string                     `json:"tariff_date"`
	Raw                    map[string]json.RawMessage `json:"-"`
}

func (j *rowJSON) UnmarshalJSON(b []byte) error {
	type plain rowJSON
	if err := json.Unmarshal(b, (*plain)(j)); err != nil {
		return err
	}
	return json.Unmarshal(b, &j.Raw)
}

// rate checks every field a reader uses (price.py row_why) and returns the row.
func (j rowJSON) rate() (Rate, error) {
	r := Rate{Model: j.Model, Currency: j.Currency, TariffDate: j.TariffDate, Speed: cmp.Or(j.Speed, "standard"), Per: map[string]*big.Rat{}}
	if j.Model == "" || j.Currency == "" {
		return r, errors.New("rate row lacks model or currency")
	}
	if !validDay(j.TariffDate) {
		return r, fmt.Errorf("tariff_date %q is not a date YYYY-MM-DD", j.TariffDate)
	}
	if raw, ok := j.Raw["prompt_over"]; ok { // present and null is refused too (price.py positive)
		n, err := strconv.ParseInt(string(raw), 10, 64)
		if err != nil || n <= 0 {
			return r, fmt.Errorf("prompt_over %s is not a positive integer", raw)
		}
		r.PromptOver = n
	}
	for _, k := range kinds {
		if n, ok := j.Raw[k]; ok {
			if !numberMask.Match(n) {
				return r, fmt.Errorf("rate %s %s is not digits with optional .digits, at most 12 each side", k, n)
			}
			r.Per[k], _ = new(big.Rat).SetString(string(n))
		}
	}
	var err error
	if raw, ok := j.Raw["off_peak"]; ok {
		r.OffPeak, err = offPeak(raw)
	}
	return r, err
}

// offPeak reads a row's optional share: digits as a rate, above 0 and below 1.
func offPeak(raw json.RawMessage) (*big.Rat, error) {
	if numberMask.Match(raw) {
		if v, _ := new(big.Rat).SetString(string(raw)); v.Sign() > 0 && v.Cmp(big.NewRat(1, 1)) < 0 {
			return v, nil
		}
	}
	return nil, fmt.Errorf("off_peak %s is not digits above 0 and below 1", raw)
}

// ParseRates reads the list form `{"rows": [...]}` or the correction form, one `- {JSON object}` per line (measure/rates.yaml).
func ParseRates(data []byte) ([]Rate, error) {
	var rows []rowJSON
	var err error
	if t := bytes.TrimSpace(data); bytes.HasPrefix(t, []byte("{")) {
		var doc struct{ Rows []rowJSON }
		err = local.DecodeJSON(t, &doc)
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
		if err := local.DecodeJSON([]byte(strings.TrimPrefix(line, "-")), &j); err != nil {
			return nil, fmt.Errorf("line %d: not a rate row (%w)", n+1, err)
		}
		rows = append(rows, j)
	}
	return rows, nil
}

// Loaded is the rate rows a page prices with: Why set means no list (`unmeasured: no rate list`, tokens still shown); Notes name a correction that could not be read.
type Loaded struct {
	Rates []Rate
	Why   string
	Notes []string
}

// readRegular reads one file through the factory's confined reader; absent is (nil, false, nil). An error loses its path: a page shows it to a person (RULES Delivery and reporting).
func readRegular(path string) (data []byte, found bool, err error) {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err == nil {
		data, found, err = local.RegularFile(root, filepath.Base(path), 0)
		err = errors.Join(err, root.Close()) // closed before the path-dropping below, so a close error is dropped of its path too
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	return data, found, err
}

// Load reads the package list and the person's correction file. A correction replaces every list row of its model, whatever the dates (bucket and pick then run over its rows alone).
func Load(listPath, correctionPath string) Loaded {
	data, found, err := readRegular(listPath)
	if err == nil && found {
		var list []Rate
		if list, err = ParseRates(data); err == nil {
			return withCorrection(list, correctionPath)
		}
	}
	if err == nil {
		err = errors.New("absent")
	}
	return Loaded{Why: "no rate list: " + err.Error()}
}

func withCorrection(list []Rate, path string) Loaded {
	if path == "" { // no correction file at all: not the folder "." (a caller with none passes "")
		return Loaded{Rates: list}
	}
	data, found, err := readRegular(path)
	if err == nil && !found {
		return Loaded{Rates: list}
	}
	var corr []Rate
	if err == nil {
		corr, err = ParseRates(data)
	}
	if err != nil {
		return Loaded{Rates: list, Notes: []string{"correction unreadable, the list alone: " + err.Error()}}
	}
	for _, r := range list {
		if !slices.ContainsFunc(corr, func(c Rate) bool { return c.Model == r.Model }) {
			corr = append(corr, r)
		}
	}
	return Loaded{Rates: corr}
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

// pick is the latest row of the bucket that is not after `at` ("" = no limit); with none, the earliest one: a row's date
// is the day its page was read, not the day the price began.
func pick(rates []Rate, key, at string) *Rate {
	var best, first *Rate
	for i, r := range rates {
		if r.key() != key {
			continue
		}
		if first == nil || r.TariffDate < first.TariffDate {
			first = &rates[i]
		}
		if (at == "" || r.TariffDate <= at) && (best == nil || r.TariffDate > best.TariffDate) {
			best = &rates[i]
		}
	}
	return cmp.Or(best, first)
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
	low := total
	if row.OffPeak != nil {
		low = new(big.Rat).Mul(total, row.OffPeak)
	}
	return Result{Price: total, Low: low, Currency: row.Currency, Date: row.TariffDate}
}

// Request is one request's usage as the capture read it.
type Request struct {
	Model           string `json:"model"`
	Speed           string `json:"speed"`
	Tokens          Tokens `json:"tokens"`
	CacheWriteTotal *int64 `json:"cache_write_total"` // writes with no 5m/1h split
	ServerTools     int64  `json:"server_tools"`      // server-tool uses, which no rate prices
	Incomplete      string `json:"incomplete"`        // the price gaps of the request, joined: `<field>=<value>` of a field that is not price-neutral, `<field>=null` of a null usage, `profile names no <row>`, `server tool uses unknown: <name>`
}

// Part is one request's money: From..To (equal unless the cache write has no split or the price depends on the hour) in
// Currency, the known part when Why names a gap.
type Part struct {
	Currency, Date string
	From, To       *big.Rat
	Why            []string
}

// Price prices one request by Bucket, pick and Compute; a gap is named in Why, the known part stays, nothing is 0 or exact.
func Price(rates []Rate, r Request, at string) Part {
	tok, why, hi, open := fill(maps.Clone(r.Tokens), r.CacheWriteTotal)
	if r.ServerTools > 0 {
		why = append(why, fmt.Sprintf("%d server tool uses with no rate", r.ServerTools))
	}
	if r.Incomplete != "" {
		why = append(why, r.Incomplete)
	}
	prompt := promptTokens(tok)
	if open && slices.ContainsFunc(rates, func(x Rate) bool { return x.Model == r.Model && x.PromptOver >= prompt && x.PromptOver > 0 }) {
		return Part{Why: append(why, "prompt tier unknown")} // an unknown prompt kind may sit over a tier: no rate is guessed
	}
	key := Bucket(rates, r.Model, r.Speed, prompt)
	lo := Compute(rates, key, tok, at)
	up := lo
	if hi != nil {
		up = Compute(rates, key, hi, at)
	}
	if lo.Why != "" || up.Why != "" {
		return Part{Why: append(why, cmp.Or(lo.Why, up.Why))}
	}
	from, to := lo.Low, up.Price
	if up.Low.Cmp(from) < 0 { // a 1h write may cost less than a 5m one
		from = up.Low
	}
	if lo.Price.Cmp(to) > 0 {
		to = lo.Price
	}
	return Part{Currency: lo.Currency, Date: lo.Date, From: from, To: to, Why: why}
}

// fill names every unknown kind: in, out, cache_read and the writes are never 0 when absent (AR-27, AR-28). open: a kind of the prompt is unknown, so its tier is.
func fill(tok Tokens, total *int64) (Tokens, []string, Tokens, bool) {
	if tok == nil {
		tok = Tokens{}
	}
	var why []string
	open := false
	for _, k := range kinds[:3] {
		if _, ok := tok[k]; !ok {
			why, tok[k], open = append(why, k+" unknown"), 0, open || k != "out"
		}
	}
	n := len(why)
	hi := cacheSplit(tok, total, &why)
	return tok, why, hi, open || len(why) > n
}

// cacheSplit settles the writes. A total is 5m + 1h writes: with one kind absent it is that kind's rest (exact); with both absent a range (hi: all 1h, tok: all 5m). Else each absent kind is named.
func cacheSplit(tok Tokens, total *int64, why *[]string) Tokens {
	var gap []string
	for _, k := range kinds[3:] {
		if _, ok := tok[k]; !ok {
			gap = append(gap, k)
		}
	}
	if len(gap) == 0 {
		return nil
	}
	rest := int64(-1)
	if total != nil {
		rest = *total - tok["cache_write"] - tok["cache_write_1h"]
	}
	for _, k := range gap {
		tok[k] = 0
	}
	switch {
	case rest < 0:
		*why = append(*why, gap[0]+" unknown")
	case len(gap) == 1:
		tok[gap[0]] = rest
	default:
		hi := maps.Clone(tok)
		tok["cache_write"], hi["cache_write_1h"] = rest, rest
		return hi
	}
	return nil
}

// Amount is the one form of a known sum of money on the page: exact decimals with the zeros trimmed, so a
// known small sum never reads as 0. A rate and off_peak have at most 12 decimals each and a count divides by 10^6, so
// 30 places are exact.
func Amount(r *big.Rat) string {
	text := strings.TrimRight(r.FloatString(30), "0")
	return strings.TrimSuffix(text, ".")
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
