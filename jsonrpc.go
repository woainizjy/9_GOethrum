package main

// ┌──────────────────────────────────────────────────────────────┐
// │  第3次课 · 步骤2：JSON-RPC 服务（以太坊兼容）                    │
// │  文件：jsonrpc.go                                             │
// │  前置：完成 network.go                                         │
// │  验证：curl -X POST http://localhost:8545 -d                   │
// │        '{"jsonrpc":"2.0","method":"eth_blockNumber","id":1}'   │
// │                                                               │
// │  AI Prompt:                                                    │
// │  "用 Go 实现以太坊兼容的 JSON-RPC 2.0 服务：                    │
// │   1. 端口 8545，支持 CORS（Chrome 扩展跨域）                    │
// │   2. 实现 eth_blockNumber, eth_accounts, eth_getBalance       │
// │   3. 实现 eth_sendTransaction 转账                             │
// │   4. 实现 personal_importRawKey, personal_newAccount           │
// │   5. handleGetBlockByNumber 返回区块详情"                      │
// └──────────────────────────────────────────────────────────────┘

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// ══ 知识点 ══
// JSON-RPC 2.0 是以太坊节点的标准 API 协议
// MetaMask/钱包插件通过此协议与节点通信
// 我们实现一个子集，让 Chrome 钱包可以连接 GOethrum 节点

// JSON-RPC 请求和响应结构（已提供）
type JSONRPCRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
	ID      interface{}   `json:"id"`
}

type JSONRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	Result  interface{} `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
	ID      interface{} `json:"id"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// StartJSONRPC 启动 JSON-RPC 服务（示例代码，已实现）
// 解析请求 → 分发到 handleRPCMethod → 返回响应
func StartJSONRPC(nodeID string) {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Content-Type", "application/json")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		var req JSONRPCRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			json.NewEncoder(w).Encode(JSONRPCResponse{
				JSONRPC: "2.0",
				Error:   &RPCError{Code: -32700, Message: "Parse error"},
				ID:      nil,
			})
			return
		}

		result, rpcErr := handleRPCMethod(req, nodeID)
		resp := JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
		}
		if rpcErr != nil {
			resp.Error = rpcErr
		} else {
			resp.Result = result
		}

		json.NewEncoder(w).Encode(resp)
	})

	port := "8545"
	fmt.Printf("JSON-RPC 端点已启动: http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

// rpcGetAccounts 返回所有本地钱包地址（示例代码，已实现）
func rpcGetAccounts(nodeID string) (interface{}, *RPCError) {
	wallets, _ := NewWallets(nodeID)
	addresses := wallets.GetAddresses()
	if addresses == nil {
		addresses = []string{}
	}
	return addresses, nil
}

// ──────────────────────────────────────────────────
// TODO-1: 实现 handleRPCMethod 函数（RPC 方法路由）
// 功能：根据 req.Method 分发到对应处理函数
// 需要处理的方法：
//   - "net_version" → 返回 "1337"
//   - "eth_chainId" → 返回 "0x539"
//   - "eth_blockNumber" → 查询链高度，返回 "0x%x" 格式
//   - "eth_accounts" → rpcGetAccounts
//   - "eth_getBalance" → rpcGetBalance
//   - "eth_sendTransaction" → handleSendTransaction
//   - "eth_mining" → globalMiner.GetStatus().Mining
//   - "personal_importRawKey" → rpcImportRawKey
//   - "personal_newAccount" → rpcNewAccount
//   - 未知方法返回 RPCError{Code: -32601}
//
// ──────────────────────────────────────────────────
func handleRPCMethod(req JSONRPCRequest, nodeID string) (interface{}, *RPCError) {
	switch req.Method {
	case "net_version":
		return "1337", nil
	case "eth_chainId":
		return "0x539", nil
	case "eth_blockNumber":
		bc := NewBlockchain(nodeID)
		defer bc.CloseDB()
		height := bc.GetBestHeight()
		return fmt.Sprintf("0x%x", height), nil
	case "eth_accounts":
		return rpcGetAccounts(nodeID)
	case "eth_getBalance":
		return rpcGetBalance(req.Params, nodeID)
	case "eth_sendTransaction":
		return handleSendTransaction(req.Params, nodeID)
	case "eth_mining":
		return globalMiner.GetStatus().Mining, nil
	case "eth_getBlockByNumber":
		return handleGetBlockByNumber(req.Params, nodeID)
	case "personal_importRawKey":
		return rpcImportRawKey(req.Params, nodeID)
	case "personal_newAccount":
		return rpcNewAccount(nodeID)
	default:
		return nil, &RPCError{Code: -32601, Message: "Method not found: " + req.Method}
	}
}

// ──────────────────────────────────────────────────
// TODO-2: 实现 rpcGetBalance 函数
// 功能：查询指定地址的余额
// 步骤：
//  1. 从 params[0] 获取地址
//  2. ValidateAddress 验证
//  3. 打开区块链，创建 UTXOSet
//  4. FindUTXO(AddressToBytes(address)) 查找所有 UTXO
//  5. 累加金额，返回 "0x%x" 格式
//
// ──────────────────────────────────────────────────
func rpcGetBalance(params []interface{}, nodeID string) (interface{}, *RPCError) {
	if len(params) == 0 {
		return nil, &RPCError{Code: -32602, Message: "缺少地址参数"}
	}
	address, ok := params[0].(string)
	if !ok {
		return nil, &RPCError{Code: -32602, Message: "地址格式错误"}
	}
	if !ValidateAddress(address) {
		return nil, &RPCError{Code: -32602, Message: "地址无效"}
	}

	bc := NewBlockchain(nodeID)
	defer bc.CloseDB()
	UTXOSet := UTXOSet{bc}

	balance := 0
	UTXOs := UTXOSet.FindUTXO(AddressToBytes(address))
	for _, out := range UTXOs {
		balance += out.Value
	}
	return fmt.Sprintf("0x%x", balance), nil
}

// ──────────────────────────────────────────────────
// TODO-3: 实现 handleSendTransaction 函数
// 功能：通过 JSON-RPC 发起转账
// 步骤：
//  1. 从 params[0] 获取 {from, to, value} 对象
//  2. 验证地址格式，解析 hex 金额
//  3. 获取发送方钱包，创建 UTXO 交易
//  4. 加上 Coinbase 奖励，MineBlock
//  5. 更新 UTXO 集，返回交易哈希
//
// ──────────────────────────────────────────────────
func handleSendTransaction(params []interface{}, nodeID string) (interface{}, *RPCError) {
	if len(params) == 0 {
		return nil, &RPCError{Code: -32602, Message: "缺少参数"}
	}
	txParams, ok := params[0].(map[string]interface{})
	if !ok {
		return nil, &RPCError{Code: -32602, Message: "参数格式错误"}
	}

	from, _ := txParams["from"].(string)
	to, _ := txParams["to"].(string)
	valueStr, _ := txParams["value"].(string)

	if !ValidateAddress(from) || !ValidateAddress(to) {
		return nil, &RPCError{Code: -32602, Message: "地址无效"}
	}

	valueStr = strings.TrimPrefix(valueStr, "0x")
	value64, err := strconv.ParseInt(valueStr, 16, 64)
	if err != nil || value64 <= 0 {
		return nil, &RPCError{Code: -32602, Message: "金额格式错误"}
	}
	amount := int(value64)

	wallets, _ := NewWallets(nodeID)
	wallet := wallets.GetWallet(from)
	if wallet.PublicKey == nil {
		return nil, &RPCError{Code: -32000, Message: "未找到发送方錢包"}
	}

	bc := NewBlockchain(nodeID)
	defer bc.CloseDB()
	UTXOSet := UTXOSet{bc}

	tx := NewUTXOTransaction(&wallet, to, amount, &UTXOSet)
	cbTx := NewCoinbaseTX(from, "")
	newBlock := bc.MineBlock([]*Transaction{cbTx, tx})
	UTXOSet.Update(newBlock)

	return fmt.Sprintf("0x%x", tx.ID), nil
}

// ──────────────────────────────────────────────────
// TODO-4: 实现 rpcImportRawKey 和 rpcNewAccount
// rpcImportRawKey: 从私钥 hex 导入钱包
// rpcNewAccount: 创建新钱包
// ──────────────────────────────────────────────────
func rpcImportRawKey(params []interface{}, nodeID string) (interface{}, *RPCError) {
	if len(params) == 0 {
		return nil, &RPCError{Code: -32602, Message: "缺少私鑰参数"}
	}
	privKeyHex, ok := params[0].(string)
	if !ok {
		return nil, &RPCError{Code: -32602, Message: "私鑰格式错误"}
	}
	wallets, _ := NewWallets(nodeID)
	address, err := wallets.ImportWallet(privKeyHex)
	if err != nil {
		return nil, &RPCError{Code: -32000, Message: err.Error()}
	}
	wallets.SaveToFile(nodeID)
	return address, nil
}

func rpcNewAccount(nodeID string) (interface{}, *RPCError) {
	wallets, _ := NewWallets(nodeID)
	address := wallets.CreateWallet()
	wallets.SaveToFile(nodeID)
	return address, nil
}

// ──────────────────────────────────────────────────
// TODO-5: 实现 handleGetBlockByNumber 函数
// 功能：返回区块详情（以太坊格式 map）
// 字段：number, hash, parentHash, nonce, timestamp, transactions 等
// ──────────────────────────────────────────────────
func handleGetBlockByNumber(params []interface{}, nodeID string) (interface{}, *RPCError) {
	if len(params) == 0 {
		return nil, &RPCError{Code: -32602, Message: "缺少区块编号参数"}
	}

	bc := NewBlockchain(nodeID)
	defer bc.CloseDB()

	numStr, _ := params[0].(string)
	numStr = strings.TrimPrefix(numStr, "0x")
	blockNum, err := strconv.ParseInt(numStr, 16, 64)
	if err != nil {
		blockNum = int64(bc.GetBestHeight())
	}

	bci := bc.Iterator()
	for {
		blk := bci.Next()
		if int64(blk.Height) == blockNum {
			var txHashes []string
			for _, tx := range blk.Transactions {
				txHashes = append(txHashes, hex.EncodeToString(tx.ID))
			}
			return map[string]interface{}{
				"number":           fmt.Sprintf("0x%x", blk.Height),
				"hash":             "0x" + hex.EncodeToString(blk.Hash),
				"parentHash":       "0x" + hex.EncodeToString(blk.PrevBlockHash),
				"nonce":            fmt.Sprintf("0x%x", blk.Nonce),
				"timestamp":        fmt.Sprintf("0x%x", blk.Timestamp),
				"transactions":     txHashes,
				"transactionCount": len(blk.Transactions),
			}, nil
		}
		if len(blk.PrevBlockHash) == 0 {
			break
		}
	}
	return nil, &RPCError{Code: -32000, Message: "未找到该区块"}
}

// 确保导入的包被使用
var _ = hex.EncodeToString
var _ = strconv.ParseInt
var _ = strings.TrimPrefix
