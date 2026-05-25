package main

// ┌──────────────────────────────────────────────────────────────┐
// │  第4次课 · 步骤2：持续挖矿引擎                                  │
// │  文件：miner.go                                               │
// │  前置：完成 server.go                                          │
// │  验证：Web UI 点击 "开始挖矿" 按钮                              │
// │                                                               │
// │  AI Prompt:                                                    │
// │  "用 Go 实现持续挖矿引擎（类似 geth miner.start/stop）：        │
// │   1. Miner 结构体：sync.Mutex 保护状态，stopCh 控制停止         │
// │   2. StartMining: 启动 goroutine 循环挖矿                      │
// │   3. StopMining: 关闭 channel 通知停止                          │
// │   4. mineLoop: 循环创建 Coinbase→MineBlock→UpdateUTXO          │
// │   5. GetStatus: 返回挖矿状态给 API"                            │
// └──────────────────────────────────────────────────────────────┘

import (
	"fmt"
	"sync"
	"time"
)

// ══ 知识点 ══
// Go 的 channel + goroutine 是实现并发控制的核心
// stopCh 是一个无缓冲 channel，close(stopCh) 会让所有 <-stopCh 立即返回
// sync.Mutex 保护共享状态，防止竞态条件

// Miner 矿工结构（已提供）
type Miner struct {
	mu              sync.Mutex
	mining          bool
	stopCh          chan struct{}
	address         string
	nodeID          string
	blocksMined     int
	startTime       time.Time
	lastBlockHash   string
	lastBlockHeight int
}

// MinerStatus 矿工状态（已提供）
type MinerStatus struct {
	Mining          bool    `json:"mining"`
	Address         string  `json:"address"`
	BlocksMined     int     `json:"blocksMined"`
	RunningSeconds  float64 `json:"runningSeconds"`
	LastBlockHash   string  `json:"lastBlockHash"`
	LastBlockHeight int     `json:"lastBlockHeight"`
}

// 全局矿工实例（已提供）
var globalMiner = &Miner{}

// StartMining 开始持续挖矿（示例代码，已实现）
// 类似 geth 的 miner.start()
func (m *Miner) StartMining(address, nodeID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.mining {
		return fmt.Errorf("矿工已在运行中")
	}

	if !ValidateAddress(address) {
		return fmt.Errorf("无效的矿工地址")
	}

	m.mining = true
	m.address = address
	m.nodeID = nodeID
	m.blocksMined = 0
	m.startTime = time.Now()
	m.stopCh = make(chan struct{})

	fmt.Printf("miner.start() — 矿工已启动，奖励地址: %s\n", address)

	go m.mineLoop()

	return nil
}

// StopMining 停止挖矿（示例代码，已实现）
func (m *Miner) StopMining() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.mining {
		return
	}

	close(m.stopCh)
	m.mining = false
	fmt.Printf("miner.stop() — 矿工已停止，共挖出 %d 个区块\n", m.blocksMined)
}

// GetStatus 获取矿工状态（示例代码，已实现）
func (m *Miner) GetStatus() MinerStatus {
	m.mu.Lock()
	defer m.mu.Unlock()

	var runSec float64
	if m.mining {
		runSec = time.Since(m.startTime).Seconds()
	}

	return MinerStatus{
		Mining:          m.mining,
		Address:         m.address,
		BlocksMined:     m.blocksMined,
		RunningSeconds:  runSec,
		LastBlockHash:   m.lastBlockHash,
		LastBlockHeight: m.lastBlockHeight,
	}
}

// ──────────────────────────────────────────────────
// TODO-1: 实现 mineLoop 函数（挖矿循环核心）
// 功能：在 goroutine 中持续挖矿
// 步骤：
//  1. 无限循环，每次先检查 stopCh（select + default）
//  2. NewBlockchain 打开数据库
//  3. NewCoinbaseTX 创建 coinbase 交易
//  4. bc.MineBlock 挖矿
//  5. UTXOSet.Update 更新 UTXO 集
//  6. bc.CloseDB() 关闭数据库
//  7. 更新 m.blocksMined, m.lastBlockHash, m.lastBlockHeight
//  8. 短暂 sleep（500ms），同时监听 stopCh
//
// 提示：用 select { case <-m.stopCh: return; case <-time.After(500ms): }
// ──────────────────────────────────────────────────
func (m *Miner) mineLoop() {
	for {
		select {
		case <-m.stopCh:
			return
		default:
		}

		bc := NewBlockchain(m.nodeID)
		cbTx := NewCoinbaseTX(m.address, "")
		newBlock := bc.MineBlock([]*Transaction{cbTx})
		UTXOSet := UTXOSet{bc}
		UTXOSet.Update(newBlock)
		bc.CloseDB()

		m.mu.Lock()
		m.blocksMined++
		m.lastBlockHash = fmt.Sprintf("%x", newBlock.Hash)
		m.lastBlockHeight = newBlock.Height
		m.mu.Unlock()

		select {
		case <-m.stopCh:
			return
		case <-time.After(500 * time.Millisecond):
		}
	}
}
