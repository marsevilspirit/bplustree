package bplustree

import (
	"fmt"
	"sort"
)

// InternalNode 代表 B+ 树的内部节点（或称索引节点）。
type InternalNode struct {
	parent *InternalNode // 指向父节点
	keys   []int         // 存储的键，作为路由的依据
	childs []Node        // 指向子节点（可以是内部节点，也可以是叶子节点）
}

func (n *InternalNode) getParent() *InternalNode  { return n.parent }
func (n *InternalNode) setParent(p *InternalNode) { n.parent = p }

// 为了方便调试，我们先为节点添加一个简单的打印方法
func (n *InternalNode) String() string {
	return fmt.Sprintf("Internal(Keys: %v)", n.keys)
}

func (n *InternalNode) find(key int) (*Record, bool) {
	i := 0
	for i < len(n.keys) && key >= n.keys[i] {
		i++
	}
	// 确保索引在有效范围内
	if i >= len(n.childs) {
		return nil, false
	}
	return n.childs[i].find(key)
}

func (n *InternalNode) insertChild(key int, child Node) {
	// 找到插入位置
	i := sort.SearchInts(n.keys, key)

	// 插入键
	n.keys = append(n.keys, 0)
	copy(n.keys[i+1:], n.keys[i:])
	n.keys[i] = key

	// 插入子节点指针
	n.childs = append(n.childs, nil)
	copy(n.childs[i+2:], n.childs[i+1:])
	n.childs[i+1] = child
}
