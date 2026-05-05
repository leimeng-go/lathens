package module

// FilterRule defines behavior of module communication.
// FilterRule 定义模块通信的行为。
type FilterRule int

const (
	// Default filter rule does not alter default/parent behavior.
	// Default 过滤规则不改变默认/父级行为。
	Default FilterRule = iota
	// Include treats modules the usual way.
	// Used for reverting Exclude of parent path.
	// Include 以常规方式处理模块。
	// 用于恢复父路径的 Exclude 设置。
	Include
	// Exclude filter rule excludes package and its children from communication.
	// Exclude 过滤规则将包及其子包从通信中排除。
	Exclude
	// Direct filter rule forces the package to be fetched directly from upstream proxy.
	// Direct 过滤规则强制直接从上游代理获取包。
	Direct
)
