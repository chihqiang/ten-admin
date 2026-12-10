package migrate

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

// Seed 是一个可重复执行的初始化步骤。实现方必须保证 Run 幂等。
type Seed interface {
	Name() string
	Run(ctx context.Context, database *gorm.DB) error
}

// RunSeeds 按顺序执行种子步骤，出错时带步骤名返回。
func RunSeeds(ctx context.Context, database *gorm.DB, seeds ...Seed) error {
	for _, seed := range seeds {
		if seed == nil {
			continue
		}
		if err := seed.Run(ctx, database); err != nil {
			name := seed.Name()
			if name == "" {
				name = "unnamed"
			}
			return fmt.Errorf("seed %s: %w", name, err)
		}
	}
	return nil
}
