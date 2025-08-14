package bplustree

// Record 是存储在叶子节点中的实际数据记录（键值对）。
type Record struct {
	Key   int
	Value string // 为了简单起见，我们假设值是字符串类型
}
