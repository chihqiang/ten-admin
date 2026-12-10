package authz

import (
	"context"
	"fmt"
	"sort"
	"sync/atomic"
	"time"

	"github.com/chihqiang/ten-go/core/cache"
	"github.com/chihqiang/ten-go/core/logger"
	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
)

// Grant 是账号的授权快照：角色编码、权限码与数据范围。
type Grant struct {
	Roles []string `json:"roles"`
	Perms []string `json:"perms"`
	// Predicate 是各角色数据范围的并集（取最宽）。
	Predicate Predicate `json:"predicate"`
	// MaxScope 是各角色中最宽的数据范围，用于限制该账号可以授予的范围。
	MaxScope DataScope `json:"maxScope,omitempty"`
}

// Contains 报告 perms 是否包含 perm（精确匹配）。
func (g Grant) Contains(perm string) bool {
	for _, p := range g.Perms {
		if p == perm {
			return true
		}
	}
	return false
}

// HasRole 报告账号是否拥有任一给定角色。
func (g Grant) HasRole(roles []string) bool {
	for _, want := range roles {
		for _, has := range g.Roles {
			if has == want {
				return true
			}
		}
	}
	return false
}

// Authorizer 从数据库加载账号授权并按需缓存。
type Authorizer struct {
	db         *gorm.DB
	superRoles []string
	cache      cache.Cache
	cacheTTL   time.Duration
	// generation 在全局失效时自增，旧键因此不再可达，实现 O(1) 的整体失效。
	generation atomic.Uint64
}

// New 创建使用进程内缓存的 Authorizer。cacheTTL 非正数时不启用缓存。
func New(ctx context.Context, database *gorm.DB, superRoles []string, cacheTTL time.Duration) *Authorizer {
	var c cache.Cache
	if cacheTTL > 0 {
		c = cache.NewMemCache(ctx, cacheTTL)
	}
	return NewWithCache(ctx, database, superRoles, cacheTTL, c)
}

// NewWithCache 使用调用方提供的缓存（如 Redis）创建 Authorizer。
// c 为 nil 时不启用缓存；缓存的全局代际键在实例之间共享。
func NewWithCache(_ context.Context, database *gorm.DB, superRoles []string, cacheTTL time.Duration, c cache.Cache) *Authorizer {
	return &Authorizer{db: database, superRoles: superRoles, cache: c, cacheTTL: cacheTTL}
}

// 缓存键前缀，避免与其他模块的键冲突。
const (
	cacheKeyPrefix     = "authz:grant:"
	cacheGenerationKey = "authz:generation"
)

// SuperRoles 返回配置的超级角色列表。
func (a *Authorizer) SuperRoles() []string {
	return a.superRoles
}

// cacheKey 返回带代际号的缓存键。代际号优先从共享缓存读取，使
// 多实例部署下 InvalidateAll 能立即生效；缓存不可用时退回本进程计数。
func (a *Authorizer) cacheKey(ctx context.Context, uid int64) string {
	generation := a.generation.Load()
	if a.cache != nil {
		if value, err := a.cache.Get(ctx, cacheGenerationKey); err == nil {
			if n, ok := numeric(value); ok {
				generation = uint64(n)
			}
		}
	}
	return fmt.Sprintf("%s%d:%d", cacheKeyPrefix, generation, uid)
}

// numeric 把缓存中的数字统一转换为 int64。
func numeric(value any) (int64, bool) {
	switch v := value.(type) {
	case int:
		return int64(v), true
	case int64:
		return v, true
	case uint64:
		return int64(v), true
	case float64:
		return int64(v), true
	case string:
		var n int64
		if _, err := fmt.Sscan(v, &n); err == nil {
			return n, true
		}
	}
	return 0, false
}

// Grant 返回账号的授权快照，命中缓存时不会访问数据库。
func (a *Authorizer) Grant(ctx context.Context, uid int64) (Grant, error) {
	key := a.cacheKey(ctx, uid)
	if a.cache != nil {
		if grant, err := cache.GetAs[Grant](ctx, a.cache, key); err == nil {
			return grant, nil
		}
	}

	grant, err := a.load(ctx, uid)
	if err != nil {
		return Grant{}, err
	}
	if a.cache != nil {
		if err := a.cache.SetEx(ctx, key, grant, a.cacheTTL); err != nil {
			logger.WarnCtx(ctx, "authz: 写入权限缓存失败", logger.Err(err))
		}
	}
	return grant, nil
}

// load 从数据库读取账号的角色、权限码与数据范围。
func (a *Authorizer) load(ctx context.Context, uid int64) (Grant, error) {
	var account model.Account
	if err := a.db.WithContext(ctx).
		Preload("Roles", "status = ?", model.StatusEnabled).
		Preload("Roles.Menus", "status = ?", model.StatusEnabled).
		First(&account, uid).Error; err != nil {
		return Grant{}, fmt.Errorf("authz: 读取账号授权失败: %w", err)
	}

	grant := Grant{}
	maxScope := DataScope("")
	allScope := false
	seen := make(map[string]struct{})
	depts := make(map[int64]struct{})
	accounts := make(map[int64]struct{})

	for _, role := range account.Roles {
		grant.Roles = append(grant.Roles, role.Code)
		if scope := DataScope(role.DataScope); scope.Rank() > maxScope.Rank() {
			maxScope = scope
		}
		for _, menu := range role.Menus {
			if menu.Permission == "" {
				continue
			}
			if _, dup := seen[menu.Permission]; dup {
				continue
			}
			seen[menu.Permission] = struct{}{}
			grant.Perms = append(grant.Perms, menu.Permission)
		}

		// 数据范围按并集合并：任一角色为 all 即不限制。
		switch DataScope(role.DataScope) {
		case ScopeAll:
			allScope = true
		case ScopeDept:
			if account.DeptID != 0 {
				ids, err := a.descendants(ctx, account.DeptID)
				if err != nil {
					return Grant{}, err
				}
				for _, id := range ids {
					depts[id] = struct{}{}
				}
			}
		case ScopeSelf:
			accounts[account.ID] = struct{}{}
		}
	}

	if allScope {
		grant.Predicate = Predicate{All: true}
	} else {
		grant.Predicate = Predicate{DeptIDs: sortedIDs(depts), AccountIDs: sortedIDs(accounts)}
	}
	grant.MaxScope = maxScope
	return grant, nil
}

// descendants 返回部门自身及其全部下级部门。
func (a *Authorizer) descendants(ctx context.Context, deptID int64) ([]int64, error) {
	var rows []model.Dept
	if err := a.db.WithContext(ctx).Select("id", "parent_id").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("authz: 读取部门树失败: %w", err)
	}

	children := make(map[int64][]int64, len(rows))
	for _, row := range rows {
		children[row.ParentID] = append(children[row.ParentID], row.ID)
	}

	seen := map[int64]struct{}{deptID: {}}
	queue := []int64{deptID}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, child := range children[current] {
			if _, dup := seen[child]; dup {
				continue
			}
			seen[child] = struct{}{}
			queue = append(queue, child)
		}
	}

	ids := make([]int64, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	return ids, nil
}

// sortedIDs 把集合转成有序切片，保证缓存内容稳定。
func sortedIDs(set map[int64]struct{}) []int64 {
	if len(set) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(set))
	for id := range set {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// Descendants 返回部门自身及其全部下级部门 ID，供数据范围过滤与授权校验复用。
func (a *Authorizer) Descendants(ctx context.Context, deptID int64) ([]int64, error) {
	return a.descendants(ctx, deptID)
}

// IsSuper 报告账号是否拥有任一超级角色。
func (a *Authorizer) IsSuper(ctx context.Context, uid int64) (bool, error) {
	grant, err := a.Grant(ctx, uid)
	if err != nil {
		return false, err
	}
	return grant.HasRole(a.superRoles), nil
}

// Invalidate 清除单个账号的授权缓存，账号自身变更（改角色、禁用、删除）后调用。
func (a *Authorizer) Invalidate(ctx context.Context, uid int64) error {
	if a.cache == nil {
		return nil
	}
	return a.cache.Delete(ctx, a.cacheKey(ctx, uid))
}

// InvalidateAll 使全部账号的授权缓存失效，菜单/权限码级变更后调用。
// 共享缓存下会递增跨实例的代际键；旧条目在 TTL 到期后自然清理。
func (a *Authorizer) InvalidateAll(ctx context.Context) {
	a.generation.Add(1)
	if a.cache == nil {
		return
	}
	if err := a.cache.Increment(ctx, cacheGenerationKey, 1); err != nil {
		logger.WarnCtx(ctx, "authz: 递增全局缓存代际失败", logger.Err(err))
	}
}

// Predicate 返回账号的数据范围；超级角色不限制。
func (a *Authorizer) Predicate(ctx context.Context, uid int64) (Predicate, error) {
	grant, err := a.Grant(ctx, uid)
	if err != nil {
		return Predicate{}, err
	}
	if grant.HasRole(a.superRoles) {
		return Predicate{All: true}, nil
	}
	return grant.Predicate, nil
}

// Can 报告账号是否拥有权限码 perm；超级角色直接放行。
func (a *Authorizer) Can(ctx context.Context, uid int64, perm string) (bool, error) {
	grant, err := a.Grant(ctx, uid)
	if err != nil {
		return false, err
	}
	if grant.HasRole(a.superRoles) {
		return true, nil
	}
	return grant.Contains(perm), nil
}
