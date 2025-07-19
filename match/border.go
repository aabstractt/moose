package match

import (
	"go.uber.org/atomic"
	"time"
)

type Border struct {
	firstBorderShrinkAt time.Duration
	initialBorderSize   *atomic.Uint32
}

// FirstBorderShrinkAt returns the match time when the first border shrink will occur.
func (b *Border) FirstBorderShrinkAt() time.Duration {
	return b.firstBorderShrinkAt
}

// SetFirstBorderShrinkAt sets the match time when the first border shrink will occur.
// It panics if the duration is negative.
func (b *Border) SetFirstBorderShrinkAt(d time.Duration) {
	if d < 0 {
		panic("match/border: SetFirstBorderShrinkAt called with negative duration")
	}

	b.firstBorderShrinkAt = d
}

// InitialBorderSize returns the initial border size in blocks.
// It panics if the initialBorderSize field is not initialized.
func (b *Border) InitialBorderSize() uint32 {
	if b.initialBorderSize == nil {
		panic("match/border: InitialBorderSize called on a Border without 'initialBorderSize' initialized")
	}

	return b.initialBorderSize.Load()
}

// SetInitialBorderSize sets the initial border size in blocks.
// It panics if the initialBorderSize field is not initialized.
func (b *Border) SetInitialBorderSize(size uint32) {
	if b.initialBorderSize == nil {
		panic("match/border: SetInitialBorderSize called on a Border without 'initialBorderSize' initialized")
	}

	b.initialBorderSize.Store(size)
}
