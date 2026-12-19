// card: C4-6

package dashboard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type priceCase struct {
	Kind, Name, Model, Speed string
	Tokens                   Tokens
	Requests                 []Request
	List, Project            []json.RawMessage
	Expect                   struct {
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
		list := doc.List
		if c.List != nil {
			list = c.List
		}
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
	res := Compute(rates, key, c.Tokens, "")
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

// Edges: no list -> unmeasured with the reason (tokens stay shown by the caller); an unreadable correction is named and the list stays alone.
func TestLoadEdges(t *testing.T) {
	dir := t.TempDir()
	if l := Load(filepath.Join(dir, "absent.yaml"), ""); !strings.HasPrefix(l.Why, "no rate list") || l.Rates != nil {
		t.Errorf("absent list: %+v", l)
	}
	list := filepath.Join(dir, "list.json")
	row := `{"model":"m","in":1,"out":2,"cache_read":0,"cache_write":1,"currency":"USD","tariff_date":"2026-12-01"}`
	for name, body := range map[string]string{"list.json": `{"rows":[` + row + `]}`, "bad.yaml": "- {not json}\n", "date.yaml": "- " + strings.Replace(row, "2026-12-01", "2026-6-1", 1) + "\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, bad := range []string{"bad.yaml", "date.yaml"} {
		l := Load(list, filepath.Join(dir, bad))
		if len(l.Rates) != 1 || len(l.Notes) != 1 || !strings.Contains(l.Notes[0], "the list alone") {
			t.Errorf("%s: %+v", bad, l)
		}
	}
}
