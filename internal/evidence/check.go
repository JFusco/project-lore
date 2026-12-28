// Package evidence compares independent artifact checks. Its callers own
// authorization and provenance. Imported agent claims are never checks.
package evidence

import "crypto/sha256"

// Rule describes one exact-content check within an authorized checkout.
// All identifiers are local aliases. A different client, prerequisite or
// expected value starts a separate comparison.
type Rule struct {
	Project, Checkout, Client, Target, Prerequisite int64
	Expected                                        [32]byte
}

// Check holds no artifact bytes and cannot be built from a tool's verdict.
type Check struct {
	rule     Rule
	revision int64
	digest   [32]byte
}

// Inspect takes bytes from an independent snapshot reader. Missing input
// is distinct from an observed empty file.
func (r Rule) Inspect(revision, actualTarget int64, content []byte) Check {
	if r.Project <= 0 || r.Checkout <= 0 || r.Client <= 0 || r.Target <= 0 ||
		r.Prerequisite <= 0 || r.Expected == ([32]byte{}) || revision <= 0 ||
		actualTarget != r.Target || content == nil {
		return Check{}
	}
	return Check{rule: r, revision: revision, digest: sha256.Sum256(content)}
}

type Effect uint8

const (
	Unverified Effect = iota
	Interrupted
	Denied
	Disputed
	Confirmed
)

// Change is the link between two observations of one task. Scope and
// revisions must come from the same authority as the snapshot reader.
type Change struct {
	Rule           Rule
	Task, From, To int64
	Effect         Effect
}

type Outcome string

const (
	Inconclusive Outcome = "inconclusive"
	Unchanged    Outcome = "unchanged"
	Persisted    Outcome = "failure_persisted"
	Recovered    Outcome = "verified_recovery"
)

type Trial struct {
	Before, After Check
	Change        Change
}

func (t Trial) Outcome() Outcome {
	a, b, c := t.Before, t.After, t.Change
	if a.revision == 0 || b.revision == 0 || a.rule != b.rule || a.rule != c.Rule ||
		c.Task <= 0 || c.From != a.revision || c.To != b.revision ||
		a.digest == a.rule.Expected || c.Effect != Confirmed {
		return Inconclusive
	}
	if c.From == c.To && a.digest != b.digest {
		// The same immutable revision cannot give two different answers.
		return Inconclusive
	}
	return compare(a.digest, b.digest, b.rule.Expected)
}

// Compare uses bytes from the two pinned snapshots. The caller must
// establish matching target, checker and prerequisites before comparing.
func Compare(before, after, expected []byte) Outcome {
	if before == nil || after == nil || expected == nil {
		return Inconclusive
	}
	return compare(sha256.Sum256(before), sha256.Sum256(after), sha256.Sum256(expected))
}

func compare(before, after, expected [32]byte) Outcome {
	if before == expected {
		return Inconclusive
	}
	if before == after {
		return Unchanged
	}
	if after != expected {
		return Persisted
	}
	return Recovered
}
