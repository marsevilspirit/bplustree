package bplustree

import "sort"

// Order 定义了 B+ 树的阶数。
// 阶数 m 决定了每个节点可以容纳的键和子节点的数量。
// - 内部节点最多有 m 个子节点，m-1 个键。
// - 内部节点最少有 ceil(m/2) 个子节点。
// - 叶子节点最多有 m-1 个键。
// - 叶子节点最少有 floor((m-1)/2) 个键。
// 为了教学和调试方便，我们选择一个较小的阶数，比如 4。
const Order = 4

type BPlusTree struct {
	root Node
}

func NewBPlusTree() *BPlusTree {
	return &BPlusTree{
		root: nil,
	}
}

func (t *BPlusTree) Lookup(key int) (*Record, bool) {
	if t.root == nil {
		return nil, false
	}

	return t.root.find(key)
}

func (t *BPlusTree) Insert(key int, value string) {
	// 如果树是空的，创建一个叶子节点作为根
	if t.root == nil {
		leaf := &LeafNode{
			keys:    []int{key},
			records: []*Record{{Key: key, Value: value}},
		}
		t.root = leaf
		return
	}

	// 找到应该插入的叶子节点
	leafToInsert := t.findLeaf(key)

	// 向叶子节点插入，并处理可能的分裂
	leafToInsert.insert(key, value, t)
}

// RangeScan 执行一个范围查询，返回在 [startKey, endKey] 范围内的所有记录。
func (t *BPlusTree) RangeScan(startKey, endKey int) []*Record {
	var results []*Record

	// 1. 找到起始的叶子节点
	leaf := t.findLeaf(startKey)
	if leaf == nil {
		return results
	}

	// 2. 在起始叶子节点中找到起始位置
	startIdx := sort.SearchInts(leaf.keys, startKey)

	// 3. 遍历叶子节点链表
	for leaf != nil {
		// 遍历当前叶子节点内的记录
		for i := startIdx; i < len(leaf.keys); i++ {
			key := leaf.keys[i]
			if key <= endKey {
				results = append(results, leaf.records[i])
			} else {
				// 超出范围，查询结束
				return results
			}
		}
		// 移动到下一个叶子节点
		leaf = leaf.next
		startIdx = 0 // 在后续的节点中，从头开始遍历
	}

	return results
}

// Delete 从 B+ 树中删除一个键。
func (t *BPlusTree) Delete(key int) {
	if t.root == nil {
		return // 树为空，无需删除
	}

	// 找到包含键的叶子节点
	leaf := t.findLeaf(key)
	if leaf == nil {
		return // 无法找到叶子节点或键不存在
	}

	// 在叶子节点中执行删除，并处理可能的再平衡
	t.deleteEntry(leaf, key, nil) // nil 表示从叶子节点删除的是记录，不是子节点指针
}

// findLeaf 是一个辅助方法，用于找到 key 应该被插入的叶子节点。
func (t *BPlusTree) findLeaf(key int) *LeafNode {
	var node Node = t.root

	// 循环直到我们找到一个 LeafNode
	for {
		// 类型断言，判断当前节点是不是 InternalNode
		internalNode, ok := node.(*InternalNode)
		if !ok {
			// 如果不是，那它一定是 LeafNode，我们找到了
			return node.(*LeafNode)
		}

		// 检查内部节点是否有效
		if len(internalNode.childs) == 0 {
			return nil // 无效的内部节点
		}

		// 在内部节点中找到正确的子节点路径
		// 如果内部节点没有键，直接去第一个子节点
		if len(internalNode.keys) == 0 {
			node = internalNode.childs[0]
			continue
		}

		// 对于B+树，键i指向的是小于该键的子节点
		i := 0
		for i < len(internalNode.keys) && key >= internalNode.keys[i] {
			i++
		}

		// 确保索引在有效范围内
		if i >= len(internalNode.childs) {
			return nil // 索引越界
		}

		node = internalNode.childs[i]
	}
}

// insertIntoParent 将一个分裂产生的键和新节点插入到父节点中。
// oldNode: 分裂前的节点
// key: 需要提升到父节点的键
// newNode: 分裂后产生的新节点
func (t *BPlusTree) insertIntoParent(oldNode Node, key int, newNode Node) {
	// 情况 1: oldNode 是根节点
	if oldNode == t.root {
		newRoot := &InternalNode{
			keys:   []int{key},
			childs: []Node{oldNode, newNode},
		}
		t.root = newRoot
		// 更新两个子节点的父指针
		oldNode.(interface{ setParent(*InternalNode) }).setParent(newRoot)
		newNode.(interface{ setParent(*InternalNode) }).setParent(newRoot)
		return
	}

	// 情况 2: oldNode 不是根节点，获取其父节点
	// 我们需要一个方法来获取父节点，先在接口和结构体中定义它
	parent := oldNode.(interface{ getParent() *InternalNode }).getParent()

	// 在父节点中插入新的键和子节点指针
	// 如果父节点没有满，直接插入
	if len(parent.keys) < Order-1 {
		parent.insertChild(key, newNode)
		return
	}

	// 情况 3: 父节点也满了，需要分裂父节点
	parent.insertChild(key, newNode) // 临时插入，使其超载

	// 创建一个新的内部节点
	newInternal := &InternalNode{parent: parent.parent}

	// 定义分裂点 (对于内部节点，中间的键要被提走)
	splitPoint := (Order) / 2

	// 提升的键是中间那个
	promotedKey := parent.keys[splitPoint]

	// 将分裂点之后的键移动到新内部节点
	newInternal.keys = append(newInternal.keys, parent.keys[splitPoint+1:]...)
	// 将分裂点之后的子节点移动到新内部节点
	newInternal.childs = append(newInternal.childs, parent.childs[splitPoint+1:]...)

	// 更新被移动的子节点的父指针
	for _, child := range newInternal.childs {
		child.(interface{ setParent(*InternalNode) }).setParent(newInternal)
	}

	// 截断旧的父节点
	parent.keys = parent.keys[:splitPoint]
	parent.childs = parent.childs[:splitPoint+1]

	// 递归调用，将分裂产生的键插入到更上一层的父节点
	t.insertIntoParent(parent, promotedKey, newInternal)
}

// deleteEntry 是一个递归函数，用于从节点中删除条目并进行再平衡。
// n: 当前操作的节点
// key: 要删除的键
// pointer: 在内部节点中，这是与 key 关联的子节点指针；在叶子节点中为 nil。
func (t *BPlusTree) deleteEntry(n Node, key int, pointer Node) {
	// 1. 从当前节点中删除键和对应的指针/记录
	// 如果key是-1，表示这是一个特殊的删除操作（用于再平衡）
	if key != -1 {
		switch node := n.(type) {
		case *LeafNode:
			// 从叶子节点删除
			removeRecordFromLeaf(node, key)
		case *InternalNode:
			// 从内部节点删除
			removePointerFromInternal(node, key, pointer)
		}
	}

	// 2. 如果是根节点，且删除后没有键了，特殊处理
	if n == t.root {
		// 如果根节点在删除后没有任何键了（仅在合并后发生）
		if internalRoot, ok := t.root.(*InternalNode); ok && len(internalRoot.keys) == 0 {
			// 将其唯一的子节点设为新根
			if len(internalRoot.childs) > 0 {
				t.root = internalRoot.childs[0]
				t.root.setParent(nil) // 新根没有父节点
			}
		} else if leafRoot, ok := t.root.(*LeafNode); ok && len(leafRoot.keys) == 0 {
			// 如果根节点是叶子节点且没有键了，将树设为空
			t.root = nil
		}
		return
	}

	// 3. 检查是否下溢
	minKeys := (Order - 1) / 2
	var currentKeys int
	switch node := n.(type) {
	case *LeafNode:
		currentKeys = len(node.keys)
	case *InternalNode:
		currentKeys = len(node.keys)
	}

	// 特殊处理：如果内部节点只有一个子节点，将其提升
	if internalNode, ok := n.(*InternalNode); ok && len(internalNode.childs) == 1 {
		// 这个内部节点只有一个子节点，应该被提升
		// 如果这是根节点，将唯一的子节点设为新根
		if internalNode == t.root {
			t.root = internalNode.childs[0]
			t.root.setParent(nil)
		} else {
			// 如果不是根节点，需要从父节点中删除这个节点
			parent := internalNode.getParent()
			if parent != nil {
				// 找到当前节点在父节点中的位置
				var myIndexInParent int
				for i, child := range parent.childs {
					if child == internalNode {
						myIndexInParent = i
						break
					}
				}

				// 将唯一的子节点替换当前节点
				parent.childs[myIndexInParent] = internalNode.childs[0]
				internalNode.childs[0].setParent(parent)

				// 删除对应的键（如果有的话）
				if myIndexInParent > 0 && myIndexInParent-1 < len(parent.keys) {
					copy(parent.keys[myIndexInParent-1:], parent.keys[myIndexInParent:])
					parent.keys = parent.keys[:len(parent.keys)-1]
				}
			}
		}
		return
	}

	// 特殊处理：如果叶子节点为空，需要从父节点中删除它
	if leafNode, ok := n.(*LeafNode); ok && len(leafNode.keys) == 0 {
		// 叶子节点为空，需要从父节点中删除它
		parent := n.getParent()
		if parent != nil {
			// 找到当前节点在父节点中的位置
			var myIndexInParent int
			for i, child := range parent.childs {
				if child == n {
					myIndexInParent = i
					break
				}
			}

			// 从父节点中删除这个空叶子节点
			if myIndexInParent < len(parent.childs) {
				copy(parent.childs[myIndexInParent:], parent.childs[myIndexInParent+1:])
				parent.childs = parent.childs[:len(parent.childs)-1]

				// 如果删除的是第一个子节点，需要删除对应的键
				if myIndexInParent == 0 && len(parent.keys) > 0 {
					copy(parent.keys[0:], parent.keys[1:])
					parent.keys = parent.keys[:len(parent.keys)-1]
				} else if myIndexInParent > 0 && myIndexInParent-1 < len(parent.keys) {
					// 删除对应的分隔键
					copy(parent.keys[myIndexInParent-1:], parent.keys[myIndexInParent:])
					parent.keys = parent.keys[:len(parent.keys)-1]
				}
			}

			// 递归处理父节点
			t.deleteEntry(parent, -1, nil)
		}
		return
	}

	// 检查是否下溢
	if currentKeys >= minKeys {
		return // 未发生下溢，操作结束
	}

	// === 发生下溢，需要再平衡 ===

	// 4. 尝试从兄弟节点借调或合并
	parent := n.getParent()
	if parent == nil {
		// 当前节点是根节点，无法再平衡
		return
	}

	// 找到当前节点在父节点中的位置
	var myIndexInParent int
	for i, child := range parent.childs {
		if child == n {
			myIndexInParent = i
			break
		}
	}

	// 尝试从左兄弟借调
	if myIndexInParent > 0 {
		leftSibling := parent.childs[myIndexInParent-1]
		var leftKeys int
		switch sibling := leftSibling.(type) {
		case *LeafNode:
			leftKeys = len(sibling.keys)
		case *InternalNode:
			leftKeys = len(sibling.keys)
		}
		if leftKeys > minKeys {
			t.redistributeNodes(leftSibling, n, parent, myIndexInParent-1)
			return
		}
	}

	// 尝试从右兄弟借调
	if myIndexInParent < len(parent.childs)-1 {
		rightSibling := parent.childs[myIndexInParent+1]
		var rightKeys int
		switch sibling := rightSibling.(type) {
		case *InternalNode:
			rightKeys = len(sibling.keys)
		case *LeafNode:
			rightKeys = len(sibling.keys)
		}
		if rightKeys > minKeys {
			t.redistributeNodes(n, rightSibling, parent, myIndexInParent)
			return
		}
	}

	// 5. 借调失败，只能合并
	// 优先与左兄弟合并
	if myIndexInParent > 0 {
		t.mergeNodes(parent.childs[myIndexInParent-1], n, parent, t)
	} else {
		// 没有左兄弟，与右兄弟合并
		t.mergeNodes(n, parent.childs[myIndexInParent+1], parent, t)
	}
}

// removeRecordFromLeaf 从叶子节点中删除指定的键和对应的记录
func removeRecordFromLeaf(leaf *LeafNode, key int) {
	// 找到要删除的键的位置
	i := sort.SearchInts(leaf.keys, key)
	if i >= len(leaf.keys) || leaf.keys[i] != key {
		return // 键不存在
	}

	// 删除键
	copy(leaf.keys[i:], leaf.keys[i+1:])
	leaf.keys = leaf.keys[:len(leaf.keys)-1]

	// 删除对应的记录
	copy(leaf.records[i:], leaf.records[i+1:])
	leaf.records = leaf.records[:len(leaf.records)-1]
}

// removePointerFromInternal 从内部节点中删除指定的键和对应的子节点指针
func removePointerFromInternal(internal *InternalNode, key int, pointer Node) {
	// 找到要删除的键的位置
	i := sort.SearchInts(internal.keys, key)
	if i >= len(internal.keys) || internal.keys[i] != key {
		return // 键不存在
	}

	// 删除键
	copy(internal.keys[i:], internal.keys[i+1:])
	internal.keys = internal.keys[:len(internal.keys)-1]

	// 删除对应的子节点指针
	// 注意：内部节点的子节点数量比键多1
	// 我们需要删除与键关联的子节点指针
	if i < len(internal.childs) {
		copy(internal.childs[i:], internal.childs[i+1:])
		internal.childs = internal.childs[:len(internal.childs)-1]
	}
}

// redistributeNodes 在两个兄弟节点之间重新分配键和记录/子节点
// leftNode: 左兄弟节点
// rightNode: 右兄弟节点
// parent: 父节点
// leftIndex: 左兄弟在父节点中的索引
func (t *BPlusTree) redistributeNodes(leftNode, rightNode Node, parent *InternalNode, leftIndex int) {
	// 根据节点类型选择不同的重分配策略
	switch left := leftNode.(type) {
	case *LeafNode:
		right := rightNode.(*LeafNode)
		t.redistributeLeafNodes(left, right, parent, leftIndex)
	case *InternalNode:
		right := rightNode.(*InternalNode)
		t.redistributeInternalNodes(left, right, parent, leftIndex)
	}
}

// redistributeLeafNodes 重新分配叶子节点的键和记录
func (t *BPlusTree) redistributeLeafNodes(left, right *LeafNode, parent *InternalNode, leftIndex int) {
	// 计算需要移动的键数量，使两个节点尽可能平衡
	totalKeys := len(left.keys) + len(right.keys)
	leftTarget := totalKeys / 2
	rightTarget := totalKeys - leftTarget

	// 如果左节点键数过多，向右节点移动
	if len(left.keys) > leftTarget {
		moveCount := len(left.keys) - leftTarget

		// 移动键和记录到右节点
		for i := 0; i < moveCount; i++ {
			// 从左节点末尾取出
			key := left.keys[len(left.keys)-1]
			record := left.records[len(left.records)-1]

			// 插入到右节点开头
			right.keys = append([]int{key}, right.keys...)
			right.records = append([]*Record{record}, right.records...)

			// 从左节点删除
			left.keys = left.keys[:len(left.keys)-1]
			left.records = left.records[:len(left.records)-1]
		}

		// 更新父节点中的分隔键
		parent.keys[leftIndex] = right.keys[0]
	} else {
		// 右节点键数过多，向左节点移动
		moveCount := len(right.keys) - rightTarget

		// 移动键和记录到左节点
		for i := 0; i < moveCount; i++ {
			// 从右节点开头取出
			key := right.keys[0]
			record := right.records[0]

			// 插入到左节点末尾
			left.keys = append(left.keys, key)
			left.records = append(left.records, record)

			// 从右节点删除
			right.keys = right.keys[1:]
			right.records = right.records[1:]
		}

		// 更新父节点中的分隔键
		parent.keys[leftIndex] = right.keys[0]
	}
}

// redistributeInternalNodes 重新分配内部节点的键和子节点
func (t *BPlusTree) redistributeInternalNodes(left, right *InternalNode, parent *InternalNode, leftIndex int) {
	// 计算需要移动的键数量
	totalKeys := len(left.keys) + len(right.keys)
	leftTarget := totalKeys / 2
	rightTarget := totalKeys - leftTarget

	// 如果左节点键数过多，向右节点移动
	if len(left.keys) > leftTarget {
		moveCount := len(left.keys) - leftTarget

		// 移动键和子节点到右节点
		for i := 0; i < moveCount; i++ {
			// 从左节点末尾取出
			key := left.keys[len(left.keys)-1]
			child := left.childs[len(left.childs)-1]

			// 插入到右节点开头
			right.keys = append([]int{key}, right.keys...)
			right.childs = append([]Node{child}, right.childs...)

			// 更新子节点的父指针
			child.setParent(right)

			// 从左节点删除
			left.keys = left.keys[:len(left.keys)-1]
			left.childs = left.childs[:len(left.childs)-1]
		}

		// 更新父节点中的分隔键
		if len(right.keys) > 0 {
			parent.keys[leftIndex] = right.keys[0]
		}
	} else {
		// 右节点键数过多，向左节点移动
		moveCount := len(right.keys) - rightTarget

		// 移动键和子节点到左节点
		for i := 0; i < moveCount; i++ {
			// 从右节点开头取出
			key := right.keys[0]
			child := right.childs[0]

			// 插入到左节点末尾
			left.keys = append(left.keys, key)
			left.childs = append(left.childs, child)

			// 更新子节点的父指针
			child.setParent(left)

			// 从右节点删除
			right.keys = right.keys[1:]
			right.childs = right.childs[1:]
		}

		// 更新父节点中的分隔键
		if len(right.keys) > 0 {
			parent.keys[leftIndex] = right.keys[0]
		}
	}
}

// mergeNodes 合并两个兄弟节点
// leftNode: 左兄弟节点（将被保留）
// rightNode: 右兄弟节点（将被删除）
// parent: 父节点
// tree: B+树实例
func (t *BPlusTree) mergeNodes(leftNode, rightNode Node, parent *InternalNode, tree *BPlusTree) {
	// 根据节点类型选择不同的合并策略
	switch left := leftNode.(type) {
	case *LeafNode:
		right := rightNode.(*LeafNode)
		t.mergeLeafNodes(left, right, parent, tree)
	case *InternalNode:
		right := rightNode.(*InternalNode)
		t.mergeInternalNodes(left, right, parent, tree)
	}
}

// mergeLeafNodes 合并两个叶子节点
func (t *BPlusTree) mergeLeafNodes(left, right *LeafNode, parent *InternalNode, tree *BPlusTree) {
	// 检查右节点是否为空
	if len(right.keys) == 0 {
		return // 右节点为空，无需合并
	}

	// 将右节点的所有键和记录移动到左节点
	left.keys = append(left.keys, right.keys...)
	left.records = append(left.records, right.records...)

	// 更新叶子节点链表
	left.next = right.next

	// 从父节点中删除分隔键和右子节点指针
	// 在B+树中，分隔键是父节点中用于分隔两个子节点的键
	// 我们需要找到正确的分隔键，它应该在父节点中
	var separatorIndex int

	// 遍历父节点的键，找到分隔这两个子节点的键
	for i := range parent.keys {
		// 检查这个键是否分隔了left和right节点
		if i < len(parent.childs)-1 && parent.childs[i] == left && parent.childs[i+1] == right {
			separatorIndex = i
			break
		}
	}

	// 如果找到了分隔键，删除它
	if separatorIndex < len(parent.keys) {
		copy(parent.keys[separatorIndex:], parent.keys[separatorIndex+1:])
		parent.keys = parent.keys[:len(parent.keys)-1]
	}

	// 删除右子节点指针
	// 找到右节点在父节点中的位置
	var rightIndex int
	for i, child := range parent.childs {
		if child == right {
			rightIndex = i
			break
		}
	}

	// 检查索引是否有效
	if rightIndex < len(parent.childs) {
		copy(parent.childs[rightIndex:], parent.childs[rightIndex+1:])
		parent.childs = parent.childs[:len(parent.childs)-1]
	}

	// 递归处理父节点，因为删除后可能也需要再平衡
	if parent == tree.root && len(parent.keys) == 0 {
		// 父节点是根节点且没有键了，将唯一的子节点设为新根
		if len(parent.childs) > 0 {
			tree.root = parent.childs[0]
			tree.root.setParent(nil)
		}
	} else if len(parent.keys) < (Order-1)/2 {
		// 父节点下溢，需要再平衡
		tree.deleteEntry(parent, -1, nil) // -1 表示删除分隔键，nil 表示不删除子节点
	}
}

// mergeInternalNodes 合并两个内部节点
func (t *BPlusTree) mergeInternalNodes(left, right *InternalNode, parent *InternalNode, tree *BPlusTree) {
	// 检查右节点是否为空
	if len(right.keys) == 0 {
		return // 右节点为空，无需合并
	}

	// 找到分隔键
	separatorKey := right.keys[0]

	// 将分隔键添加到左节点
	left.keys = append(left.keys, separatorKey)

	// 将右节点的所有键和子节点移动到左节点
	left.keys = append(left.keys, right.keys...)
	left.childs = append(left.childs, right.childs...)

	// 更新所有移动的子节点的父指针
	for _, child := range right.childs {
		child.setParent(left)
	}

	// 从父节点中删除分隔键和右子节点指针
	separatorIndex := sort.SearchInts(parent.keys, separatorKey)

	// 检查分隔键是否存在于父节点中
	if separatorIndex < len(parent.keys) && parent.keys[separatorIndex] == separatorKey {
		// 删除分隔键
		copy(parent.keys[separatorIndex:], parent.keys[separatorIndex+1:])
		parent.keys = parent.keys[:len(parent.keys)-1]
	}

	// 删除右子节点指针
	var rightIndex int
	for i, child := range parent.childs {
		if child == right {
			rightIndex = i
			break
		}
	}

	// 检查索引是否有效
	if rightIndex < len(parent.childs) {
		copy(parent.childs[rightIndex:], parent.childs[rightIndex+1:])
		parent.childs = parent.childs[:len(parent.childs)-1]
	}

	// 递归处理父节点
	if parent == tree.root && len(parent.keys) == 0 {
		// 父节点是根节点且没有键了，将唯一的子节点设为新根
		if len(parent.childs) > 0 {
			tree.root = parent.childs[0]
			tree.root.setParent(nil)
		}
	} else if len(parent.keys) < (Order-1)/2 {
		// 父节点下溢，需要再平衡
		tree.deleteEntry(parent, -1, nil)
	}
}
