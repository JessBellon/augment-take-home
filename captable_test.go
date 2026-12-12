package augment_test

import (
	"testing"

	augment "github.com/JessBellon/augment-funds"
	"github.com/stretchr/testify/assert"
)

// Mutation test finding (CONDITIONALS_BOUNDARY).
func TestCanTake(t *testing.T) {
	t.Parallel()
	t.Run("remainder > 0", func(t *testing.T) {
		t.Parallel()
		r := augment.CapTableRow{Shares: 10}
		assert.True(t, r.CanTake(1))
	})
	t.Run("remainder == 0", func(t *testing.T) {
		t.Parallel()
		r := augment.CapTableRow{Shares: 10}
		assert.True(t, r.CanTake(10))
	})

	t.Run("remainder < 0", func(t *testing.T) {
		t.Parallel()
		r := augment.CapTableRow{Shares: 10}
		assert.False(t, r.CanTake(11))
	})
}
