package journal

import (
	"os"
	"os/exec"
	"testing"
)

// Exit the helper with an uncommitted transaction and no deferred closes.
// The next process must see the committed prefix only.
func TestAbruptRestart(t *testing.T) {
	const flag = "LORE_TEST_PRIVATE_RESTART_DIR"
	if os.Getenv(flag) == "child" && len(os.Args) > 1 && os.Args[len(os.Args)-1] == "lore-test-child" {
		d, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		j := open(t, d)
		if _, err := j.Append(t.Context(), scope, []byte(first)); err != nil {
			t.Fatal(err)
		}
		tx, err := j.db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		if _, err = tx.Exec("UPDATE observations SET conflict=1"); err != nil {
			t.Fatal(err)
		}
		os.Exit(23)
	}
	d := dir(t)
	cmd := exec.Command(os.Args[0], "-test.run=^TestAbruptRestart$", "lore-test-child")
	cmd.Dir = d
	cmd.Env = append(os.Environ(), flag+"=child")
	if err, ok := cmd.Run().(*exec.ExitError); !ok || err.ExitCode() != 23 {
		t.Fatal("helper did not reach simulated crash", err)
	}
	j := open(t, d)
	rows, err := j.Read(t.Context(), scope)
	if err != nil || len(rows) != 1 || rows[0].Conflicted {
		t.Fatal("partial transaction visible", err)
	}
	if ok, err := j.Append(t.Context(), scope, []byte(next)); !ok || err != nil {
		t.Fatal(ok, err)
	}
}
