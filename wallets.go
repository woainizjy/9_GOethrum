package main

// ┌──────────────────────────────────────────────────────────────┐
// │  第2次课 · 步骤3：钱包集合管理                                  │
// │  文件：wallets.go                                             │
// │  前置：完成 wallet.go                                          │
// │  验证：GOethrum.exe createwallet && GOethrum.exe listaddresses │
// │                                                               │
// │  AI Prompt:                                                    │
// │  "用 Go 实现钱包集合管理：                                      │
// │   1. Wallets 结构管理多个钱包，支持 JSON 文件持久化              │
// │   2. CreateWallet: 创建新钱包并添加到集合                       │
// │   3. ImportWallet: 从私钥 hex 导入钱包                         │
// │   4. SaveToFile: 将私钥D值和公钥以hex存入JSON文件               │
// │   5. LoadFromFile: 从JSON恢复密钥对"                           │
// └──────────────────────────────────────────────────────────────┘

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
)

const walletFile = "wallet_%s.dat"

// Wallets 钱包集合（已提供）
type Wallets struct {
	Wallets map[string]*Wallet
}

// serializableWallet 可序列化的钱包（已提供）
type serializableWallet struct {
	PrivKeyD  string `json:"privateKey"` // 私钥 D 值 (hex, 32字节)
	PublicKey string `json:"publicKey"`  // 非压缩公钥 (hex, 65字节)
}

// NewWallets 从文件加载钱包集合（示例代码，已实现）
func NewWallets(nodeID string) (*Wallets, error) {
	wallets := Wallets{}
	wallets.Wallets = make(map[string]*Wallet)
	err := wallets.LoadFromFile(nodeID)
	return &wallets, err
}

// GetAddresses 获取所有钱包地址（已实现）
func (ws *Wallets) GetAddresses() []string {
	var addresses []string
	for address := range ws.Wallets {
		addresses = append(addresses, address)
	}
	return addresses
}

// GetWallet 根据地址获取钱包（已实现）
func (ws Wallets) GetWallet(address string) Wallet {
	addr := strings.ToLower(address)
	for k, v := range ws.Wallets {
		if strings.ToLower(k) == addr {
			return *v
		}
	}
	return Wallet{}
}

// HasWallet 检查是否有指定地址的钱包（已实现）
func (ws Wallets) HasWallet(address string) bool {
	addr := strings.ToLower(address)
	for k := range ws.Wallets {
		if strings.ToLower(k) == addr {
			return true
		}
	}
	return false
}

// LoadFromFile 从文件加载钱包数据（示例代码，已实现）
// 文件格式：JSON，key=地址, value={privateKey, publicKey} (hex)
func (ws *Wallets) LoadFromFile(nodeID string) error {
	walletFileName := fmt.Sprintf(walletFile, nodeID)
	if _, err := os.Stat(walletFileName); os.IsNotExist(err) {
		return err
	}

	fileContent, err := os.ReadFile(walletFileName)
	if err != nil {
		log.Panic(err)
	}

	var rawWallets map[string]serializableWallet
	err = json.Unmarshal(fileContent, &rawWallets)
	if err != nil {
		log.Panic(err)
	}

	for addr, raw := range rawWallets {
		privKeyBytes, _ := hex.DecodeString(raw.PrivKeyD)
		pubKeyBytes, _ := hex.DecodeString(raw.PublicKey)

		privKey := secp256k1.PrivKeyFromBytes(privKeyBytes)
		ecdsaPriv := privKey.ToECDSA()

		ws.Wallets[addr] = &Wallet{
			PrivateKey: *ecdsaPriv,
			PublicKey:  pubKeyBytes,
		}
	}

	return nil
}

// ──────────────────────────────────────────────────
// TODO-1: 实现 CreateWallet 函数
// 功能：创建新钱包并添加到集合
// 步骤：调用 NewWallet() → GetAddress() → 存入 ws.Wallets[address]
// 返回：新钱包地址
// ──────────────────────────────────────────────────
func (ws *Wallets) CreateWallet() string {
	wallet := NewWallet()
	address := wallet.GetAddress()
	ws.Wallets[address] = wallet
	return address
}

// ──────────────────────────────────────────────────
// TODO-2: 实现 ImportWallet 函数
// 功能：从私钥 hex 字符串导入钱包
// 步骤：
//  1. 去掉 "0x" 前缀，hex.DecodeString 得到字节
//  2. secp256k1.PrivKeyFromBytes 恢复私钥
//  3. 获取公钥、构建 Wallet、计算地址
//  4. 存入 ws.Wallets
//
// ──────────────────────────────────────────────────
func (ws *Wallets) ImportWallet(privateKeyHex string) (string, error) {
	keyHex := strings.TrimPrefix(strings.ToLower(privateKeyHex), "0x")
	privKeyBytes, err := hex.DecodeString(keyHex)
	if err != nil {
		return "", fmt.Errorf("私鑰格式错误: %v", err)
	}
	privKey := secp256k1.PrivKeyFromBytes(privKeyBytes)
	ecdsaPriv := privKey.ToECDSA()
	pubKeyBytes := privKey.PubKey().SerializeUncompressed()
	wallet := &Wallet{
		PrivateKey: *ecdsaPriv,
		PublicKey:  pubKeyBytes,
	}
	address := wallet.GetAddress()
	ws.Wallets[address] = wallet
	return address, nil
}

// ──────────────────────────────────────────────────
// TODO-3: 实现 SaveToFile 函数
// 功能：将所有钱包保存到 JSON 文件
// 步骤：
//  1. 遍历 ws.Wallets，将每个钱包的私钥D值和公钥转为 hex
//  2. 注意：D 值需要补零到 32 字节
//  3. json.MarshalIndent 序列化
//  4. os.WriteFile 写入文件
//
// 提示：参考 LoadFromFile 的逆过程
// ──────────────────────────────────────────────────
func (ws Wallets) SaveToFile(nodeID string) {
	rawWallets := make(map[string]serializableWallet)
	for addr, wallet := range ws.Wallets {
		dBytes := wallet.PrivateKey.D.Bytes()
		paddedD := make([]byte, 32)
		copy(paddedD[32-len(dBytes):], dBytes)
		rawWallets[addr] = serializableWallet{
			PrivKeyD:  hex.EncodeToString(paddedD),
			PublicKey: hex.EncodeToString(wallet.PublicKey),
		}
	}
	content, err := json.MarshalIndent(rawWallets, "", "  ")
	if err != nil {
		log.Panic(err)
	}
	walletFileName := fmt.Sprintf(walletFile, nodeID)
	err = os.WriteFile(walletFileName, content, 0644)
	if err != nil {
		log.Panic(err)
	}
}

// ──────────────────────────────────────────────────
// TODO-4: 实现 GetPrivateKeyHex 函数
// 功能：获取私钥的 hex 字符串（"0x" + 64个hex字符）
// 提示：w.PrivateKey.D.Bytes() 获取私钥字节，补零到32字节
// ──────────────────────────────────────────────────
func (w Wallet) GetPrivateKeyHex() string {
	dBytes := w.PrivateKey.D.Bytes()
	padded := make([]byte, 32)
	copy(padded[32-len(dBytes):], dBytes)
	return "0x" + hex.EncodeToString(padded)
}

// 确保导入的包被使用
var _ = new(big.Int)
var _ = json.Marshal
