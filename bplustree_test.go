package bplustree

import (
	"fmt"
	"testing"
	"time"
)

// TestBasicOperations 测试基本操作
func TestBasicOperations(t *testing.T) {
	t.Log("=== B+树基本操作测试 ===")

	tree := NewBPlusTree()

	// 测试插入
	t.Log("测试插入操作...")
	testData := []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	for _, key := range testData {
		tree.Insert(key, fmt.Sprintf("值%d", key))
	}

	// 测试查找
	t.Log("测试查找操作...")
	for _, key := range testData {
		if record, found := tree.Lookup(key); !found {
			t.Errorf("键 %d 未找到", key)
		} else if record.Value != fmt.Sprintf("值%d", key) {
			t.Errorf("键 %d 的值不匹配，期望 %s，实际 %s", key, fmt.Sprintf("值%d", key), record.Value)
		}
	}

	// 测试范围查询
	t.Log("测试范围查询...")
	results := tree.RangeScan(25, 75)
	expectedCount := 5 // 30, 40, 50, 60, 70 (包含边界)
	if len(results) != expectedCount {
		t.Errorf("范围查询结果数量错误，期望 %d，实际 %d", expectedCount, len(results))
	}

	t.Log("✓ 基本操作测试通过")
}

// TestDeleteOperations 测试删除操作
func TestDeleteOperations(t *testing.T) {
	t.Log("=== B+树删除操作测试 ===")

	tree := NewBPlusTree()

	// 插入测试数据
	testData := []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	for _, key := range testData {
		tree.Insert(key, fmt.Sprintf("值%d", key))
	}

	// 测试删除
	t.Log("测试删除操作...")
	keysToDelete := []int{20, 40, 60, 80, 100}
	for _, key := range keysToDelete {
		tree.Delete(key)
		if _, found := tree.Lookup(key); found {
			t.Errorf("键 %d 删除失败", key)
		}
	}

	// 验证其他键仍然存在
	remainingKeys := []int{10, 30, 50, 70, 90}
	for _, key := range remainingKeys {
		if _, found := tree.Lookup(key); !found {
			t.Errorf("键 %d 意外丢失", key)
		}
	}

	// 测试删除所有键
	t.Log("测试删除所有键...")
	for _, key := range remainingKeys {
		tree.Delete(key)
	}

	if tree.root != nil {
		t.Error("删除所有键后树应该为空")
	}

	t.Log("✓ 删除操作测试通过")
}

// TestRebalancing 测试再平衡
func TestRebalancing(t *testing.T) {
	t.Log("=== B+树再平衡测试 ===")

	tree := NewBPlusTree()

	// 插入足够多的数据以触发再平衡
	for i := 1; i <= 20; i++ {
		tree.Insert(i, fmt.Sprintf("值%d", i))
	}

	// 删除一些键以触发借调和合并
	t.Log("测试借调操作...")
	tree.Delete(5)
	tree.Delete(15)

	if _, found := tree.Lookup(5); found {
		t.Error("键 5 应该已被删除")
	}
	if _, found := tree.Lookup(15); found {
		t.Error("键 15 应该已被删除")
	}

	// 验证其他键仍然存在
	for i := 1; i <= 20; i++ {
		if i != 5 && i != 15 {
			if _, found := tree.Lookup(i); !found {
				t.Errorf("键 %d 意外丢失", i)
			}
		}
	}

	t.Log("✓ 再平衡测试通过")
}

// TestEdgeCases 测试边界情况
func TestEdgeCases(t *testing.T) {
	t.Log("=== B+树边界情况测试 ===")

	// 测试空树
	tree := NewBPlusTree()
	tree.Delete(1) // 应该不会panic
	if tree.root != nil {
		t.Error("空树删除后应该仍然为空")
	}

	// 测试单节点
	tree.Insert(1, "one")
	tree.Delete(1)
	if tree.root != nil {
		t.Error("删除单节点后树应该为空")
	}

	// 测试删除不存在的键
	tree.Insert(1, "one")
	tree.Insert(3, "three")
	tree.Delete(2) // 删除不存在的键
	if _, found := tree.Lookup(1); !found {
		t.Error("删除不存在的键不应该影响现有数据")
	}
	if _, found := tree.Lookup(3); !found {
		t.Error("删除不存在的键不应该影响现有数据")
	}

	t.Log("✓ 边界情况测试通过")
}

// TestPerformance 测试性能
func TestPerformance(t *testing.T) {
	t.Log("=== B+树性能测试 ===")

	tree := NewBPlusTree()

	// 插入性能测试
	start := time.Now()
	for i := 1; i <= 1000; i++ {
		tree.Insert(i, fmt.Sprintf("值%d", i))
	}
	insertTime := time.Since(start)

	// 查找性能测试
	start = time.Now()
	for i := 1; i <= 1000; i++ {
		tree.Lookup(i)
	}
	findTime := time.Since(start)

	// 删除性能测试
	start = time.Now()
	for i := 1; i <= 1000; i++ {
		tree.Delete(i)
	}
	deleteTime := time.Since(start)

	t.Logf("插入 1000 个键耗时: %v", insertTime)
	t.Logf("查找 1000 个键耗时: %v", findTime)
	t.Logf("删除 1000 个键耗时: %v", deleteTime)
	t.Logf("平均每次操作耗时: %v", (insertTime+findTime+deleteTime)/3000)

	if tree.root != nil {
		t.Error("删除所有键后树应该为空")
	}

	t.Log("✓ 性能测试通过")
}

// TestLargeDataset 测试大数据集
func TestLargeDataset(t *testing.T) {
	t.Log("=== B+树大数据集测试 ===")

	tree := NewBPlusTree()

	// 插入大量数据
	t.Log("插入 10000 个键值对...")
	for i := 1; i <= 10000; i++ {
		tree.Insert(i, fmt.Sprintf("值%d", i))
	}

	// 随机删除一些键
	t.Log("随机删除 1000 个键...")
	for i := 1; i <= 1000; i++ {
		tree.Delete(i * 10)
	}

	// 验证删除的键不存在
	for i := 1; i <= 1000; i++ {
		if _, found := tree.Lookup(i * 10); found {
			t.Errorf("键 %d 应该已被删除", i*10)
		}
	}

	// 验证其他键仍然存在
	for i := 1; i <= 10000; i++ {
		if i%10 != 0 { // 不是10的倍数
			if _, found := tree.Lookup(i); !found {
				t.Errorf("键 %d 意外丢失", i)
			}
		}
	}

	t.Log("✓ 大数据集测试通过")
}
