package main

// ┌──────────────────────────────────────────────────────────────┐
// │  第3次课 · 步骤1：P2P 网络通信                                  │
// │  文件：network.go                                             │
// │  前置：第1、2次课全部完成                                       │
// │  验证：多终端启动节点，观察区块同步                               │
// │                                                               │
// │  AI Prompt:                                                    │
// │  "用 Go net 包实现简易 P2P 区块链网络：                         │
// │   1. TCP 服务器监听指定端口                                     │
// │   2. 消息格式：前12字节命令名 + gob编码数据                      │
// │   3. 消息类型: version, getblocks, inv, getdata, block, tx     │
// │   4. handleVersion: 交换链高度，决定同步方向                     │
// │   5. handleBlock: 接收区块并添加到链                             │
// │   6. handleTx: 接收交易到 mempool，矿工自动打包                  │
// │   7. 使用 goroutine 处理并发连接"                               │
// └──────────────────────────────────────────────────────────────┘

import (
	"bytes"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net"
)

// ══ 知识点 ══
// P2P 网络中每个节点既是客户端又是服务端
// 消息协议：前 12 字节为命令名（如 "version\x00\x00\x00\x00\x00"），后面是 gob 编码数据
// 同步流程：version 握手 → getblocks → inv → getdata → block

const protocol = "tcp"
const nodeVersion = 1
const commandLength = 12

// 全局变量（已提供）
var nodeAddress string
var miningAddress string
var knownNodes = []string{"localhost:3000"}
var blocksInTransit = [][]byte{}
var mempool = map[string]Transaction{}

// ----- 消息类型定义 -----

type verzion struct {
	Version    int
	BestHeight int
	AddrFrom   string
}

type addr struct {
	AddrList []string
}

type block struct {
	AddrFrom string
	Block    []byte
}

type getblocks struct {
	AddrFrom string
}

type getdata struct {
	AddrFrom string
	Type     string
	ID       []byte
}

type inv struct {
	AddrFrom string
	Type     string
	Items    [][]byte
}

type tx struct {
	AddrFrom    string
	Transaction []byte
}

// ----- 命令编解码 -----

func commandToBytes(command string) []byte {
	var cmdBytes [commandLength]byte
	for i, c := range command {
		cmdBytes[i] = byte(c)
	}
	return cmdBytes[:]
}

func bytesToCommand(bytes []byte) string {
	var command []byte
	for _, b := range bytes {
		if b != 0x0 {
			command = append(command, b)
		}
	}
	return fmt.Sprintf("%s", command)
}

// ----- 网络消息处理 -----

func sendData(addr string, data []byte) {
	conn, err := net.Dial(protocol, addr)
	if err != nil {
		fmt.Printf("节点 %s 不可达\n", addr)
		var updatedNodes []string
		for _, node := range knownNodes {
			if node != addr {
				updatedNodes = append(updatedNodes, node)
			}
		}
		knownNodes = updatedNodes
		return
	}
	defer conn.Close()

	_, err = io.Copy(conn, bytes.NewReader(data))
	if err != nil {
		log.Panic(err)
	}
}

func sendAddr(address string) {
	nodes := addr{knownNodes}
	nodes.AddrList = append(nodes.AddrList, nodeAddress)
	payload := gobEncode(nodes)
	request := append(commandToBytes("addr"), payload...)
	sendData(address, request)
}

func sendBlock(addr string, b *Block) {
	data := block{nodeAddress, b.Serialize()}
	payload := gobEncode(data)
	request := append(commandToBytes("block"), payload...)
	sendData(addr, request)
}

func sendInv(address, kind string, items [][]byte) {
	inventory := inv{nodeAddress, kind, items}
	payload := gobEncode(inventory)
	request := append(commandToBytes("inv"), payload...)
	sendData(address, request)
}

func sendGetBlocks(address string) {
	payload := gobEncode(getblocks{nodeAddress})
	request := append(commandToBytes("getblocks"), payload...)
	sendData(address, request)
}

func sendGetData(address, kind string, id []byte) {
	payload := gobEncode(getdata{nodeAddress, kind, id})
	request := append(commandToBytes("getdata"), payload...)
	sendData(address, request)
}

func sendTx(addr string, tnx *Transaction) {
	data := tx{nodeAddress, tnx.Serialize()}
	payload := gobEncode(data)
	request := append(commandToBytes("tx"), payload...)
	sendData(addr, request)
}

func sendVersion(addr string, bc *Blockchain) {
	bestHeight := bc.GetBestHeight()
	payload := gobEncode(verzion{nodeVersion, bestHeight, nodeAddress})
	request := append(commandToBytes("version"), payload...)
	sendData(addr, request)
}

// ══════════════════════════════════════════════════
// 以下是第3次课需要实现的核心函数
// ══════════════════════════════════════════════════

// ──────────────────────────────────────────────────
// TODO-1: 实现 handleVersion 函数
// 功能：处理 version 消息（节点握手）
// 步骤：
//  1. 解码 gob 数据得到 verzion 结构体
//  2. 比较我的链高度和对方链高度
//  3. 如果我较短，sendGetBlocks；如果我较长，sendVersion
//  4. 将对方加入 knownNodes
//
// ──────────────────────────────────────────────────
func handleVersion(request []byte, bc *Blockchain) {
	var buff bytes.Buffer
	var payload verzion
	buff.Write(request[commandLength:])
	dec := gob.NewDecoder(&buff)
	if err := dec.Decode(&payload); err != nil {
		log.Panic(err)
	}

	myBestHeight := bc.GetBestHeight()
	foreighBestHeight := payload.BestHeight

	if myBestHeight < foreighBestHeight {
		sendGetBlocks(payload.AddrFrom)
	} else if myBestHeight > foreighBestHeight {
		sendVersion(payload.AddrFrom, bc)
	}

	if !nodeIsKnown(payload.AddrFrom) {
		knownNodes = append(knownNodes, payload.AddrFrom)
	}
}

// ──────────────────────────────────────────────────
// TODO-2: 实现 handleBlock 函数
// 功能：接收并添加区块到本地链
// 步骤：解码 → DeserializeBlock → bc.AddBlock
//
//	如果还有未下载的区块(blocksInTransit)，继续 sendGetData
//	否则 UTXOSet.Reindex()
//
// ──────────────────────────────────────────────────
func handleBlock(request []byte, bc *Blockchain) {
	var buff bytes.Buffer
	var payload block
	buff.Write(request[commandLength:])
	dec := gob.NewDecoder(&buff)
	if err := dec.Decode(&payload); err != nil {
		log.Panic(err)
	}

	blockData := payload.Block
	newBlock := DeserializeBlock(blockData)
	fmt.Printf("收到新区块! 高度=%d\n", newBlock.Height)
	bc.AddBlock(newBlock)

	if len(blocksInTransit) > 0 {
		blockHash := blocksInTransit[0]
		sendGetData(payload.AddrFrom, "block", blockHash)
		blocksInTransit = blocksInTransit[1:]
	} else {
		UTXOSet := UTXOSet{bc}
		UTXOSet.Reindex()
	}
}

// ──────────────────────────────────────────────────
// TODO-3: 实现其余消息处理函数
// handleAddr: 收到节点地址列表，加入 knownNodes
// handleInv: 收到库存列表，请求缺少的区块/交易
// handleGetBlocks: 返回所有区块哈希
// handleGetData: 根据请求返回区块或交易数据
// handleTx: 接收交易到 mempool，矿工节点自动打包挖矿
// ──────────────────────────────────────────────────
func handleAddr(request []byte) {
	var buff bytes.Buffer
	var payload addr
	buff.Write(request[commandLength:])
	dec := gob.NewDecoder(&buff)
	if err := dec.Decode(&payload); err != nil {
		log.Panic(err)
	}

	for _, address := range payload.AddrList {
		if !nodeIsKnown(address) {
			knownNodes = append(knownNodes, address)
		}
	}
	fmt.Printf("共有 %d 个已知节点\n", len(knownNodes))
	requestBlocks()
}

func handleInv(request []byte, bc *Blockchain) {
	var buff bytes.Buffer
	var payload inv
	buff.Write(request[commandLength:])
	dec := gob.NewDecoder(&buff)
	if err := dec.Decode(&payload); err != nil {
		log.Panic(err)
	}

	fmt.Printf("收到 inv，类型=%s，数量=%d\n", payload.Type, len(payload.Items))

	if payload.Type == "block" {
		blocksInTransit = payload.Items
		blockHash := payload.Items[0]
		sendGetData(payload.AddrFrom, "block", blockHash)
		newInTransit := [][]byte{}
		for _, b := range blocksInTransit {
			if !bytes.Equal(b, blockHash) {
				newInTransit = append(newInTransit, b)
			}
		}
		blocksInTransit = newInTransit
	}

	if payload.Type == "tx" {
		txID := payload.Items[0]
		if _, ok := mempool[hex.EncodeToString(txID)]; !ok {
			sendGetData(payload.AddrFrom, "tx", txID)
		}
	}
}

func handleGetBlocks(request []byte, bc *Blockchain) {
	var buff bytes.Buffer
	var payload getblocks
	buff.Write(request[commandLength:])
	dec := gob.NewDecoder(&buff)
	if err := dec.Decode(&payload); err != nil {
		log.Panic(err)
	}

	blocks := bc.GetBlockHashes()
	sendInv(payload.AddrFrom, "block", blocks)
}

func handleGetData(request []byte, bc *Blockchain) {
	var buff bytes.Buffer
	var payload getdata
	buff.Write(request[commandLength:])
	dec := gob.NewDecoder(&buff)
	if err := dec.Decode(&payload); err != nil {
		log.Panic(err)
	}

	if payload.Type == "block" {
		block, err := bc.GetBlock([]byte(payload.ID))
		if err != nil {
			return
		}
		sendBlock(payload.AddrFrom, &block)
	}

	if payload.Type == "tx" {
		txID := hex.EncodeToString(payload.ID)
		tx := mempool[txID]
		sendTx(payload.AddrFrom, &tx)
	}
}

func handleTx(request []byte, bc *Blockchain) {
	var buff bytes.Buffer
	var payload tx
	buff.Write(request[commandLength:])
	dec := gob.NewDecoder(&buff)
	if err := dec.Decode(&payload); err != nil {
		log.Panic(err)
	}

	txData := payload.Transaction
	newTx := DeserializeTransaction(txData)
	mempool[hex.EncodeToString(newTx.ID)] = newTx

	if nodeAddress == knownNodes[0] {
		for _, node := range knownNodes {
			if node != nodeAddress && node != payload.AddrFrom {
				sendInv(node, "tx", [][]byte{newTx.ID})
			}
		}
	} else {
		if len(mempool) >= 2 && len(miningAddress) > 0 {
			var txs []*Transaction
			for id := range mempool {
				tx := mempool[id]
				if bc.VerifyTransaction(&tx) {
					txs = append(txs, &tx)
				}
			}
			if len(txs) == 0 {
				fmt.Println("所有交易无效")
				return
			}
			cbTx := NewCoinbaseTX(miningAddress, "")
			txs = append(txs, cbTx)
			newBlock := bc.MineBlock(txs)
			UTXOSet := UTXOSet{bc}
			UTXOSet.Update(newBlock)
			for _, tx := range txs {
				txID := hex.EncodeToString(tx.ID)
				delete(mempool, txID)
			}
			for _, node := range knownNodes {
				if node != nodeAddress {
					sendInv(node, "block", [][]byte{newBlock.Hash})
				}
			}
		}
	}
}

// ──────────────────────────────────────────────────
// TODO-4: 实现 handleConnection 和 StartServer
// handleConnection: 读取消息 → 提取命令名 → switch 分发
// StartServer: 启动 TCP 监听 → 如非中心节点则 sendVersion → 循环 Accept
// ──────────────────────────────────────────────────
func handleConnection(conn net.Conn, bc *Blockchain) {
	defer conn.Close()
	request, err := io.ReadAll(conn)
	if err != nil {
		log.Panic(err)
	}
	command := bytesToCommand(request[:commandLength])
	fmt.Printf("收到命令: %s\n", command)

	switch command {
	case "addr":
		handleAddr(request)
	case "block":
		handleBlock(request, bc)
	case "inv":
		handleInv(request, bc)
	case "getblocks":
		handleGetBlocks(request, bc)
	case "getdata":
		handleGetData(request, bc)
	case "tx":
		handleTx(request, bc)
	case "version":
		handleVersion(request, bc)
	default:
		fmt.Printf("未知命令: %s\n", command)
	}
}

func StartServer(nodeID, minerAddr string) {
	nodeAddress = fmt.Sprintf("localhost:%s", nodeID)
	miningAddress = minerAddr

	ln, err := net.Listen(protocol, nodeAddress)
	if err != nil {
		log.Panic(err)
	}
	defer ln.Close()

	bc := NewBlockchain(nodeID)
	defer bc.CloseDB()

	if nodeAddress != knownNodes[0] {
		sendVersion(knownNodes[0], bc)
	}

	fmt.Printf("P2P 节点已启动: %s\n", nodeAddress)
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Panic(err)
		}
		go handleConnection(conn, bc)
	}
}

// 确保导入的包被使用
var _ = hex.EncodeToString
var _ = io.ReadAll

// ----- 辅助函数 -----

func gobEncode(data interface{}) []byte {
	var buff bytes.Buffer

	enc := gob.NewEncoder(&buff)
	err := enc.Encode(data)
	if err != nil {
		log.Panic(err)
	}

	return buff.Bytes()
}

func nodeIsKnown(addr string) bool {
	for _, node := range knownNodes {
		if node == addr {
			return true
		}
	}
	return false
}

func requestBlocks() {
	for _, node := range knownNodes {
		sendGetBlocks(node)
	}
}

// DeserializeTransaction 反序列化交易
func DeserializeTransaction(data []byte) Transaction {
	var transaction Transaction

	decoder := gob.NewDecoder(bytes.NewReader(data))
	err := decoder.Decode(&transaction)
	if err != nil {
		log.Panic(err)
	}

	return transaction
}
