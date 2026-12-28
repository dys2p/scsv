package scsv

import (
	"encoding/csv"
	"slices"
	"strings"
	"testing"
)

type record struct {
	Date string `csv:"date"`
	Foo  string
	Bar  string `csv:"-"`
	ID   int    `csv:"id"`
	Okay bool   `csv:"ok"`
}

func TestRead(t *testing.T) {
	const in = `id,date,ok
4,2025-01-01,true
2,2025-01-02,false`

	r := csv.NewReader(strings.NewReader(in))
	got, err := ReadAll[record](r)
	if err != nil {
		t.Fatalf("got err: %v", err)
	}

	want := []record{
		{Date: "2025-01-01", ID: 4, Okay: true},
		{Date: "2025-01-02", ID: 2, Okay: false},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestReadExtraColumn(t *testing.T) {
	const in = `id,date,ok,extra
4,2025-01-01,true,Hello
2,2025-01-02,false,World`

	r := csv.NewReader(strings.NewReader(in))
	_, err := ReadAll[record](r)

	want := `csv column "extra" not found in struct`
	if got := err.Error(); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestReadMissingColumn(t *testing.T) {
	const in = `id,date
4,2025-01-01
2,2025-01-02`

	r := csv.NewReader(strings.NewReader(in))
	got, err := ReadAll[record](r)
	if err != nil {
		t.Fatalf("got err: %v", err)
	}

	want := []record{
		{Date: "2025-01-01", ID: 4, Okay: false},
		{Date: "2025-01-02", ID: 2, Okay: false},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
