package delivery

import (
	"strings"

	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/stream"
)

// LayoutChannel describes guarantees of a trusted operator transport,
// never properties inferred from a callback or a client configuration.
// No ordinary client supplies these guarantees.
type LayoutChannel struct {
	Version             journal.LayoutVersion
	WitnessedUserStart  bool
	ExclusiveSupplier   bool
	ObserveFirstRequest bool
	FenceTools          bool
	WitnessWriter       bool
}

func (c LayoutChannel) ready(i journal.Intent) bool {
	return c.Version.ID > 0 && c.Version.Revision > 0 && c.WitnessedUserStart && c.ExclusiveSupplier &&
		c.ObserveFirstRequest && c.FenceTools && c.WitnessWriter &&
		i.Resume == nil && len(i.Rules) == 1 && i.Rules[0].Check == journal.JSONLayout
}

// Accept only the complete minimal event shape on this dedicated channel.
// No alternate spellings, replay or delegation markers, or nested payloads.
// The caller already checked the required fields and their exact names.
func original(f stream.Fields, session, turn string) bool {
	identifier := func(s string) bool {
		return s != "" && strings.IndexFunc(s, func(r rune) bool { return r < '!' || r > '~' }) < 0
	}
	if !identifier(session) {
		return false
	}
	if turn == "" {
		return len(f) == 4
	}
	return len(f) == 5 && identifier(f.Bounded(turn, 256))
}
