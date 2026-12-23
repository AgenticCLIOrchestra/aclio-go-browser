package preset

import "testing"

func TestNVDABrailleTablesCollation(t *testing.T) {
	for _, output := range []bool{true, false} {
		tabs := NVDABrailleTables(output)
		found := false
		for i, x := range tabs {
			if x.Name != "Māori Braille" {
				continue
			}
			found = true
			if i == 0 || i+1 >= len(tabs) || tabs[i-1].Name != "Manipuri grade 1" || tabs[i+1].Name != "Marathi grade 1" {
				t.Fatalf("output=%v: Māori Braille at %d of %d, not between Manipuri grade 1 and Marathi grade 1", output, i, len(tabs))
			}
			break
		}
		if !found {
			t.Fatalf("output=%v: Māori Braille not listed", output)
		}
	}
}
