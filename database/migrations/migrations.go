package migrations

import "chihqiang/ten-admin/database/migrate"

// All 返回按执行顺序排列的全部迁移。新增版本时在此追加。
func All() []migrate.Migration {
	return []migrate.Migration{
		Migration202611240001,
	}
}
