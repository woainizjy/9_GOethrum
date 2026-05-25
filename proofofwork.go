package main

// ┌──────────────────────────────────────────────────────────────┐
// │  第1次课 · 步骤2：工作量证明（Proof of Work）                   │
// │  文件：proofofwork.go                                       │
// │  前置：完成 block.go                                         │
// │  验证：go build .                                            │
// │                                                               │
// │  AI Prompt:                                                    │
// │  "用 Go 实现工作量证明，要求：                                │
// │   1. ProofOfWork 结构体包含 block 和 target(big.Int)         │
// │   2. target = 1 << (256 - targetBits)，targetBits=16         │
// │   3. prepareData(): 拼接 PrevHash+MerkleRoot+Timestamp+       │
// │      targetBits+Nonce                                         │
// │   4. Run(): 遍历 nonce，SHA256 哈希后与 target 比较             │
// │   5. Validate(): 验证区块的 PoW 是否合法                    │
// │   请解释 big.Int.Lsh 的作用。"                                │
// └──────────────────────────────────────────────────────────────┘

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"math/big"
)

// ══ 知识点 ══
// PoW 要求矿工找到一个 nonce，使得 SHA256(block数据 + nonce) < target
// target 越小 → 难度越大 → 哈希前导零越多
// targetBits=16 意味着哈希的前 16 个二进制位必须为 0，即前 4 个十六进制位为 0

// targetBits 挖矿难度（已提供，可修改观察效果）
// 试试把 16 改成 20，看看挖矿速度有什么变化？
const targetBits = 16

const maxNonce = math.MaxInt64

// ProofOfWork 工作量证明结构体（已提供）
type ProofOfWork struct {
	block  *Block   // 待验证的区块
	target *big.Int // 目标阈值：哈希必须小于此值才算挖矿成功
}

// NewProofOfWork 创建 PoW 实例（示例代码，已实现）
// 核心：target = 1 左移 (256-targetBits) 位
// 比如 targetBits=16 时，target 是一个非常大的数，但前 16 位为 0
// 哈希必须 < target，意味着哈希的前 16 个二进制位必须全为 0
func NewProofOfWork(b *Block) *ProofOfWork {
	target := big.NewInt(1)
	target.Lsh(target, uint(256-targetBits))

	pow := &ProofOfWork{b, target}
	return pow
}

// ──────────────────────────────────────────────────
// TODO-1: 实现 prepareData 函数
// 功能：拼接区块数据用于哈希计算
// 拼接顺序：PrevBlockHash + HashTransactions() + Timestamp + targetBits + nonce
// 提示：使用 bytes.Join 拼接，使用 IntToHex() 将 int64 转为字节
// 注意：HashTransactions() 是 block.go 中的函数，调用方式: HashTransactions(pow.block.Transactions)
// ──────────────────────────────────────────────────
func (pow *ProofOfWork) prepareData(nonce int) []byte {
	data := bytes.Join(
		[][]byte{
			pow.block.PrevBlockHash,
			HashTransactions(pow.block.Transactions),
			IntToHex(pow.block.Timestamp),
			IntToHex(int64(targetBits)),
			IntToHex(int64(nonce)),
		},
		[]byte{},
	)
	return data
}

// ──────────────────────────────────────────────────
// TODO-2: 实现 Run 函数（挖矿核心！）
// 功能：遍历 nonce (0 到 maxNonce)，每次：
//  1. 调用 prepareData(nonce) 拼接数据
//  2. 调用 sha256.Sum256(data) 计算哈希
//  3. 将哈希转为 big.Int，与 pow.target 比较
//  4. 如果 hashInt < target，挖矿成功，break
//  5. 否则 nonce++
//
// 返回：(nonce, hash[:])
// ──────────────────────────────────────────────────
func (pow *ProofOfWork) Run() (int, []byte) {
	var hashInt big.Int
	var hash [32]byte
	nonce := 0

	fmt.Printf("正在挖矿区块 ")
	for nonce < maxNonce {
		data := pow.prepareData(nonce)
		hash = sha256.Sum256(data)
		if nonce%100000 == 0 {
			fmt.Printf("\r正在挖矿: nonce=%d, hash=%x", nonce, hash)
		}
		hashInt.SetBytes(hash[:])
		if hashInt.Cmp(pow.target) == -1 {
			break
		}
		nonce++
	}
	fmt.Printf("\n")
	return nonce, hash[:]
}

// ──────────────────────────────────────────────────
// TODO-3: 实现 Validate 函数
// 功能：验证区块的 PoW 是否合法
// 提示：和 Run 逻辑类似，但只需计算一次（用 block.Nonce）并比较
// 返回：hashInt < target 则为 true
// ──────────────────────────────────────────────────
func (pow *ProofOfWork) Validate() bool {
	var hashInt big.Int
	data := pow.prepareData(pow.block.Nonce)
	hash := sha256.Sum256(data)
	hashInt.SetBytes(hash[:])
	return hashInt.Cmp(pow.target) == -1
}

// 确保导入的包被使用
var _ = bytes.Join
var _ = sha256.Sum256
var _ = fmt.Println
var _ = big.NewInt
