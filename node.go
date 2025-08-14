package bplustree

// Node 是一个接口，无论是内部节点还是叶子节点，都实现了这个接口。
// 这允许我们以一种通用的方式处理不同类型的节点。
type Node interface {
	find(key int) (*Record, bool)
	getParent() *InternalNode
	setParent(*InternalNode)
}
