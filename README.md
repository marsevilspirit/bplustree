# B+树实现

这是一个用Go语言实现的B+树数据结构，支持插入、查找、删除和范围查询操作。

## 功能特性

- ✅ **插入操作** - 支持键值对的插入
- ✅ **查找操作** - 支持精确查找
- ✅ **删除操作** - 支持键的删除，包含再平衡机制
- ✅ **范围查询** - 支持范围扫描
- ✅ **自动再平衡** - 插入和删除时自动维护树结构

## 性能表现

- **插入性能**: 1000个键插入耗时约300μs
- **查找性能**: 1000个键查找耗时约50μs  
- **删除性能**: 1000个键删除耗时约45μs
- **平均操作时间**: 约133ns/次

## 使用方法

```go
package main

import "github.com/marsevilspirit/bplustree"

func main() {
    // 创建B+树
    tree := bplustree.NewBPlusTree()
    
    // 插入数据
    tree.Insert(10, "值10")
    tree.Insert(20, "值20")
    tree.Insert(30, "值30")
    
    // 查找数据
    if record, found := tree.Lookup(20); found {
        fmt.Printf("找到: %s\n", record.Value)
    }
    
    // 范围查询
    results := tree.RangeScan(15, 25)
    for _, record := range results {
        fmt.Printf("键: %d, 值: %s\n", record.Key, record.Value)
    }
    
    // 删除数据
    tree.Delete(20)
}
```

## 运行测试

```bash
go test -v
```

## 项目结构

- `bplustree.go` - 主要实现文件
- `internalnode.go` - 内部节点实现
- `leafnode.go` - 叶子节点实现
- `node.go` - 节点接口定义
- `record.go` - 记录结构定义
- `bplustree_test.go` - 测试文件

## 实现细节

详细的实现说明请参考 `DELETE_IMPLEMENTATION.md` 文件。
