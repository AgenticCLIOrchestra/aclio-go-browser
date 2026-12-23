package preset

import "testing"

func TestNVDABrailleTablesCollation(t *testing.T) {
	for _, output := range []bool{true, false} {
		tabs := NVDABrailleTables(output)
		for i, x := range tabs {
			if x.Name != "Māori Braille" {
				continue
			}
			if i == 0 || tabs[i-1].Name != "Manipuri grade 1" || tabs[i+1].Name != "Marathi grade 1" {
				t.Fatalf("output=%v: Māori Braille at %d between %q and %q", output, i, tabs[i-1].Name, tabs[i+1].Name)
			}
			return
		}
	}
	t.Fatal("Māori Braille not listed")
}
