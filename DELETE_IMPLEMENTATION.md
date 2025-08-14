# B+树删除操作实现详解

## 概述

B+树的删除操作比插入操作更复杂，因为它需要处理删除后可能出现的"下溢"（underflow）问题。本文档详细解释了删除操作的实现原理和代码实现。

## 删除操作的基本步骤

### 1. 查找和删除
- 首先在B+树中找到包含要删除键的叶子节点
- 从叶子节点中删除该键和对应的记录

### 2. 检查下溢
- 删除后检查节点是否满足最小键数要求
- 对于阶数为m的B+树：
  - 叶子节点最少需要 `⌊(m-1)/2⌋` 个键
  - 内部节点最少需要 `⌈m/2⌉-1` 个键

### 3. 再平衡处理
如果发生下溢，有两种解决方案：
- **借调（Redistribution）**：从兄弟节点借调键和记录/子节点
- **合并（Merging）**：与兄弟节点合并

## 代码实现详解

### 主要删除函数

```go
func (t *BPlusTree) Delete(key int) {
    if t.root == nil {
        return // 树为空，无需删除
    }

    // 找到包含键的叶子节点
    leaf := t.findLeaf(key)
    if leaf == nil {
        return // 键不存在
    }

    // 在叶子节点中执行删除，并处理可能的再平衡
    t.deleteEntry(leaf, key, nil)
}
```

### 递归删除函数

```go
func (t *BPlusTree) deleteEntry(n Node, key int, pointer Node) {
    // 1. 从当前节点中删除键和对应的指针/记录
    switch node := n.(type) {
    case *LeafNode:
        removeRecordFromLeaf(node, key)
    case *InternalNode:
        removePointerFromInternal(node, key, pointer)
    }

    // 2. 检查是否下溢
    minKeys := (Order - 1) / 2
    var currentKeys int
    switch node := n.(type) {
    case *LeafNode:
        currentKeys = len(node.keys)
    case *InternalNode:
        currentKeys = len(node.keys)
    }
    
    if currentKeys >= minKeys {
        return // 未发生下溢，操作结束
    }

    // 3. 尝试借调或合并
    // ... 借调和合并逻辑
}
```

### 借调操作

借调操作试图从兄弟节点借调键和记录/子节点，以避免合并：

```go
func (t *BPlusTree) redistributeNodes(leftNode, rightNode Node, parent *InternalNode, leftIndex int) {
    switch left := leftNode.(type) {
    case *LeafNode:
        right := rightNode.(*LeafNode)
        t.redistributeLeafNodes(left, right, parent, leftIndex)
    case *InternalNode:
        right := rightNode.(*InternalNode)
        t.redistributeInternalNodes(left, right, parent, leftIndex)
    }
}
```

**叶子节点借调策略**：
- 计算两个节点的总键数
- 将键平均分配，使两个节点尽可能平衡
- 更新父节点中的分隔键

**内部节点借调策略**：
- 类似叶子节点，但需要同时处理键和子节点
- 更新子节点的父指针

### 合并操作

当借调失败时，必须进行合并：

```go
func (t *BPlusTree) mergeNodes(leftNode, rightNode Node, parent *InternalNode, tree *BPlusTree) {
    switch left := leftNode.(type) {
    case *LeafNode:
        right := rightNode.(*LeafNode)
        t.mergeLeafNodes(left, right, parent, tree)
    case *InternalNode:
        right := rightNode.(*InternalNode)
        t.mergeInternalNodes(left, right, parent, tree)
    }
}
```

**叶子节点合并**：
- 将右节点的所有键和记录移动到左节点
- 更新叶子节点链表
- 从父节点中删除分隔键和右子节点指针

**内部节点合并**：
- 将分隔键添加到左节点
- 将右节点的所有键和子节点移动到左节点
- 更新所有移动的子节点的父指针

## 关键实现细节

### 1. 类型安全处理
代码使用Go的类型断言来安全地处理不同类型的节点：
```go
switch node := n.(type) {
case *LeafNode:
    // 处理叶子节点
case *InternalNode:
    // 处理内部节点
}
```

### 2. 递归处理
删除操作可能需要在多个层级上进行再平衡，因此使用递归调用：
```go
if len(parent.keys) < (Order-1)/2 {
    tree.deleteEntry(parent, -1, nil)
}
```

### 3. 边界情况处理
- 根节点特殊处理：如果根节点在删除后没有键了，将其唯一的子节点设为新根
- 空树检查：删除前检查树是否为空

## 复杂度分析

- **时间复杂度**：O(log n)，其中n是树中的键数
- **空间复杂度**：O(1)，除了递归调用栈

## 测试建议

为了验证删除操作的正确性，建议测试以下场景：

1. **简单删除**：删除不引起下溢的键
2. **下溢处理**：删除引起下溢的键，验证借调操作
3. **合并操作**：删除导致必须合并的键
4. **边界情况**：删除根节点、删除最后一个键等
5. **范围查询验证**：删除后验证范围查询的正确性

## 总结

B+树的删除操作是一个复杂的算法，需要仔细处理各种边界情况和再平衡操作。通过借调和合并两种策略，B+树能够在删除操作后保持平衡，确保查询性能的稳定性。

本实现提供了完整的删除操作支持，包括：
- 叶子节点和内部节点的删除
- 自动下溢检测和再平衡
- 借调和合并两种再平衡策略
- 递归处理多层级再平衡
- 完整的边界情况处理
