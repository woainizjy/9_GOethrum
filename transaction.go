package main

// ┌──────────────────────────────────────────────────────────────┐
// │  第2次课 · 步骤4：交易结构（UTXO 模型）                          │
// │  文件：transaction.go                                         │
// │  前置：完成 wallet.go                                          │
// │  验证：GOethrum.exe send -from A -to B -amount 10 -mine        │
// │                                                               │
// │  AI Prompt:                                                    │
// │  "基于 UTXO 模型实现交易：                                     │
// │   1. TXInput/TXOutput/Transaction 结构体                      │
// │   2. NewCoinbaseTX: 矿工奖励50币                               │
// │   3. NewUTXOTransaction: 普通转账（需 UTXO 集）                │
// │   4. Sign/Verify: ECDSA 签名与验证                             │
// │   请解释 TrimmedCopy 的作用。"                                 │
// └──────────────────────────────────────────────────────────────┘

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"log"
	"strings"
)

// ══ 知识点 ══
// UTXO = Unspent Transaction Output（未花费交易输出）
// 每笔交易消耗之前的 UTXO（输入），并产生新的 UTXO（输出）
// 余额 = 某地址所有未被花费的输出之和

// 挖矿奖励金额（单位: wei, 这里简化为整数）
const subsidy = 50

// Transaction 交易结构
type Transaction struct {
	ID   []byte     // 交易 ID（哈希）
	Vin  []TXInput  // 交易输入列表
	Vout []TXOutput // 交易输出列表
}

// TXInput 交易输入：引用前一笔交易的某个输出
type TXInput struct {
	Txid      []byte // 引用的交易 ID
	Vout      int    // 引用的输出索引
	Signature []byte // secp256k1 ECDSA 签名 (64字节: r+s)
	PubKey    []byte // 发送方公钥 (65字节: 非压缩 secp256k1)
}

// TXOutput 交易输出：锁定一定金额到某个地址
type TXOutput struct {
	Value      int    // 金额
	PubKeyHash []byte // 锁定脚本（以太坊地址字节, 20字节）
}

// TXOutputs 交易输出集合（用于序列化存储）
type TXOutputs struct {
	Outputs []TXOutput
}

// NewCoinbaseTX 创建 coinbase 交易（挖矿奖励，无输入）
func NewCoinbaseTX(to, data string) *Transaction {
	if data == "" {
		randData := make([]byte, 20)
		_, err := rand.Read(randData)
		if err != nil {
			log.Panic(err)
		}
		data = fmt.Sprintf("%x", randData)
	}

	txin := TXInput{[]byte{}, -1, nil, []byte(data)}
	txout := NewTXOutput(subsidy, to)
	tx := Transaction{nil, []TXInput{txin}, []TXOutput{*txout}}
	tx.ID = tx.Hash()

	return &tx
}

// ──────────────────────────────────────────────────
// TODO-1: 实现 NewUTXOTransaction 函数（转账核心！）
// 功能：创建一笔普通转账交易
// 步骤：
//  1. HashPubKey(wallet.PublicKey) 计算发送方地址哈希
//  2. UTXOSet.FindSpendableOutputs(pubKeyHash, amount) 查找可花费输出
//  3. 如果 acc < amount，报错 "余额不足"
//  4. 构建输入列表：遍历 validOutputs，为每个创建 TXInput
//  5. 构建输出列表：给接收方 amount，多余的找零退回发送方
//  6. 创建 Transaction，计算 Hash，SignTransaction 签名
//
// 思考：为什么需要"找零"？如果不找零会怎样？
// ──────────────────────────────────────────────────
func NewUTXOTransaction(wallet *Wallet, to string, amount int, UTXOSet *UTXOSet) *Transaction {
	var inputs []TXInput
	var outputs []TXOutput

	pubKeyHash := HashPubKey(wallet.PublicKey)
	acc, validOutputs := UTXOSet.FindSpendableOutputs(pubKeyHash, amount)

	if acc < amount {
		log.Panic("错误: 余额不足")
	}

	for txid, outs := range validOutputs {
		txID, err := hex.DecodeString(txid)
		if err != nil {
			log.Panic(err)
		}
		for _, out := range outs {
			input := TXInput{txID, out, nil, wallet.PublicKey}
			inputs = append(inputs, input)
		}
	}

	from := wallet.GetAddress()
	outputs = append(outputs, *NewTXOutput(amount, to))
	if acc > amount {
		outputs = append(outputs, *NewTXOutput(acc-amount, from))
	}

	tx := Transaction{nil, inputs, outputs}
	tx.ID = tx.Hash()
	UTXOSet.Blockchain.SignTransaction(&tx, wallet.PrivateKey)

	return &tx
}

// IsCoinbase 判断是否为 coinbase 交易
func (tx Transaction) IsCoinbase() bool {
	return len(tx.Vin) == 1 && len(tx.Vin[0].Txid) == 0 && tx.Vin[0].Vout == -1
}

// Serialize 序列化交易
func (tx Transaction) Serialize() []byte {
	var encoded bytes.Buffer

	enc := gob.NewEncoder(&encoded)
	err := enc.Encode(tx)
	if err != nil {
		log.Panic(err)
	}

	return encoded.Bytes()
}

// Hash 返回交易的哈希值
func (tx *Transaction) Hash() []byte {
	var hash [32]byte

	txCopy := *tx
	txCopy.ID = []byte{}

	hash = sha256.Sum256(txCopy.Serialize())
	return hash[:]
}

// ──────────────────────────────────────────────────
// TODO-2: 实现 Sign 函数
// 功能：使用私钥对交易的每个输入进行签名
// 步骤：
//  1. Coinbase 交易不需要签名，直接 return
//  2. 创建交易的 TrimmedCopy（去掉签名和公钥的副本）
//  3. 对每个输入：设置 PubKey 为前序交易对应输出的 PubKeyHash
//  4. 对 txCopy 做 SHA256 得到待签名数据
//  5. 调用 SignData(&privKey, dataToSign[:]) 签名
//  6. 将签名写入原交易的对应输入
//
// 思考：为什么要用 TrimmedCopy 而不是直接对原交易签名？
// ──────────────────────────────────────────────────
func (tx *Transaction) Sign(privKey ecdsa.PrivateKey, prevTXs map[string]Transaction) {
	if tx.IsCoinbase() {
		return
	}

	txCopy := tx.TrimmedCopy()

	for inID, vin := range txCopy.Vin {
		prevTX := prevTXs[hex.EncodeToString(vin.Txid)]
		txCopy.Vin[inID].PubKey = prevTX.Vout[vin.Vout].PubKeyHash

		dataToSign := fmt.Sprintf("%x", txCopy)
		hash := sha256.Sum256([]byte(dataToSign))

		sig, err := SignData(&privKey, hash[:])
		if err != nil {
			log.Panic(err)
		}
		tx.Vin[inID].Signature = sig
		txCopy.Vin[inID].PubKey = nil
	}
}

// ──────────────────────────────────────────────────
// TODO-3: 实现 Verify 函数
// 功能：验证交易所有输入的签名是否合法
// 提示：和 Sign 逻辑对称，用 VerifySignature 代替 SignData
// ──────────────────────────────────────────────────
func (tx *Transaction) Verify(prevTXs map[string]Transaction) bool {
	if tx.IsCoinbase() {
		return true
	}

	txCopy := tx.TrimmedCopy()

	for inID, vin := range tx.Vin {
		prevTX := prevTXs[hex.EncodeToString(vin.Txid)]
		txCopy.Vin[inID].PubKey = prevTX.Vout[vin.Vout].PubKeyHash

		dataToVerify := fmt.Sprintf("%x", txCopy)
		hash := sha256.Sum256([]byte(dataToVerify))

		if !VerifySignature(vin.PubKey, hash[:], vin.Signature) {
			return false
		}
		txCopy.Vin[inID].PubKey = nil
	}
	return true
}

// TrimmedCopy 创建交易的裁剪副本（用于签名）
func (tx *Transaction) TrimmedCopy() Transaction {
	var inputs []TXInput
	var outputs []TXOutput

	for _, vin := range tx.Vin {
		inputs = append(inputs, TXInput{vin.Txid, vin.Vout, nil, nil})
	}

	for _, vout := range tx.Vout {
		outputs = append(outputs, TXOutput{vout.Value, vout.PubKeyHash})
	}

	txCopy := Transaction{tx.ID, inputs, outputs}
	return txCopy
}

// String 格式化打印交易信息
func (tx Transaction) String() string {
	var lines []string

	lines = append(lines, fmt.Sprintf("--- 交易 %x:", tx.ID))

	for i, input := range tx.Vin {
		lines = append(lines, fmt.Sprintf("     输入 %d:", i))
		lines = append(lines, fmt.Sprintf("       交易ID:  %x", input.Txid))
		lines = append(lines, fmt.Sprintf("       输出索引: %d", input.Vout))
		lines = append(lines, fmt.Sprintf("       签名:    %x", input.Signature))
		lines = append(lines, fmt.Sprintf("       公钥:    %x", input.PubKey))
	}

	for i, output := range tx.Vout {
		lines = append(lines, fmt.Sprintf("     输出 %d:", i))
		lines = append(lines, fmt.Sprintf("       金额:      %d", output.Value))
		lines = append(lines, fmt.Sprintf("       地址:      0x%x", output.PubKeyHash))
	}

	return strings.Join(lines, "\n")
}

// -------- TXOutput 方法 --------

// Lock 用以太坊地址锁定输出
func (out *TXOutput) Lock(address string) {
	// 将 0x 地址转为 20 字节
	out.PubKeyHash = AddressToBytes(address)
}

// IsLockedWithKey 判断输出是否被指定地址字节锁定
func (out *TXOutput) IsLockedWithKey(pubKeyHash []byte) bool {
	return bytes.Equal(out.PubKeyHash, pubKeyHash)
}

// NewTXOutput 创建新的交易输出
func NewTXOutput(value int, address string) *TXOutput {
	txo := &TXOutput{value, nil}
	txo.Lock(address)
	return txo
}

// -------- TXInput 方法 --------

// UsesKey 判断输入是否使用了指定的公钥（Keccak256(pubkey[1:])[12:]）
func (in *TXInput) UsesKey(pubKeyHash []byte) bool {
	lockingHash := HashPubKey(in.PubKey)
	return bytes.Equal(lockingHash, pubKeyHash)
}

// -------- TXOutputs 序列化 --------

// SerializeOutputs 序列化交易输出集合（已实现）
func (outs TXOutputs) SerializeOutputs() []byte {
	var buff bytes.Buffer

	enc := gob.NewEncoder(&buff)
	err := enc.Encode(outs)
	if err != nil {
		log.Panic(err)
	}

	return buff.Bytes()
}

// DeserializeOutputs 反序列化交易输出集合（已实现）
func DeserializeOutputs(data []byte) TXOutputs {
	var outputs TXOutputs

	dec := gob.NewDecoder(bytes.NewReader(data))
	err := dec.Decode(&outputs)
	if err != nil {
		log.Panic(err)
	}

	return outputs
}
