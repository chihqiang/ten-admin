package kit

// BuildTree 把扁平节点组装成树。
//
//   - id/parentID 读取节点标识与父标识；
//   - setChildren 把已组装的子节点写回节点；
//   - 父节点不在 items 中时，节点会被提升为根节点；
//   - 检测到环时停止继续展开，避免死循环。
func BuildTree[T any](
	items []T,
	id func(T) int64,
	parentID func(T) int64,
	setChildren func(*T, []T),
) []T {
	return BuildTreeBy(items, id, parentID,
		func(parent int64) bool { return parent == 0 },
		setChildren,
	)
}

// BuildTreeBy 是 BuildTree 的泛型键版本，适用于 code 等非 int64 标识。
// isRoot 判断某个父标识是否代表根节点。
func BuildTreeBy[T any, K comparable](
	items []T,
	id func(T) K,
	parentID func(T) K,
	isRoot func(K) bool,
	setChildren func(*T, []T),
) []T {
	if len(items) == 0 {
		return []T{}
	}

	visible := make(map[K]struct{}, len(items))
	for _, item := range items {
		visible[id(item)] = struct{}{}
	}

	children := make(map[K][]T, len(items))
	for _, item := range items {
		parent := parentID(item)
		if isRoot(parent) {
			continue
		}
		if _, ok := visible[parent]; ok {
			children[parent] = append(children[parent], item)
		}
	}

	var build func(T, map[K]struct{}) T
	build = func(item T, path map[K]struct{}) T {
		nodeID := id(item)
		if _, seen := path[nodeID]; seen {
			return item
		}
		path[nodeID] = struct{}{}

		kids := children[nodeID]
		built := make([]T, 0, len(kids))
		for _, kid := range kids {
			built = append(built, build(kid, path))
		}
		delete(path, nodeID)
		setChildren(&item, built)
		return item
	}

	roots := make([]T, 0, len(items))
	for _, item := range items {
		parent := parentID(item)
		if _, ok := visible[parent]; ok && !isRoot(parent) {
			continue
		}
		roots = append(roots, build(item, make(map[K]struct{})))
	}
	return roots
}
