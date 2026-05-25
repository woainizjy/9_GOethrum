package main

// ┌──────────────────────────────────────────────────────────────┐
// │  第1次课 · 步骤4：区块链 + BoltDB 持久化                        │
// │  文件：blockchain.go                                          │
// │  前置：完成 block.go, proofofwork.go, merkle_tree.go           │
// │  验证：go build . && set NODE_ID=3000 && GOethrum.exe          │
// │        createblockchain -address <地址>                        │
// │                                                               │
// │  AI Prompt:                                                    │
// │  "用 Go + BoltDB 实现区块链持久化，要求：                        │
// │   1. Blockchain 结构体包含 tip(最新哈希) 和 db(*bolt.DB)        │
// │   2. CreateBlockchain: 创建创世区块并存入 BoltDB                 │
// │   3. NewBlockchain: 打开已有的区块链数据库                       │
// │   4. MineBlock: 验证交易→获取最新区块→创建新块→写入DB            │
// │   5. Iterator/Next: 从链尾向前遍历所有区块                      │
// │   6. FindUTXO: 查找所有未花费的交易输出                          │
// │   需要: go get go.etcd.io/bbolt@v1.3.8"                       │
// └──────────────────────────────────────────────────────────────┘

import (
	"bytes"
	"crypto/ecdsa"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"

	bolt "go.etcd.io/bbolt"
)

// ══ 知识点 ══
// BoltDB 是一个纯 Go 实现的嵌入式 K/V 数据库
// 区块链数据存储方式：key=区块哈希, value=区块序列化数据
// 特殊 key "l" 指向最新区块的哈希（链尾指针）

const dbFile = "blockchain_%s.db"
const blocksBucket = "blocks"
const genesisCoinbaseData = "GOethrum Genesis Block - 区块链原理与设计实训"

// Blockchain 区块链结构（已提供）
type Blockchain struct {
	tip []byte   // 最新区块的哈希（链尾指针）
	db  *bolt.DB // BoltDB 数据库连接
}

// BlockchainIterator 区块链迭代器（已提供）
type BlockchainIterator struct {
	currentHash []byte
	db          *bolt.DB
}

// CreateBlockchain 创建新的区块链（示例代码，已实现）
// 这是整个项目的起点：创建创世区块 → 存入 BoltDB
// 仔细阅读此函数，理解 BoltDB 的 Bucket/Put/Get 操作
func CreateBlockchain(address, nodeID string) *Blockchain {
	dbFileName := fmt.Sprintf(dbFile, nodeID)
	if dbExists(dbFileName) {
		fmt.Println("区块链已存在，无需重复创建。")
		os.Exit(1)
	}

	var tip []byte

	cbtx := NewCoinbaseTX(address, genesisCoinbaseData)
	genesis := NewGenesisBlock(cbtx)

	db, err := bolt.Open(dbFileName, 0600, nil)
	if err != nil {
		log.Panic(err)
	}

	err = db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucket([]byte(blocksBucket))
		if err != nil {
			log.Panic(err)
		}

		err = b.Put(genesis.Hash, genesis.Serialize())
		if err != nil {
			log.Panic(err)
		}

		err = b.Put([]byte("l"), genesis.Hash)
		if err != nil {
			log.Panic(err)
		}
		tip = genesis.Hash

		return nil
	})
	if err != nil {
		log.Panic(err)
	}

	bc := Blockchain{tip, db}
	return &bc
}

// ──────────────────────────────────────────────────
// TODO-1: 实现 NewBlockchain 函数
// 功能：打开已有的区块链数据库
// 步骤：
//  1. 检查 dbFile 是否存在（用 dbExists）
//  2. bolt.Open 打开数据库
//  3. db.View 读取 key "l" 获得最新区块哈希 tip
//  4. 返回 &Blockchain{tip, db}
//
// 提示：参考 CreateBlockchain，但不需要创建 Bucket
// ──────────────────────────────────────────────────
func NewBlockchain(nodeID string) *Blockchain {
	dbFileName := fmt.Sprintf(dbFile, nodeID)
	if !dbExists(dbFileName) {
		fmt.Println("没有找到区块链，请先运行 createblockchain")
		os.Exit(1)
	}

	var tip []byte
	db, err := bolt.Open(dbFileName, 0600, nil)
	if err != nil {
		log.Panic(err)
	}

	err = db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		tip = b.Get([]byte("l"))
		return nil
	})
	if err != nil {
		log.Panic(err)
	}

	bc := Blockchain{tip, db}
	return &bc
}

// ──────────────────────────────────────────────────
// TODO-2: 实现 MineBlock 函数
// 功能：挖出一个新区块并存入数据库
// 步骤：
//  1. 验证所有交易签名 (bc.VerifyTransaction)
//  2. db.View 读取最新区块的哈希和高度
//  3. 调用 NewBlock 创建新区块（高度+1）
//  4. db.Update 将新区块写入 DB，并更新 key "l" 指向新区块
//  5. 更新 bc.tip 并返回 newBlock
//
// ──────────────────────────────────────────────────
func (bc *Blockchain) MineBlock(transactions []*Transaction) *Block {
	var lastHash []byte
	var lastHeight int

	for _, tx := range transactions {
		if !bc.VerifyTransaction(tx) {
			log.Panic("错误: 交易签名验证失败")
		}
	}

	err := bc.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		lastHash = b.Get([]byte("l"))
		lastBlockData := b.Get(lastHash)
		lastBlock := DeserializeBlock(lastBlockData)
		lastHeight = lastBlock.Height
		return nil
	})
	if err != nil {
		log.Panic(err)
	}

	newBlock := NewBlock(transactions, lastHash, lastHeight+1)

	err = bc.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		err := b.Put(newBlock.Hash, newBlock.Serialize())
		if err != nil {
			log.Panic(err)
		}
		err = b.Put([]byte("l"), newBlock.Hash)
		if err != nil {
			log.Panic(err)
		}
		bc.tip = newBlock.Hash
		return nil
	})
	if err != nil {
		log.Panic(err)
	}

	return newBlock
}

// ──────────────────────────────────────────────────
// TODO-3: 实现 FindUTXO 函数（第2次课需要）
// 功能：遍历整条链，找出所有未花费的交易输出
// 算法：
//  1. 从最新区块向前遍历（用 Iterator）
//  2. 对每笔交易：检查输出是否已被花费
//  3. 已花费 = 某个后续交易的输入引用了此输出
//  4. 返回 map[txID]TXOutputs
//
// 这是 UTXO 模型的核心！理解后才能实现转账
// ──────────────────────────────────────────────────
func (bc *Blockchain) FindUTXO() map[string]TXOutputs {
	UTXO := make(map[string]TXOutputs)
	spentTXOs := make(map[string][]int)

	bci := bc.Iterator()
	for {
		block := bci.Next()

		for _, tx := range block.Transactions {
			txID := hex.EncodeToString(tx.ID)

		Outputs:
			for outIdx, out := range tx.Vout {
				if spentTXOs[txID] != nil {
					for _, spentOutIdx := range spentTXOs[txID] {
						if spentOutIdx == outIdx {
							continue Outputs
						}
					}
				}
				outs := UTXO[txID]
				outs.Outputs = append(outs.Outputs, out)
				UTXO[txID] = outs
			}

			if !tx.IsCoinbase() {
				for _, in := range tx.Vin {
					inTxID := hex.EncodeToString(in.Txid)
					spentTXOs[inTxID] = append(spentTXOs[inTxID], in.Vout)
				}
			}
		}

		if len(block.PrevBlockHash) == 0 {
			break
		}
	}
	return UTXO
}

// ──────────────────────────────────────────────────
// TODO-4: 实现 FindTransaction 函数（第2次课需要）
// 功能：根据交易 ID 遍历链查找交易
// ──────────────────────────────────────────────────
func (bc *Blockchain) FindTransaction(ID []byte) (Transaction, error) {
	bci := bc.Iterator()
	for {
		block := bci.Next()
		for _, tx := range block.Transactions {
			if bytes.Equal(tx.ID, ID) {
				return *tx, nil
			}
		}
		if len(block.PrevBlockHash) == 0 {
			break
		}
	}
	return Transaction{}, errors.New("未找到交易")
}

// ──────────────────────────────────────────────────
// TODO-5: 实现 SignTransaction 和 VerifyTransaction（第2次课需要）
// SignTransaction: 收集前序交易 → 调用 tx.Sign()
// VerifyTransaction: Coinbase 直接返回 true，否则收集前序交易 → tx.Verify()
// ──────────────────────────────────────────────────
func (bc *Blockchain) SignTransaction(tx *Transaction, privKey ecdsa.PrivateKey) {
	prevTXs := make(map[string]Transaction)
	for _, vin := range tx.Vin {
		prevTX, err := bc.FindTransaction(vin.Txid)
		if err != nil {
			log.Panic(err)
		}
		prevTXs[hex.EncodeToString(prevTX.ID)] = prevTX
	}
	tx.Sign(privKey, prevTXs)
}

func (bc *Blockchain) VerifyTransaction(tx *Transaction) bool {
	if tx.IsCoinbase() {
		return true
	}
	prevTXs := make(map[string]Transaction)
	for _, vin := range tx.Vin {
		prevTX, err := bc.FindTransaction(vin.Txid)
		if err != nil {
			log.Panic(err)
		}
		prevTXs[hex.EncodeToString(prevTX.ID)] = prevTX
	}
	return tx.Verify(prevTXs)
}

// ──────────────────────────────────────────────────
// TODO-6: 实现以下辅助函数（第3次课 P2P 网络需要）
// GetBestHeight: 获取最新区块高度
// GetBlock: 根据哈希获取区块
// GetBlockHashes: 获取所有区块哈希列表
// AddBlock: 将接收到的区块添加到链（用于节点同步）
// ──────────────────────────────────────────────────
func (bc *Blockchain) GetBestHeight() int {
	var lastBlock Block
	err := bc.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		lastHash := b.Get([]byte("l"))
		blockData := b.Get(lastHash)
		lastBlock = *DeserializeBlock(blockData)
		return nil
	})
	if err != nil {
		log.Panic(err)
	}
	return lastBlock.Height
}

func (bc *Blockchain) GetBlock(blockHash []byte) (Block, error) {
	var block Block
	var found bool
	err := bc.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		blockData := b.Get(blockHash)
		if blockData != nil {
			block = *DeserializeBlock(blockData)
			found = true
		}
		return nil
	})
	if err != nil {
		return block, err
	}
	if !found {
		return block, errors.New("未找到区块")
	}
	return block, nil
}

func (bc *Blockchain) GetBlockHashes() [][]byte {
	var blocks [][]byte
	bci := bc.Iterator()
	for {
		block := bci.Next()
		blocks = append(blocks, block.Hash)
		if len(block.PrevBlockHash) == 0 {
			break
		}
	}
	return blocks
}

func (bc *Blockchain) AddBlock(block *Block) {
	err := bc.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		if b.Get(block.Hash) != nil {
			return nil
		}
		blockData := block.Serialize()
		err := b.Put(block.Hash, blockData)
		if err != nil {
			log.Panic(err)
		}
		lastHash := b.Get([]byte("l"))
		lastBlockData := b.Get(lastHash)
		lastBlock := DeserializeBlock(lastBlockData)
		if block.Height > lastBlock.Height {
			err = b.Put([]byte("l"), block.Hash)
			if err != nil {
				log.Panic(err)
			}
			bc.tip = block.Hash
		}
		return nil
	})
	if err != nil {
		log.Panic(err)
	}
}

// Iterator 创建区块链迭代器（示例代码，已实现）
func (bc *Blockchain) Iterator() *BlockchainIterator {
	bci := &BlockchainIterator{bc.tip, bc.db}
	return bci
}

// Next 迭代器：返回当前区块并向前移动（示例代码，已实现）
func (i *BlockchainIterator) Next() *Block {
	var block *Block

	err := i.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		encodedBlock := b.Get(i.currentHash)
		block = DeserializeBlock(encodedBlock)
		return nil
	})
	if err != nil {
		log.Panic(err)
	}

	i.currentHash = block.PrevBlockHash
	return block
}

// CloseDB 关闭数据库连接（已实现）
func (bc *Blockchain) CloseDB() {
	bc.db.Close()
}

func dbExists(dbFile string) bool {
	if _, err := os.Stat(dbFile); os.IsNotExist(err) {
		return false
	}
	return true
}

// 确保导入的包被使用
var _ = bytes.Equal
var _ = hex.EncodeToString
var _ = errors.New
