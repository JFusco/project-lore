package evidence

import "testing"

func TestIndependent(t *testing.T) {
	first := Repair{1, "a", "b", "c", Recovered}
	for _, r := range []Repair{{2, "a", "d", "e", Recovered}, {3, "d", "b", "e", Recovered}, {4, "d", "e", "c", Recovered}, {5, "", "d", "e", Recovered}, {6, "d", "e", "f", Persisted}} {
		if n := len(Independent([]Repair{first, r}, Recovered)); n != 1 {
			t.Fatal(r, n)
		}
	}
	// A repeated task's other change must not turn a replay into support.
	rows := []Repair{first, {2, "a", "d", "e", Recovered}, {3, "f", "g", "c", Recovered}}
	if n := len(Independent(rows, Recovered)); n != 1 {
		t.Fatalf("revert credited as independent: %d", n)
	}
}
