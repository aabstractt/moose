package match

import (
	"time"

	"github.com/aabstractt/moose/lang"
	"github.com/df-mc/dragonfly/server/world"
	"go.uber.org/atomic"
)

type Border struct {
	firstShrinkAt  time.Duration
	shrinkInterval time.Duration
	nextShrinkAt   time.Time

	initialSize *atomic.Uint32
	currentSize *atomic.Uint32

	// randomTeleportAtThreshold is used to determine if the players outside the border should be teleported
	// randomly within the border just when the border shrinks to 500x500
	randomTeleportAtThreshold *atomic.Bool

	injected *atomic.Bool
}

func newBorder() *Border {
	return &Border{
		firstShrinkAt: time.Minute * 25, // Default to 60 seconds for
		nextShrinkAt:  time.Time{},
		initialSize:   atomic.NewUint32(100), // Default initial size of 100
		currentSize:   atomic.NewUint32(100), // Start with the same size as initial size

		randomTeleportAtThreshold: atomic.NewBool(true), // Default to false, meaning no random teleportation at threshold
		injected:                  atomic.NewBool(false),
	}
}

// Inject initializes the border properties for the match.
func (b *Border) Inject(tx *world.Tx) {
	if b.injected == nil {
		panic("match/border: Inject called on a Border without 'injected' initialized")
	}

	if b.injected.Load() {
		panic("match/border: Inject called on a Border that is already injected")
	}

	b.nextShrinkAt = time.Now().Add(b.firstShrinkAt)
	b.currentSize.Store(b.InitialSize())

	b.injected.Store(true)
}

// FirstShrinkAt returns the match time when the first border shrink will occur.
func (b *Border) FirstShrinkAt() time.Duration {
	return b.firstShrinkAt
}

// SetFirstShrinkAt sets the match time when the first border shrink will occur.
// It panics if the duration is negative.
func (b *Border) SetFirstShrinkAt(d time.Duration) {
	if d < 0 {
		panic("match/border: SetFirstShrinkAt called with negative duration")
	}

	b.firstShrinkAt = d
}

// ShrinkInterval returns the match time interval between border shrinks.
func (b *Border) ShrinkInterval() time.Duration {
	return b.shrinkInterval
}

// SetShrinkInterval sets the match time interval between border shrinks.
func (b *Border) SetShrinkInterval(d time.Duration) {
	if d < 0 {
		panic("match/border: SetShrinkInterval called with negative duration")
	}

	b.shrinkInterval = d
}

// NextShrinkAt returns the match time when the next border shrink will occur.
func (b *Border) NextShrinkAt() time.Time {
	if b.nextShrinkAt.IsZero() {
		panic("match/border: NextShrinkAt called on a Border without 'nextShrinkAt' initialized")
	}

	return b.nextShrinkAt
}

// SetNextShrinkAt sets the match time when the next border shrink will occur.
func (b *Border) SetNextShrinkAt(t time.Time) {
	if t.IsZero() {
		panic("match/border: SetNextShrinkAt called with zero time")
	}

	b.nextShrinkAt = t
}

// InitialSize returns the initial border size in blocks.
// It panics if the initialSize field is not initialized.
func (b *Border) InitialSize() uint32 {
	if b.initialSize == nil {
		panic("match/border: InitialSize called on a Border without 'initialSize' initialized")
	}

	return b.initialSize.Load()
}

// SetInitialSize sets the initial border size in blocks.
// It panics if the initialSize field is not initialized.
func (b *Border) SetInitialSize(size uint32) {
	if b.initialSize == nil {
		panic("match/border: SetInitialSize called on a Border without 'initialSize' initialized")
	}

	b.initialSize.Store(size)
}

// CurrentSize returns the current border size in blocks.
func (b *Border) CurrentSize() uint32 {
	if b.currentSize == nil {
		panic("match/border: CurrentSize called on a Border without 'currentSize' initialized")
	}

	return b.currentSize.Load()
}

func (b *Border) NextSize() uint32 {
	if b.currentSize == nil {
		panic("match/border: NextSize called on a Border without 'currentSize' initialized")
	}

	current := b.currentSize.Load()
	if current <= 20 {
		return 20 // Minimum size of the border is 20 blocks.
	}

	// Calculate the next size based on the current size.
	return current - 1
}

// ShouldRandomizeTeleportAtThreshold sets whether the players outside the border should be teleported randomly within the border
// when the border shrinks to 500x500 blocks.
// I know the name is a shitty name, but it is what it is.
func (b *Border) ShouldRandomizeTeleportAtThreshold() bool {
	if b.randomTeleportAtThreshold == nil {
		panic("match/border: randomTeleportAtThreshold called on a Border without 'randomTeleportAtThreshold' initialized")
	}

	return b.randomTeleportAtThreshold.Load()
}

func (b *Border) ToggleRandomTeleportAtThreshold() {
	if b.randomTeleportAtThreshold == nil {
		panic("match/border: ToggleRandomTeleportAtThreshold called on a Border without 'randomTeleportAtThreshold' initialized")
	}

	b.randomTeleportAtThreshold.Store(!b.randomTeleportAtThreshold.Load())
}

func (b *Border) Shrink() {
	if b.currentSize == nil {
		panic("match/border: Shrink called on a Border without 'currentSize' initialized")
	}

	if b.initialSize == nil {
		panic("match/border: Shrink called on a Border without 'initialSize' initialized")
	}

	current := b.currentSize.Load()
	if current <= 20 {
		panic("match/border: Trying to shrink border below minimum size of 20 blocks")
	}

	// Shrink the border by 1 block.
	newSize := current - 1
	b.currentSize.Store(newSize)

	// Reset the next shrink time to the first shrink time.
	b.nextShrinkAt = time.Now().Add(b.firstShrinkAt)
}

func (b *Border) Board() string {
	if b.NextSize() == 0 {
		return lang.BoardBorderWithoutRemaining.Build(20)
	}

	remaining := b.nextShrinkAt.Sub(time.Now())
	if remaining > 5*time.Minute {
		return lang.BoardBorderWithoutRemaining.Build(b.CurrentSize())
	}

	return lang.BoardBorderWithRemaining.Build(b.CurrentSize(), lang.NiceBorderTime(remaining))
}
