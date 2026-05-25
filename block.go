package main

// ┌──────────────────────────────────────────────────────────────┐
// │  第1次课 · 步骤1：区块结构                                     │
// │  文件：block.go                                               │
// │  前置：无（本文件是项目的第一个文件）                              │
// │  验证：go build .（编译通过即可）                                │
// │                                                               │
// │  AI Prompt:                                                    │
// │  "请用 Go 语言创建区块链的 Block 结构体，要求：                   │
// │   1. 字段：Timestamp, Transactions, PrevBlockHash, Hash,       │
// │      Nonce, Height                                             │
// │   2. NewBlock()：创建新区块并使用 PoW 计算哈希                   │
// │   3. NewGenesisBlock()：创建创世区块                             │
// │   4. Serialize/DeserializeBlock：使用 gob 编解码                │
// │   5. HashTransactions()：使用 Merkle Tree 计算交易根哈希         │
// │   请添加中文注释。"                                              │
// └──────────────────────────────────────────────────────────────┘

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"log"
	"time"
)

// ══ 知识点 ══
// 区块是区块链的基本单元，每个区块通过 PrevBlockHash 链接到前一个区块
// 形成一条不可篡改的链。修改任何一个区块的数据，都会导致后续所有哈希失效。

// Block 区块结构（已提供，不需要修改）
type Block struct {
	Timestamp     int64          // 区块创建的 Unix 时间戳
	Transactions  []*Transaction // 本区块包含的交易列表
	PrevBlockHash []byte         // 前一个区块的哈希（链接作用）
	Hash          []byte         // 当前区块的哈希（由 PoW 计算得出）
	Nonce         int            // 工作量证明找到的随机数
	Height        int            // 区块在链中的高度（创世块=0）
}

// Serialize 序列化区块为字节数组（示例代码，已实现）
// 使用 Go 标准库 encoding/gob 进行编码，用于存储到 BoltDB
func (b *Block) Serialize() []byte {
	var result bytes.Buffer
	encoder := gob.NewEncoder(&result)
	err := encoder.Encode(b)
	if err != nil {
		log.Panic(err)
	}
	return result.Bytes()
}

// ──────────────────────────────────────────────────
// TODO-1: 实现 DeserializeBlock 函数
// 功能：将字节数组反序列化为 Block 对象
// 提示：参考上面 Serialize 的逆过程，使用 gob.NewDecoder
// ──────────────────────────────────────────────────
func DeserializeBlock(d []byte) *Block {
	var block Block
	decoder := gob.NewDecoder(bytes.NewReader(d))
	err := decoder.Decode(&block)
	if err != nil {
		log.Panic(err)
	}
	return &block
}

// ──────────────────────────────────────────────────
// TODO-2: 实现 NewBlock 函数
// 功能：创建一个新区块，并通过 PoW 计算其哈希
// 参数：transactions 交易列表, prevBlockHash 前块哈希, height 区块高度
// 步骤：
//  1. 创建 Block 实例，填充各字段（Timestamp 用 time.Now().Unix()）
//  2. 调用 NewProofOfWork(block) 创建 PoW 实例
//  3. 调用 pow.Run() 获得 nonce 和 hash
//  4. 将 nonce 和 hash 写回 block 并返回
//
// ──────────────────────────────────────────────────
func NewBlock(transactions []*Transaction, prevBlockHash []byte, height int) *Block {
	block := &Block{
		Timestamp:     time.Now().Unix(),
		Transactions:  transactions,
		PrevBlockHash: prevBlockHash,
		Hash:          []byte{},
		Nonce:         0,
		Height:        height,
	}

	pow := NewProofOfWork(block)
	nonce, hash := pow.Run()

	block.Hash = hash
	block.Nonce = nonce

	return block
}

// ──────────────────────────────────────────────────
// TODO-3: 实现 NewGenesisBlock 函数
// 功能：创建创世区块（区块链的第一个区块）
// 提示：prevBlockHash 为空 []byte{}，height 为 0，直接调用 NewBlock
// ──────────────────────────────────────────────────
func NewGenesisBlock(coinbase *Transaction) *Block {
	return NewBlock([]*Transaction{coinbase}, []byte{}, 0)
}

// ──────────────────────────────────────────────────
// TODO-4: 实现 HashTransactions 函数
// 功能：计算区块内所有交易的 Merkle 根哈希
// 步骤：
//  1. 遍历所有交易，调用 tx.Serialize() 得到字节数组列表
//  2. 调用 NewMerkleTree(transactions) 构建 Merkle 树
//  3. 返回 mTree.RootNode.Data
//
// 思考：为什么不直接拼接所有交易再做一次哈希，而要用 Merkle 树？
// ──────────────────────────────────────────────────
func HashTransactions(txs []*Transaction) []byte {
	var transactions [][]byte

	for _, tx := range txs {
		transactions = append(transactions, tx.Serialize())
	}

	mTree := NewMerkleTree(transactions)
	return mTree.RootNode.Data
}

// 确保导入的包被使用（防止编译错误，实现 TODO 后可删除这几行）
var _ = time.Now
var _ = sha256.New
var _ = bytes.NewReader
