package main

// ┌──────────────────────────────────────────────────────────────┐
// │  第2次课 · 步骤5：UTXO 集合缓存                                │
// │  文件：utxo_set.go                                            │
// │  前置：完成 transaction.go                                     │
// │  验证：GOethrum.exe reindexutxo && GOethrum.exe getbalance     │
// │                                                               │
// │  AI Prompt:                                                    │
// │  "用 Go + BoltDB 实现 UTXO 集合缓存：                          │
// │   1. Reindex: 清空旧集合，重新扫描区块链构建                     │
// │   2. FindSpendableOutputs: 查找足够金额的输出                   │
// │   3. FindUTXO: 查找某地址的所有 UTXO                           │
// │   4. Update: 新区块挖出后增量更新 UTXO 集合"                    │
// └──────────────────────────────────────────────────────────────┘

import (
	"encoding/hex"
	"log"

	bolt "go.etcd.io/bbolt"
)

// ══ 知识点 ══
// UTXO 集合是区块链全量 UTXO 的缓存，避免每次查余额都遍历整条链
// 存储在独立的 BoltDB Bucket "chainstate" 中
// key = 交易ID, value = 该交易的未花费输出列表

const utxoBucket = "chainstate"

// UTXOSet UTXO 集合（已提供）
type UTXOSet struct {
	Blockchain *Blockchain
}

// Reindex 重建 UTXO 集合（示例代码，已实现）
// 删除旧 Bucket → 调用 FindUTXO 扫描全链 → 写入新 Bucket
func (u UTXOSet) Reindex() {
	db := u.Blockchain.db
	bucketName := []byte(utxoBucket)

	err := db.Update(func(tx *bolt.Tx) error {
		err := tx.DeleteBucket(bucketName)
		if err != nil && err != bolt.ErrBucketNotFound {
			log.Panic(err)
		}

		_, err = tx.CreateBucket(bucketName)
		if err != nil {
			log.Panic(err)
		}

		return nil
	})
	if err != nil {
		log.Panic(err)
	}

	UTXO := u.Blockchain.FindUTXO()

	err = db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketName)

		for txID, outs := range UTXO {
			key, err := hex.DecodeString(txID)
			if err != nil {
				log.Panic(err)
			}

			err = b.Put(key, outs.SerializeOutputs())
			if err != nil {
				log.Panic(err)
			}
		}

		return nil
	})
	if err != nil {
		log.Panic(err)
	}
}

// ──────────────────────────────────────────────────
// TODO-1: 实现 FindSpendableOutputs 函数
// 功能：查找某公钥哈希下，足够 amount 金额的可花费输出
// 步骤：
//  1. db.View 遍历 utxoBucket 中所有条目
//  2. 反序列化每条 value 为 TXOutputs
//  3. 检查每个输出是否属于该公钥哈希 (IsLockedWithKey)
//  4. 累加金额直到 >= amount
//
// 返回：(累计金额, map[txID][]outputIndex)
// ──────────────────────────────────────────────────
func (u UTXOSet) FindSpendableOutputs(pubKeyHash []byte, amount int) (int, map[string][]int) {
	unspentOutputs := make(map[string][]int)
	accumulated := 0
	db := u.Blockchain.db

	err := db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(utxoBucket))
		c := b.Cursor()

		for k, v := c.First(); k != nil; k, v = c.Next() {
			txID := hex.EncodeToString(k)
			outs := DeserializeOutputs(v)

			for outIdx, out := range outs.Outputs {
				if out.IsLockedWithKey(pubKeyHash) && accumulated < amount {
					accumulated += out.Value
					unspentOutputs[txID] = append(unspentOutputs[txID], outIdx)
				}
			}
		}
		return nil
	})
	if err != nil {
		log.Panic(err)
	}
	return accumulated, unspentOutputs
}

// ──────────────────────────────────────────────────
// TODO-2: 实现 FindUTXO 函数
// 功能：查找指定公钥哈希的所有未花费输出（用于查余额）
// 提示：和 FindSpendableOutputs 类似，但不限金额，收集所有匹配输出
// ──────────────────────────────────────────────────
func (u UTXOSet) FindUTXO(pubKeyHash []byte) []TXOutput {
	var UTXOs []TXOutput
	db := u.Blockchain.db

	err := db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(utxoBucket))
		c := b.Cursor()

		for k, v := c.First(); k != nil; k, v = c.Next() {
			outs := DeserializeOutputs(v)
			for _, out := range outs.Outputs {
				if out.IsLockedWithKey(pubKeyHash) {
					UTXOs = append(UTXOs, out)
				}
			}
		}
		return nil
	})
	if err != nil {
		log.Panic(err)
	}
	return UTXOs
}

// ──────────────────────────────────────────────────
// TODO-3: 实现 Update 函数
// 功能：新区块挖出后增量更新 UTXO 集合
// 步骤：
//  1. 遍历新区块的每笔交易
//  2. 非 Coinbase 交易：删除被花费的输出
//  3. 添加该交易的新输出到 UTXO 集
//
// 思考：为什么不每次都 Reindex？Update 比 Reindex 高效在哪里？
// ──────────────────────────────────────────────────
func (u UTXOSet) Update(block *Block) {
	db := u.Blockchain.db

	err := db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(utxoBucket))

		for _, transaction := range block.Transactions {
			if !transaction.IsCoinbase() {
				for _, vin := range transaction.Vin {
					updatedOuts := TXOutputs{}
					outsBytes := b.Get(vin.Txid)
					outs := DeserializeOutputs(outsBytes)

					for outIdx, out := range outs.Outputs {
						if outIdx != vin.Vout {
							updatedOuts.Outputs = append(updatedOuts.Outputs, out)
						}
					}

					if len(updatedOuts.Outputs) == 0 {
						err := b.Delete(vin.Txid)
						if err != nil {
							log.Panic(err)
						}
					} else {
						err := b.Put(vin.Txid, updatedOuts.SerializeOutputs())
						if err != nil {
							log.Panic(err)
						}
					}
				}
			}

			newOutputs := TXOutputs{}
			for _, out := range transaction.Vout {
				newOutputs.Outputs = append(newOutputs.Outputs, out)
			}
			err := b.Put(transaction.ID, newOutputs.SerializeOutputs())
			if err != nil {
				log.Panic(err)
			}
		}
		return nil
	})
	if err != nil {
		log.Panic(err)
	}
}

// CountTransactions 统计 UTXO 集合中的交易数量（已实现）
func (u UTXOSet) CountTransactions() int {
	counter := 0
	db := u.Blockchain.db

	err := db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(utxoBucket))
		c := b.Cursor()

		for k, _ := c.First(); k != nil; k, _ = c.Next() {
			counter++
		}

		return nil
	})
	if err != nil {
		log.Panic(err)
	}

	return counter
}
