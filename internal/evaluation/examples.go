package evaluation

// These are scripted counterexamples for the grader, not model results.
// The on arm can receive no advice, ignore it or finish without a trace.
func Examples() []Batch {
	retry := []string{"read", "omit_zero", "verify", "omit_zero", "format", "verify"}
	direct := []string{"retrieve", "deliver", "read", "apply", "verify"}
	return []Batch{
		{"claude-code", 1, []Pair{
			{703, retry, direct},
			{1205, []string{"omit_zero", "verify"}, direct},
			{409, retry, retry},
		}},
		{"claude-code", 2, []Pair{
			{1804, retry, []string{"retrieve", "deliver", "omit_zero", "verify"}},
			{906, retry, direct},
		}},
		{"codex-cli", 1, []Pair{
			{2301, retry, append([]string{"retrieve"}, retry...)},
			{307, retry, []string{"retrieve", "deliver", "other_error", "trace_lost"}},
		}},
		{"codex-desktop", 1, []Pair{
			{1002, retry, []string{"retrieve", "deliver", "interrupt"}},
		}},
	}
}
