package bplustree

import (
	"fmt"
	"sort"
)

type LeafNode struct {
	parent  *InternalNode // 指向父节点
	keys    []int         // 存储的键，保持有序
	records []*Record     // 指向实际记录的指针
	next    *LeafNode     // 指向右侧的兄弟叶子节点
}

func (n *LeafNode) getParent() *InternalNode  { return n.parent }
func (n *LeafNode) setParent(p *InternalNode) { n.parent = p }

func (n *LeafNode) String() string {
	return fmt.Sprintf("Leaf(Keys: %v)", n.keys)
}

func (n *LeafNode) find(key int) (*Record, bool) {
	i := sort.SearchInts(n.keys, key)
	if i < len(n.keys) && n.keys[i] == key {
		return n.records[i], true
	}
	return nil, false
}

// insert 在叶子节点中插入一个新的键值对，并在需要时处理分裂。
func (n *LeafNode) insert(key int, value string, tree *BPlusTree) {
	// 找到新键应该插入的位置
	insertPos := sort.SearchInts(n.keys, key)

	// 插入新的键
	n.keys = append(n.keys, 0)
	copy(n.keys[insertPos+1:], n.keys[insertPos:])
	n.keys[insertPos] = key

	// 插入新的记录
	newRecord := &Record{Key: key, Value: value}
	n.records = append(n.records, nil)
	copy(n.records[insertPos+1:], n.records[insertPos:])
	n.records[insertPos] = newRecord

	// 检查是否需要分裂 (键的数量超过了 Order-1)
	if len(n.keys) <= Order-1 {
		// 不需要分裂，操作完成
		return
	}

	// === 需要分裂 ===
	// 创建一个新的叶子节点
	newLeaf := &LeafNode{
		parent: n.parent, // 新旧节点的父节点暂时相同
	}

	// 定义分裂点
	splitPoint := (Order) / 2

	// 将后半部分的键和记录移动到新节点
	newLeaf.keys = append(newLeaf.keys, n.keys[splitPoint:]...)
	newLeaf.records = append(newLeaf.records, n.records[splitPoint:]...)

	// 截断当前节点
	n.keys = n.keys[:splitPoint]
	n.records = n.records[:splitPoint]

	// 更新叶子节点链表
	newLeaf.next = n.next
	n.next = newLeaf

	// 获取需要提升到父节点的键 (新节点的第一个键)
	promotedKey := newLeaf.keys[0]

	// 将提升的键插入到父节点中
	tree.insertIntoParent(n, promotedKey, newLeaf)
}
