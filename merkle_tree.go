package main

// ┌──────────────────────────────────────────────────────────────┐
// │  第1次课 · 步骤3：Merkle 树                                    │
// │  文件：merkle_tree.go                                         │
// │  前置：完成 block.go                                           │
// │  验证：go build .                                              │
// │                                                               │
// │  AI Prompt:                                                    │
// │  "用 Go 实现 Merkle 树，要求：                                 │
// │   1. MerkleNode 包含 Left, Right, Data 字段                   │
// │   2. 叶子节点: Data = SHA256(原始数据)                          │
// │   3. 非叶子节点: Data = SHA256(左子哈希 + 右子哈希)              │
// │   4. NewMerkleTree: 从叶子逐层向上合并到根节点                   │
// │   5. 奇数个节点时复制最后一个使其成偶数"                          │
// └──────────────────────────────────────────────────────────────┘

import "crypto/sha256"

// ══ 知识点 ══
// Merkle 树将多笔交易的哈希逐层合并为一个根哈希（Merkle Root）
// 优势：只需根哈希即可验证任意一笔交易是否被篡改（SPV 轻节点验证）
//
//         Root = H(H01 + H23)
//        /                  \
//   H01 = H(H0+H1)     H23 = H(H2+H3)
//    /      \            /      \
//  H0=H(tx0) H1=H(tx1) H2=H(tx2) H3=H(tx3)

// MerkleTree 表示 Merkle 树结构（已提供）
type MerkleTree struct {
	RootNode *MerkleNode
}

// MerkleNode 表示 Merkle 树的节点（已提供）
type MerkleNode struct {
	Left  *MerkleNode
	Right *MerkleNode
	Data  []byte // 存储哈希值
}

// NewMerkleNode 创建 Merkle 树节点（示例代码，已实现）
// 叶子节点：对原始数据 SHA256
// 非叶子节点：拼接左右子节点哈希后再 SHA256
func NewMerkleNode(left, right *MerkleNode, data []byte) *MerkleNode {
	mNode := MerkleNode{}

	if left == nil && right == nil {
		// 叶子节点：对原始数据进行 SHA256 哈希
		hash := sha256.Sum256(data)
		mNode.Data = hash[:]
	} else {
		// 非叶子节点：拼接左右子节点哈希后再哈希
		prevHashes := append(left.Data, right.Data...)
		hash := sha256.Sum256(prevHashes)
		mNode.Data = hash[:]
	}

	mNode.Left = left
	mNode.Right = right

	return &mNode
}

// ──────────────────────────────────────────────────
// TODO-1: 实现 NewMerkleTree 函数
// 功能：根据交易数据列表构建完整的 Merkle 树
// 步骤：
//  1. 如果 data 数量为奇数，复制最后一条使其成为偶数
//  2. 为每条 data 创建叶子节点: NewMerkleNode(nil, nil, datum)
//  3. 循环：每次取相邻两个节点合并为父节点，直到只剩一个根节点
//  4. 返回 &MerkleTree{&nodes[0]}
//
// 提示：每层合并前也要检查奇偶性
// ──────────────────────────────────────────────────
func NewMerkleTree(data [][]byte) *MerkleTree {
	var nodes []MerkleNode

	if len(data) == 0 {
		panic("没有数据可以构建 Merkle 树")
	}

	if len(data)%2 != 0 {
		data = append(data, data[len(data)-1])
	}

	for _, datum := range data {
		node := NewMerkleNode(nil, nil, datum)
		nodes = append(nodes, *node)
	}

	for len(nodes) > 1 {
		if len(nodes)%2 != 0 {
			nodes = append(nodes, nodes[len(nodes)-1])
		}
		var level []MerkleNode
		for j := 0; j < len(nodes); j += 2 {
			node := NewMerkleNode(&nodes[j], &nodes[j+1], nil)
			level = append(level, *node)
		}
		nodes = level
	}

	mTree := MerkleTree{&nodes[0]}
	return &mTree
}
