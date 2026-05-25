package main

// ┌──────────────────────────────────────────────────────────────┐
// │  第4次课 · 步骤1：Web 服务器与 REST API                         │
// │  文件：server.go                                              │
// │  前置：第1~3次课全部完成                                        │
// │  验证：浏览器打开 http://localhost:8080                         │
// │                                                               │
// │  AI Prompt:                                                    │
// │  "用 Go net/http 实现区块链 Web 服务器：                        │
// │   1. 静态文件服务 http.FileServer('web')                       │
// │   2. /api/chain: 返回链信息(高度、UTXO数、矿工状态)             │
// │   3. /api/blocks: 返回所有区块详情(JSON)                        │
// │   4. /api/balance?address=xx: 查询余额                         │
// │   5. /api/send: POST 转账                                      │
// │   6. /api/miner/start|stop|status: 矿工控制                    │
// │   7. /api/wallets, /api/createwallet, /api/import"             │
// └──────────────────────────────────────────────────────────────┘

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"
)

// ----- API 数据结构（已提供）-----

type BlockInfo struct {
	Height        int      `json:"height"`
	Hash          string   `json:"hash"`
	PrevBlockHash string   `json:"prevBlockHash"`
	Timestamp     int64    `json:"timestamp"`
	TimeStr       string   `json:"timeStr"`
	Nonce         int      `json:"nonce"`
	TxCount       int      `json:"txCount"`
	Transactions  []TxInfo `json:"transactions"`
}

type TxInfo struct {
	ID      string       `json:"id"`
	Inputs  []InputInfo  `json:"inputs"`
	Outputs []OutputInfo `json:"outputs"`
}

type InputInfo struct {
	Txid   string `json:"txid"`
	Vout   int    `json:"vout"`
	PubKey string `json:"pubKey"`
}

type OutputInfo struct {
	Value      int    `json:"value"`
	PubKeyHash string `json:"pubKeyHash"`
}

type BalanceInfo struct {
	Address string `json:"address"`
	Balance int    `json:"balance"`
}

type ChainInfo struct {
	Height      int    `json:"height"`
	TipHash     string `json:"tipHash"`
	BlockCount  int    `json:"blockCount"`
	UTXOCount   int    `json:"utxoCount"`
	MinerActive bool   `json:"minerActive"`
}

type SendRequest struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Amount int    `json:"amount"`
}

type MinerRequest struct {
	Address string `json:"address"`
}

// ──────────────────────────────────────────────────
// TODO-1: 实现 StartWebServer 函数
// 功能：启动 Web 区块浏览器（端口 8080）
// 步骤：
//  1. http.FileServer(http.Dir("web")) 托管静态文件
//  2. 注册 API 路由：/api/chain, /api/blocks, /api/balance,
//     /api/send, /api/miner/start|stop|status, /api/mine,
//     /api/wallets, /api/import, /api/createwallet
//  3. http.ListenAndServe(":8080", nil)
//
// ──────────────────────────────────────────────────
func StartWebServer(nodeID string) {
	fs := http.FileServer(http.Dir("web"))
	http.Handle("/", fs)

	http.HandleFunc("/api/chain", func(w http.ResponseWriter, r *http.Request) {
		handleChainInfo(w, r, nodeID)
	})
	http.HandleFunc("/api/blocks", func(w http.ResponseWriter, r *http.Request) {
		handleAPIBlocks(w, r, nodeID)
	})
	http.HandleFunc("/api/balance", func(w http.ResponseWriter, r *http.Request) {
		handleAPIBalance(w, r, nodeID)
	})
	http.HandleFunc("/api/send", func(w http.ResponseWriter, r *http.Request) {
		handleSend(w, r, nodeID)
	})
	http.HandleFunc("/api/miner/start", func(w http.ResponseWriter, r *http.Request) {
		handleMinerStart(w, r, nodeID)
	})
	http.HandleFunc("/api/miner/stop", func(w http.ResponseWriter, r *http.Request) {
		handleMinerStop(w, r)
	})
	http.HandleFunc("/api/miner/status", func(w http.ResponseWriter, r *http.Request) {
		handleMinerStatus(w, r)
	})
	http.HandleFunc("/api/mine", func(w http.ResponseWriter, r *http.Request) {
		handleMineSingle(w, r, nodeID)
	})
	http.HandleFunc("/api/wallets", func(w http.ResponseWriter, r *http.Request) {
		handleWallets(w, r, nodeID)
	})
	http.HandleFunc("/api/import", func(w http.ResponseWriter, r *http.Request) {
		handleImportWallet(w, r, nodeID)
	})
	http.HandleFunc("/api/createwallet", func(w http.ResponseWriter, r *http.Request) {
		handleCreateWallet(w, r, nodeID)
	})

	fmt.Printf("Web 服务器已启动: http://localhost:8080\n")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// handleChainInfo 返回链信息（示例代码，已实现）
func handleChainInfo(w http.ResponseWriter, r *http.Request, nodeID string) {
	bc := NewBlockchain(nodeID)
	defer bc.CloseDB()

	UTXOSet := UTXOSet{bc}
	status := globalMiner.GetStatus()

	info := ChainInfo{
		Height:      bc.GetBestHeight(),
		TipHash:     fmt.Sprintf("%x", bc.tip),
		BlockCount:  bc.GetBestHeight() + 1,
		UTXOCount:   UTXOSet.CountTransactions(),
		MinerActive: status.Mining,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}

// ──────────────────────────────────────────────────
// TODO-2: 实现 handleAPIBlocks 函数
// 功能：返回所有区块信息（JSON 数组）
// 步骤：遍历链 → 构建 BlockInfo 列表 → JSON 输出
// ──────────────────────────────────────────────────
func handleAPIBlocks(w http.ResponseWriter, r *http.Request, nodeID string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	bc := NewBlockchain(nodeID)
	defer bc.CloseDB()

	var blocks []BlockInfo
	bci := bc.Iterator()
	for {
		blk := bci.Next()
		var txInfos []TxInfo
		for _, tx := range blk.Transactions {
			var inputs []InputInfo
			var outputs []OutputInfo
			for _, in := range tx.Vin {
				inputs = append(inputs, InputInfo{
					Txid:   hex.EncodeToString(in.Txid),
					Vout:   in.Vout,
					PubKey: hex.EncodeToString(in.PubKey),
				})
			}
			for _, out := range tx.Vout {
				outputs = append(outputs, OutputInfo{
					Value:      out.Value,
					PubKeyHash: hex.EncodeToString(out.PubKeyHash),
				})
			}
			txInfos = append(txInfos, TxInfo{
				ID:      hex.EncodeToString(tx.ID),
				Inputs:  inputs,
				Outputs: outputs,
			})
		}
		blocks = append(blocks, BlockInfo{
			Height:        blk.Height,
			Hash:          hex.EncodeToString(blk.Hash),
			PrevBlockHash: hex.EncodeToString(blk.PrevBlockHash),
			Timestamp:     blk.Timestamp,
			TimeStr:       time.Unix(blk.Timestamp, 0).Format("2006-01-02 15:04:05"),
			Nonce:         blk.Nonce,
			TxCount:       len(blk.Transactions),
			Transactions:  txInfos,
		})
		if len(blk.PrevBlockHash) == 0 {
			break
		}
	}
	json.NewEncoder(w).Encode(blocks)
}

// ──────────────────────────────────────────────────
// TODO-3: 实现 handleAPIBalance 函数
// 功能：查询指定地址余额
// ──────────────────────────────────────────────────
func handleAPIBalance(w http.ResponseWriter, r *http.Request, nodeID string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	address := r.URL.Query().Get("address")
	if !ValidateAddress(address) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "地址无效"})
		return
	}

	bc := NewBlockchain(nodeID)
	defer bc.CloseDB()
	UTXOSet := UTXOSet{bc}

	balance := 0
	UTXOs := UTXOSet.FindUTXO(AddressToBytes(address))
	for _, out := range UTXOs {
		balance += out.Value
	}
	json.NewEncoder(w).Encode(BalanceInfo{Address: address, Balance: balance})
}

// ──────────────────────────────────────────────────
// TODO-4: 实现 handleSend 函数
// 功能：POST 转账（from, to, amount）
// ──────────────────────────────────────────────────
func handleSend(w http.ResponseWriter, r *http.Request, nodeID string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}

	var req SendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "请求格式错误"})
		return
	}

	if !ValidateAddress(req.From) || !ValidateAddress(req.To) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "地址无效"})
		return
	}

	wallets, _ := NewWallets(nodeID)
	wallet := wallets.GetWallet(req.From)
	if wallet.PublicKey == nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "未找到发送方錢包"})
		return
	}

	bc := NewBlockchain(nodeID)
	defer bc.CloseDB()
	UTXOSet := UTXOSet{bc}

	tx := NewUTXOTransaction(&wallet, req.To, req.Amount, &UTXOSet)
	cbTx := NewCoinbaseTX(req.From, "")
	newBlock := bc.MineBlock([]*Transaction{cbTx, tx})
	UTXOSet.Update(newBlock)

	json.NewEncoder(w).Encode(map[string]string{
		"status": "success",
		"txHash": hex.EncodeToString(tx.ID),
	})
}

// ──────────────────────────────────────────────────
// TODO-5: 实现矿工控制 API
// handleMinerStart: 调用 globalMiner.StartMining
// handleMinerStop: 调用 globalMiner.StopMining
// handleMinerStatus: 返回 globalMiner.GetStatus()
// handleMineSingle: 单次挖矿（兼容 CLI）
// ──────────────────────────────────────────────────
func handleMinerStart(w http.ResponseWriter, r *http.Request, nodeID string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	var req MinerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "请求格式错误"})
		return
	}

	if err := globalMiner.StartMining(req.Address, nodeID); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"status": "started", "address": req.Address})
}

func handleMinerStop(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	globalMiner.StopMining()
	json.NewEncoder(w).Encode(map[string]string{"status": "stopped"})
}

func handleMinerStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	status := globalMiner.GetStatus()
	json.NewEncoder(w).Encode(status)
}

func handleMineSingle(w http.ResponseWriter, r *http.Request, nodeID string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	var req MinerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || !ValidateAddress(req.Address) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "地址无效"})
		return
	}

	bc := NewBlockchain(nodeID)
	defer bc.CloseDB()
	UTXOSet := UTXOSet{bc}

	cbTx := NewCoinbaseTX(req.Address, "")
	newBlock := bc.MineBlock([]*Transaction{cbTx})
	UTXOSet.Update(newBlock)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"height": newBlock.Height,
		"hash":   hex.EncodeToString(newBlock.Hash),
	})
}

// ──────────────────────────────────────────────────
// TODO-6: 实现钱包管理 API
// handleWallets: 返回钱包地址列表
// handleImportWallet: 导入私钥
// handleCreateWallet: 创建新钱包
// ──────────────────────────────────────────────────
func handleWallets(w http.ResponseWriter, r *http.Request, nodeID string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	wallets, _ := NewWallets(nodeID)
	addresses := wallets.GetAddresses()
	if addresses == nil {
		addresses = []string{}
	}
	json.NewEncoder(w).Encode(addresses)
}

func handleImportWallet(w http.ResponseWriter, r *http.Request, nodeID string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}

	var req struct {
		PrivateKey string `json:"privateKey"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "请求格式错误"})
		return
	}
	wallets, _ := NewWallets(nodeID)
	address, err := wallets.ImportWallet(req.PrivateKey)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	wallets.SaveToFile(nodeID)
	json.NewEncoder(w).Encode(map[string]string{"address": address})
}

func handleCreateWallet(w http.ResponseWriter, r *http.Request, nodeID string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	wallets, _ := NewWallets(nodeID)
	address := wallets.CreateWallet()
	wallet := wallets.GetWallet(address)
	wallets.SaveToFile(nodeID)

	json.NewEncoder(w).Encode(map[string]string{
		"address":    address,
		"privateKey": wallet.GetPrivateKeyHex(),
	})
}

// 确保导入的包被使用
var _ = hex.EncodeToString
var _ = time.Now
var _ = strconv.Itoa
var _ = log.Fatal
