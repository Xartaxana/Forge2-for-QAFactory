// card: C4-6

package dashboard

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type priceCase struct {
	Kind, Name, Model, Speed, At string
	Tokens                       Tokens
	Requests                     []Request
	Extra, Project               []json.RawMessage
	Expect                       struct {
		Bucket, Currency, Date, Unmeasured string
		Price                              float64
		Money                              map[string][2]float64
		Why, Dates                         []string
	}
}

// write puts rows into a file as the correction form (one `- {JSON}` per line) and returns its path.
func write(t *testing.T, name string, rows []json.RawMessage) string {
	t.Helper()
	var b strings.Builder
	for _, r := range rows {
		b.WriteString("- " + string(r) + "\n")
	}
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// Expected figures are those of measure/tools/price.py::compute for a bucket and the SUM RULE summed by hand for a sum (1b N3).
func TestPriceCases(t *testing.T) {
	var doc struct {
		List  []json.RawMessage
		Cases []priceCase
	}
	data, err := os.ReadFile("testdata/price_cases.json")
	if err != nil || json.Unmarshal(data, &doc) != nil {
		t.Fatal("cases unreadable", err)
	}
	for _, c := range doc.Cases {
		list := append(slices.Clone(doc.List), c.Extra...)
		corr := filepath.Join(t.TempDir(), "none")
		if c.Project != nil {
			corr = write(t, "rates.yaml", c.Project)
		}
		l := Load(write(t, "list.yaml", list), corr)
		if l.Why != "" || len(l.Notes) > 0 {
			t.Fatalf("%s: load %+v", c.Name, l)
		}
		if c.Kind == "bucket" {
			checkBucket(t, c, l.Rates)
		} else {
			checkSum(t, c, l.Rates)
		}
	}
}

func checkBucket(t *testing.T, c priceCase, rates []Rate) {
	prompt := c.Tokens["in"] + c.Tokens["cache_read"] + c.Tokens["cache_write"] + c.Tokens["cache_write_1h"]
	key := Bucket(rates, c.Model, c.Speed, prompt)
	res := Compute(rates, key, c.Tokens, c.At)
	var price float64
	if res.Price != nil {
		price, _ = res.Price.Float64()
	}
	e := c.Expect
	if key != e.Bucket || res.Why != e.Unmeasured || price != e.Price || res.Currency != e.Currency || res.Date != e.Date {
		t.Errorf("%s: got %s %v %q %s %s, want %+v", c.Name, key, price, res.Why, res.Currency, res.Date, e)
	}
}

func checkSum(t *testing.T, c priceCase, rates []Rate) {
	var parts []Part
	for _, r := range c.Requests {
		parts = append(parts, Price(rates, r, ""))
	}
	tot := Sum(parts)
	money := map[string][2]float64{}
	for cur, m := range tot.Money {
		from, _ := m[0].Float64()
		to, _ := m[1].Float64()
		money[cur] = [2]float64{from, to}
	}
	e := c.Expect
	if !reflect.DeepEqual(money, e.Money) || !reflect.DeepEqual(append([]string{}, tot.Why...), append([]string{}, e.Why...)) || !reflect.DeepEqual(tot.Dates, e.Dates) {
		t.Errorf("%s: got %v %v %v, want %+v", c.Name, money, tot.Why, tot.Dates, e)
	}
}

// Edges: no list -> unmeasured with the reason, never a path (N4 shows it to a person); an unreadable correction is named and the list stays alone;
// the reader is the factory's strict one (a repeated key, trailing text, a null prompt_over refused as measure/tools/price.py does).
func TestLoadEdges(t *testing.T) {
	dir := t.TempDir()
	if l := Load(filepath.Join(dir, "absent.yaml"), ""); !strings.HasPrefix(l.Why, "no rate list") || strings.Contains(l.Why, dir) || l.Rates != nil {
		t.Errorf("absent list: %+v", l)
	}
	row := `{"model":"m","in":1,"out":2,"cache_read":0,"cache_write":1,"currency":"USD","tariff_date":"2026-12-01"}`
	list := filepath.Join(dir, "list.json")
	files := map[string]string{
		list:                           `{"rows":[` + row + `]}`,
		filepath.Join(dir, "bad"):      "- {not json}\n",
		filepath.Join(dir, "date"):     "- " + strings.Replace(row, "2026-12-01", "2026-6-1", 1) + "\n",
		filepath.Join(dir, "dup"):      "- " + strings.Replace(row, `"in":1`, `"in":1,"in":100`, 1) + "\n",
		filepath.Join(dir, "null"):     "- " + strings.Replace(row, `"in":1`, `"prompt_over":null`, 1) + "\n",
		filepath.Join(dir, "zero"):     "- " + strings.Replace(row, `"in":1`, `"prompt_over":0`, 1) + "\n",
		filepath.Join(dir, "trailing"): "- " + row + " garbage\n",
	}
	bad := []string{"bad", "date", "dup", "null", "zero", "trailing"}
	for i, v := range []string{"0", "1", "1.5", `"half"`, "null"} { // off_peak: digits above 0 and below 1
		bad = append(bad, fmt.Sprint("off", i))
		files[filepath.Join(dir, fmt.Sprint("off", i))] = "- " + strings.Replace(row, `"in":1`, `"in":1,"off_peak":`+v, 1) + "\n"
	}
	for name, body := range files {
		if err := os.WriteFile(name, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, bad := range bad {
		l := Load(list, filepath.Join(dir, bad))
		if len(l.Rates) != 1 || len(l.Notes) != 1 || !strings.Contains(l.Notes[0], "the list alone") {
			t.Errorf("%s: %+v", bad, l)
		}
	}
	trail := filepath.Join(dir, "dup.json")
	if err := os.WriteFile(trail, []byte(strings.Replace(files[list], `"in":1`, `"in":1,"in":100`, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if l := Load(trail, ""); !strings.HasPrefix(l.Why, "no rate list") {
		t.Errorf("repeated key in the list: %+v", l)
	}
	if l := Load(list, ""); l.Why != "" || len(l.Notes) != 0 || len(l.Rates) != 1 {
		t.Errorf("list alone: %+v", l)
	}
}

// Expected from the price spec of L-562IMT, N3 2: the four shipped rows, the long one over 272000 prompt tokens, none back-dated.
func TestShippedLongRates(t *testing.T) {
	rates := Load("../../data/rates.yaml", "").Rates
	for _, model := range []string{"gpt-6.3-astra", "gpt-6.2-astra"} {
		for _, c := range []struct {
			read      int64
			day, want string
		}{{100000, "2026-12-24", "40.84"}, {200000, "2026-12-24", "61.76"}, {100000, "2026-12-23", "40.84"}} {
			got := Price(rates, Request{Model: model, Tokens: Tokens{"in": 100000, "out": 1000000, "cache_read": c.read, "cache_write": 0, "cache_write_1h": 0}}, c.day)
			said := strings.Join(got.Why, ", ")
			if got.From != nil {
				said = Amount(got.From)
			}
			if said != c.want {
				t.Error(model, c.day, c.read, said, c.want)
			}
		}
	}
}

// A range whose two ends round to one amount shows it once; the title keeps both (review t-10946IMT F5).
func TestMoneySmallRange(t *testing.T) {
	c := money(Total{Money: map[string][2]*big.Rat{"USD": {big.NewRat(6, 1000), big.NewRat(12, 1000)}}}, map[string]string{"usd": "$"}, text{})
	if c.Show != "$0.01" || c.Title != "$0.006 to $0.012" {
		t.Errorf("got %q, title %q", c.Show, c.Title)
	}
}
