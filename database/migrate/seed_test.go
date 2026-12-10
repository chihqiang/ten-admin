package migrate

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type testSeed struct {
	name string
	run  func(context.Context, *gorm.DB) error
}

func (s testSeed) Name() string { return s.name }

func (s testSeed) Run(ctx context.Context, database *gorm.DB) error {
	return s.run(ctx, database)
}

func TestRunSeedsOrderAndError(t *testing.T) {
	var order []string
	sentinel := errors.New("boom")
	err := RunSeeds(context.Background(), nil,
		testSeed{name: "first", run: func(context.Context, *gorm.DB) error {
			order = append(order, "first")
			return nil
		}},
		testSeed{name: "second", run: func(context.Context, *gorm.DB) error {
			order = append(order, "second")
			return sentinel
		}},
		testSeed{name: "never", run: func(context.Context, *gorm.DB) error {
			order = append(order, "never")
			return nil
		}},
	)
	require.Error(t, err)
	assert.ErrorIs(t, err, sentinel)
	assert.Contains(t, err.Error(), "seed second")
	assert.Equal(t, []string{"first", "second"}, order)
}
