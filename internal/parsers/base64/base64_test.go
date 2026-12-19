package base64

import (
	b64 "encoding/base64"
	"encoding/csv"
	"os"
	"strings"
	"testing"
)

func TestVerifiedLayouts(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open("testdata/layouts.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 5
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 57 {
		t.Fatalf("expected 57 layouts, got %d", len(rows))
	}
	for _, row := range rows {
		t.Run(row[0], func(t *testing.T) {
			l, err := p.Parse(row[0])
			if err != nil {
				t.Fatal(err)
			}
			for i, r := range l {
				if r.Name != row[i+1] {
					t.Fatalf("room %d: got %s want %s", i, r.Name, row[i+1])
				}
			}
			if l[2].Next != nil {
				t.Fatal("unexpected exit from the last room")
			}
			models := []string{l[0].DeadEnd.Model, l[0].Next.Model, l[1].Next.Model, l[2].DeadEnd.Model}
			if side := l[1].DeadEnd; side != nil {
				models = append(models, side.Model)
			}
			if got := strings.Join(models, ","); got != row[4] {
				t.Fatalf("got %s want %s", got, row[4])
			}
		})
	}
}

func TestRoute(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatal(err)
	}
	layout, err := p.Parse("LHQkEAgVfCE0PmQiBiyc0AWcTcCIBBAAAQBCAA.lp")
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range [3][3]string{{"W", "N", "S"}, {"N2", "N1", "W"}, {"D", "", "B"}} {
		r := layout[i]
		got := [3]string{r.Doors[r.Entry], "", r.Doors[r.DeadEnd.Door]}
		if r.Next != nil {
			got[1] = r.Doors[r.Next.Door]
		}
		if got != want {
			t.Errorf("%s: got %v want %v", r.Name, got, want)
		}
	}
}

func TestInvalidLayouts(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatal(err)
	}
	const payload = "LHJWkiBRuI0N4j4R4ruhChu4mwgBAAIABAA"
	raw, err := b64.RawStdEncoding.DecodeString(payload)
	if err != nil {
		t.Fatal(err)
	}
	invalid := []string{"", ".lp", "not-base64!.lp", payload, payload + ".lp.bak", "foo/" + payload + ".lp"}
	for i := 0; i < 14; i++ {
		invalid = append(invalid, b64.RawStdEncoding.EncodeToString(raw[:i])+".lp")
	}
	for _, bit := range []int{0, 15, 23, 26, 35, 57, 79, 90} {
		clone := append([]byte(nil), raw...)
		clone[bit/8] ^= 1 << (7 - bit%8)
		invalid = append(invalid, b64.RawStdEncoding.EncodeToString(clone)+".lp")
	}
	for _, name := range invalid {
		if _, err := p.Parse(name); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	if _, err := p.Parse(payload + ".lp"); err != nil {
		t.Fatal(err)
	}
}
