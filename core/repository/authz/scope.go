package authz

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
)

// DataScope 是角色的数据范围。
type DataScope string

const (
	// ScopeAll 可见全部数据。
	ScopeAll DataScope = "all"
	// ScopeDept 可见本人所属部门及其下级部门的数据。
	ScopeDept DataScope = "dept"
	// ScopeSelf 仅可见本人创建的数据。
	ScopeSelf DataScope = "self"
	// ScopeNone 不可见任何数据。
	ScopeNone DataScope = "none"
)

// Valid 报告 s 是否是已知的数据范围。
func (s DataScope) Valid() bool {
	switch s {
	case ScopeAll, ScopeDept, ScopeSelf, ScopeNone:
		return true
	}
	return false
}

// Rank 返回数据范围的宽度排名，用于判断操作者能否授予某个范围。
// none < self < dept < all；未知取值的排名为 0。
func (s DataScope) Rank() int {
	switch s {
	case ScopeAll:
		return 5
	case ScopeDept:
		return 3
	case ScopeSelf:
		return 1
	default:
		return 0
	}
}

// ManageableValues 返回 rank 不超过 s 的所有数据范围取值。用于把“操作者
// 能授予哪些数据范围”下推到 SQL。
func (s DataScope) ManageableValues() []string {
	maxRank := s.Rank()
	candidates := []DataScope{
		ScopeNone, ScopeSelf, ScopeDept, ScopeAll,
	}
	values := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate.Rank() <= maxRank {
			values = append(values, string(candidate))
		}
	}
	return values
}

// Predicate 是数据范围展开后的过滤条件。调用方据此拼装查询，例如
// "dept_id IN (DeptIDs) OR id IN (AccountIDs)"。
type Predicate struct {
	// All 为真时忽略其余字段，表示不限制。
	All bool `json:"all,omitempty"`
	// DeptIDs 是可见部门。
	DeptIDs []int64 `json:"deptIds,omitempty"`
	// AccountIDs 是可见的账号（ScopeSelf 时为账号本人）。
	AccountIDs []int64 `json:"accountIds,omitempty"`
}

// Empty 报告该条件是否匹配不到任何数据。
func (p Predicate) Empty() bool {
	return !p.All && len(p.DeptIDs) == 0 && len(p.AccountIDs) == 0
}

// FilterAccounts 把数据范围条件并入账号查询。空条件返回恒假查询，
// 避免拼出 dept_id IN () 之类的非法 SQL。
//
// 条件依赖 accounts 表的 dept_id 与 id 列，因此只适用于账号查询；
// 其他资源应按自身的外键关系自行拼装。
func (p Predicate) FilterAccounts(db *gorm.DB) *gorm.DB {
	switch {
	case p.All:
		return db
	case p.Empty():
		return db.Where("1 = 0")
	default:
		return db.Where("(dept_id IN ? OR id IN ?)", p.DeptIDs, p.AccountIDs)
	}
}

// VisibleAccountIDs 返回数据范围内可见的账号 ID；all 为 true 表示不限制。
// 用于审计日志、在线会话、附件等按账号归属过滤的资源。
func (a *Authorizer) VisibleAccountIDs(ctx context.Context, uid int64) ([]int64, bool, error) {
	predicate, err := a.Predicate(ctx, uid)
	if err != nil {
		return nil, false, err
	}
	if predicate.All {
		return nil, true, nil
	}
	if predicate.Empty() {
		return []int64{}, false, nil
	}

	var ids []int64
	if err := a.db.WithContext(ctx).Model(&model.Account{}).
		Where("(dept_id IN ? OR id IN ?)", predicate.DeptIDs, predicate.AccountIDs).
		Pluck("id", &ids).Error; err != nil {
		return nil, false, fmt.Errorf("authz: 查询可见账号失败: %w", err)
	}
	return ids, false, nil
}

// VisibleAccountsQuery 返回可见账号 ID 的子查询，调用方用
// `Where("account_id IN (?)", sub)` 交给数据库做半连接，避免把 ID 全量
// 读进内存再绑定成超长 IN 列表。
func (a *Authorizer) VisibleAccountsQuery(ctx context.Context, uid int64) (*gorm.DB, bool, error) {
	predicate, err := a.Predicate(ctx, uid)
	if err != nil {
		return nil, false, err
	}
	if predicate.All {
		return nil, true, nil
	}
	query := a.db.WithContext(ctx).Model(&model.Account{}).Select("id")
	if predicate.Empty() {
		return query.Where("1 = 0"), false, nil
	}
	return query.Where("(dept_id IN ? OR id IN ?)", predicate.DeptIDs, predicate.AccountIDs), false, nil
}

// AccountsQuery 返回可见账号 ID 的子查询，供 `IN (?)` 做半连接。
// All 为真时返回 nil，调用方应跳过过滤。
func (p Predicate) AccountsQuery(db *gorm.DB) *gorm.DB {
	if p.All {
		return nil
	}
	query := db.Model(&model.Account{}).Select("id")
	if p.Empty() {
		return query.Where("1 = 0")
	}
	return query.Where("(dept_id IN ? OR id IN ?)", p.DeptIDs, p.AccountIDs)
}
