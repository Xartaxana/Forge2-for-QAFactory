// card: C4-6

package dashboard

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func testRates(t *testing.T) []Rate {
	t.Helper()
	r, err := LoadRates("../../tests/testdata/reference-rates")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestPriceMatchesForgeBuckets(t *testing.T) {
	r := testRates(t)
	b, err := os.ReadFile("../../tests/testdata/price_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Model, Speed, Expected string
		Counts                       map[string]int64
	}
	if err = json.Unmarshal(b, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			got := Price(r, c.Model, c.Speed, c.Counts, "", 0)
			if got.From != c.Expected || got.To != c.Expected ||
				(got.Reason == "") != (c.Expected != "") ||
				(c.Expected != "" && (got.Source == "" || got.TariffDate == "")) {
				t.Fatal(got)
			}
		})
	}
}

func samplePriceRates() []Rate {
	return []Rate{
		{Model: "sample-standard", TariffDate: "2026-01-01", Basis: "list_price", Currency: "USD", Source: "synthetic", In: "4", Out: "20", Read: "0.20", Write: "5", Write1h: "8"},
		{Model: "sample-small", TariffDate: "2026-01-01", Basis: "list_price", Currency: "USD", Source: "synthetic", In: "0.10"},
		{Model: "sample-small", TariffDate: "2026-01-01", Basis: "list_price", Currency: "USD", Source: "synthetic", In: "0.50", PromptOver: 100000},
	}
}

func TestPriceUncertainty(t *testing.T) {
	r := samplePriceRates()
	tokens := map[string]int64{"in": 0, "out": 1000, "cache_read": 0, "cache_write_total": 3000}
	price := func(model, incomplete string, calls int64) Quote {
		return Price(r, model, "standard", tokens, incomplete, calls)
	}
	known := price("sample-standard", "", 0)
	if known.From != "0.035" || known.To != "0.044" {
		t.Fatal(known)
	}
	unknown := price("no-such-model", "", 0)
	for _, q := range []Quote{unknown, price("sample-standard", "nonstandard request", 0), price("sample-standard", "", 1), Price(r, "sample-standard", "", nil, "", 0)} {
		if q.Reason == "" || q.From != "" {
			t.Fatal(q)
		}
	}
	euro := known
	euro.Currency = "EUR"
	total := SummarizePrice([]Quote{euro, unknown, known, known})
	if total != "incomplete: no matching rate; known part: from 0.035 to 0.044 EUR + from 0.07 to 0.088 USD" {
		t.Fatal(total)
	}
	if got := SummarizePrice(nil); !strings.HasPrefix(got, "unmeasured:") {
		t.Fatal(got)
	}
}

func TestProjectRowsReplaceModelTiers(t *testing.T) {
	r := append(samplePriceRates(), Rate{Model: "sample-small", Basis: "project", In: "1", TariffDate: "2025-01-01", Currency: "EUR", Source: "synthetic project tariff"})
	q := Price(r, "sample-small", "", map[string]int64{"in": 100001, "out": 0, "cache_read": 0, "cache_write": 0, "cache_write_1h": 0}, "", 0)
	if q.From != "0.100001" || q.TariffDate != "2025-01-01" || q.Currency != "EUR" {
		t.Fatal(q)
	}
}

func TestPriceRefusesInvalidPresentCounts(t *testing.T) {
	r := samplePriceRates()
	for _, field := range []string{"cache_write", "cache_write_total", "unexpected"} {
		counts := map[string]int64{"in": 0, "out": 0, "cache_read": 0, "cache_write_total": 0}
		if field == "cache_write_total" {
			counts["cache_write"], counts["cache_write_1h"] = 0, 0
		}
		counts[field] = -1
		if field == "unexpected" {
			counts[field] = 0
		}
		if q := Price(r, "sample-standard", "", counts, "", 0); q.Reason == "" || q.From != "" {
			t.Fatal(field, q)
		}
	}
}

func TestPricePicksLatestRateInBucket(t *testing.T) {
	r := append(samplePriceRates(), Rate{Model: "sample-standard", Basis: "list_price", In: "3.25", TariffDate: "2027-01-01", Currency: "USD", Source: "synthetic future offer"})
	q := Price(r, "sample-standard", "", map[string]int64{"in": 1_000_000, "out": 0, "cache_read": 0, "cache_write": 0, "cache_write_1h": 0}, "", 0)
	if q.From != "3.25" || q.TariffDate != "2027-01-01" {
		t.Fatal(q)
	}
}
