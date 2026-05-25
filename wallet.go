package main

// ┌──────────────────────────────────────────────────────────────┐
// │  第2次课 · 步骤2：钱包与密钥对                                  │
// │  文件：wallet.go                                              │
// │  前置：完成 base58.go                                          │
// │  验证：go build . && GOethrum.exe createwallet                 │
// │                                                               │
// │  AI Prompt:                                                    │
// │  "用 Go 和 secp256k1 实现以太坊兼容钱包：                       │
// │   1. 使用 secp256k1 椭圆曲线生成密钥对                          │
// │   2. 地址: 公钥(去04前缀)→Keccak256→取后20字节→0x+hex           │
// │   3. ValidateAddress 验证 0x 地址格式                           │
// │   4. SignData/VerifySignature 实现 ECDSA 签名/验签              │
// │   需要: secp256k1/v4, golang.org/x/crypto/sha3"               │
// └──────────────────────────────────────────────────────────────┘

import (
	"crypto/ecdsa"
	"crypto/rand"
	"encoding/hex"
	"log"
	"math/big"
	"strings"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	"golang.org/x/crypto/sha3"
)

// ══ 知识点 ══
// 以太坊使用 secp256k1 椭圆曲线（和比特币相同）
// 地址生成流程: 私钥 → 公钥(椭圆曲线乘法) → Keccak256 → 取后20字节 → 0x前缀

// Wallet 钱包结构（已提供）
type Wallet struct {
	PrivateKey ecdsa.PrivateKey // secp256k1 私钥
	PublicKey  []byte           // 非压缩公钥 (65字节: 04 + X + Y)
}

// GetAddress 生成以太坊格式地址（示例代码，已实现）
func (w Wallet) GetAddress() string {
	return PubKeyToAddress(w.PublicKey)
}

// PubKeyToAddress 从非压缩公钥计算以太坊地址（示例代码，已实现）
// 流程: 去掉04前缀 → Keccak-256 → 取后20字节 → "0x" + hex
func PubKeyToAddress(pubKey []byte) string {
	key := pubKey
	if len(key) == 65 && key[0] == 0x04 {
		key = key[1:]
	}
	hash := sha3.NewLegacyKeccak256()
	hash.Write(key)
	hashBytes := hash.Sum(nil)
	addressBytes := hashBytes[12:]
	return "0x" + hex.EncodeToString(addressBytes)
}

// AddressToBytes 将 0x 地址字符串转为 20 字节（已实现）
func AddressToBytes(address string) []byte {
	addr := strings.TrimPrefix(strings.ToLower(address), "0x")
	addrBytes, _ := hex.DecodeString(addr)
	return addrBytes
}

// ValidateAddress 验证以太坊地址格式（已实现）
func ValidateAddress(address string) bool {
	if !strings.HasPrefix(address, "0x") && !strings.HasPrefix(address, "0X") {
		return false
	}
	addr := address[2:]
	if len(addr) != 40 {
		return false
	}
	_, err := hex.DecodeString(addr)
	return err == nil
}

// ──────────────────────────────────────────────────
// TODO-1: 实现 newKeyPair 函数
// 功能：生成 secp256k1 ECDSA 密钥对
// 步骤：
//  1. secp256k1.GeneratePrivateKey() 生成私钥
//  2. privKey.ToECDSA() 转为标准 ecdsa 格式
//  3. privKey.PubKey().SerializeUncompressed() 获取65字节公钥
//
// 返回：(ecdsa.PrivateKey, []byte公钥)
// ──────────────────────────────────────────────────
func newKeyPair() (ecdsa.PrivateKey, []byte) {
	privKey, err := secp256k1.GeneratePrivateKey()
	if err != nil {
		log.Panic(err)
	}
	ecdsaPriv := privKey.ToECDSA()
	pubKeyBytes := privKey.PubKey().SerializeUncompressed()
	return *ecdsaPriv, pubKeyBytes
}

// ──────────────────────────────────────────────────
// TODO-2: 实现 NewWallet 函数
// 功能：创建新钱包（调用 newKeyPair 获取密钥对）
// ──────────────────────────────────────────────────
func NewWallet() *Wallet {
	private, public := newKeyPair()
	wallet := Wallet{private, public}
	return &wallet
}

// ──────────────────────────────────────────────────
// TODO-3: 实现 HashPubKey 函数
// 功能：从公钥计算地址字节 (20字节)，用于 UTXO 锁定
// 提示：和 PubKeyToAddress 相同逻辑，但返回 []byte 而非 string
// ──────────────────────────────────────────────────
func HashPubKey(pubKey []byte) []byte {
	key := pubKey
	if len(key) == 65 && key[0] == 0x04 {
		key = key[1:]
	}
	h := sha3.NewLegacyKeccak256()
	h.Write(key)
	hashBytes := h.Sum(nil)
	return hashBytes[12:]
}

// ──────────────────────────────────────────────────
// TODO-4: 实现 SignData 和 VerifySignature 函数
// SignData: ecdsa.Sign(rand.Reader, privKey, data) → r,s → 编码为64字节
// VerifySignature: 从公钥恢复 ecdsa.PublicKey → ecdsa.Verify
// ──────────────────────────────────────────────────
func SignData(privKey *ecdsa.PrivateKey, data []byte) ([]byte, error) {
	r, s, err := ecdsa.Sign(rand.Reader, privKey, data)
	if err != nil {
		return nil, err
	}
	rBytes := r.Bytes()
	sBytes := s.Bytes()
	sig := make([]byte, 64)
	copy(sig[32-len(rBytes):32], rBytes)
	copy(sig[64-len(sBytes):64], sBytes)
	return sig, nil
}

func VerifySignature(pubKey []byte, data []byte, signature []byte) bool {
	if len(signature) != 64 {
		return false
	}
	r := big.NewInt(0).SetBytes(signature[:32])
	s := big.NewInt(0).SetBytes(signature[32:])

	curve := secp256k1.S256()
	var x, y *big.Int
	if len(pubKey) == 65 && pubKey[0] == 0x04 {
		x = new(big.Int).SetBytes(pubKey[1:33])
		y = new(big.Int).SetBytes(pubKey[33:65])
	} else {
		return false
	}
	ecdsaPub := &ecdsa.PublicKey{Curve: curve, X: x, Y: y}
	return ecdsa.Verify(ecdsaPub, data, r, s)
}

// PrivKeyFromBytes 从字节还原 secp256k1 私钥（已实现）
func PrivKeyFromBytes(d []byte) *ecdsa.PrivateKey {
	privKey := secp256k1.PrivKeyFromBytes(d)
	return privKey.ToECDSA()
}

// 确保导入的包被使用
var _ = rand.Reader
var _ = log.Panic
var _ = big.NewInt
