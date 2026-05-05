package module

// ruleNode represents a node in the filter rule tree.
// ruleNode 表示过滤规则树中的一个节点。
type ruleNode struct {
	next       map[string]ruleNode
	rule       FilterRule
	qualifiers []string
}
