package main

// ┌──────────────────────────────────────────────────────────────┐
// │  跨课公用 · CLI 命令行接口                                        │
// │  文件：cli.go                                                    │
// │  说明：每完成一次课，就能解锁更多 CLI 命令                         │
// │  第1课：createblockchain, printchain                               │
// │  第2课：createwallet, listaddresses, getbalance, send, reindexutxo │
// │  第3课：startnode                                                   │
// │  第4课：startweb                                                    │
// └──────────────────────────────────────────────────────────────┘

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
)

// CLI 命令行接口
type CLI struct{}

func (cli *CLI) printUsage() {
	fmt.Println("用法:")
	fmt.Println("  createblockchain -address 地址     - 创建区块链并发送创世奖励到指定地址")
	fmt.Println("  createwallet                       - 创建新钱包")
	fmt.Println("  listaddresses                      - 列出所有钱包地址")
	fmt.Println("  getbalance -address 地址           - 查询指定地址余额")
	fmt.Println("  send -from 发送方 -to 接收方 -amount 金额 -mine  - 发送交易")
	fmt.Println("  printchain                         - 打印所有区块")
	fmt.Println("  reindexutxo                        - 重建 UTXO 集合")
	fmt.Println("  startnode -miner 地址              - 启动 P2P 节点")
	fmt.Println("  startweb                           - 启动 Web 区块浏览器")
}

func (cli *CLI) validateArgs() {
	if len(os.Args) < 2 {
		cli.printUsage()
		os.Exit(1)
	}
}

// Run 解析命令行参数并执行对应命令
func (cli *CLI) Run() {
	cli.validateArgs()

	nodeID := os.Getenv("NODE_ID")
	if nodeID == "" {
		nodeID = "3000"
	}

	createBlockchainCmd := flag.NewFlagSet("createblockchain", flag.ExitOnError)
	createWalletCmd := flag.NewFlagSet("createwallet", flag.ExitOnError)
	listAddressesCmd := flag.NewFlagSet("listaddresses", flag.ExitOnError)
	getBalanceCmd := flag.NewFlagSet("getbalance", flag.ExitOnError)
	sendCmd := flag.NewFlagSet("send", flag.ExitOnError)
	printChainCmd := flag.NewFlagSet("printchain", flag.ExitOnError)
	reindexUTXOCmd := flag.NewFlagSet("reindexutxo", flag.ExitOnError)
	startNodeCmd := flag.NewFlagSet("startnode", flag.ExitOnError)
	startWebCmd := flag.NewFlagSet("startweb", flag.ExitOnError)

	createBlockchainAddress := createBlockchainCmd.String("address", "", "创世奖励接收地址")
	getBalanceAddress := getBalanceCmd.String("address", "", "查询余额的地址")
	sendFrom := sendCmd.String("from", "", "发送方地址")
	sendTo := sendCmd.String("to", "", "接收方地址")
	sendAmount := sendCmd.Int("amount", 0, "转账金额")
	sendMine := sendCmd.Bool("mine", false, "是否立即挖矿")
	startNodeMiner := startNodeCmd.String("miner", "", "挖矿奖励地址")

	switch os.Args[1] {
	case "createblockchain":
		err := createBlockchainCmd.Parse(os.Args[2:])
		if err != nil {
			log.Panic(err)
		}
	case "createwallet":
		err := createWalletCmd.Parse(os.Args[2:])
		if err != nil {
			log.Panic(err)
		}
	case "listaddresses":
		err := listAddressesCmd.Parse(os.Args[2:])
		if err != nil {
			log.Panic(err)
		}
	case "getbalance":
		err := getBalanceCmd.Parse(os.Args[2:])
		if err != nil {
			log.Panic(err)
		}
	case "send":
		err := sendCmd.Parse(os.Args[2:])
		if err != nil {
			log.Panic(err)
		}
	case "printchain":
		err := printChainCmd.Parse(os.Args[2:])
		if err != nil {
			log.Panic(err)
		}
	case "reindexutxo":
		err := reindexUTXOCmd.Parse(os.Args[2:])
		if err != nil {
			log.Panic(err)
		}
	case "startnode":
		err := startNodeCmd.Parse(os.Args[2:])
		if err != nil {
			log.Panic(err)
		}
	case "startweb":
		err := startWebCmd.Parse(os.Args[2:])
		if err != nil {
			log.Panic(err)
		}
	default:
		cli.printUsage()
		os.Exit(1)
	}

	if createBlockchainCmd.Parsed() {
		if *createBlockchainAddress == "" {
			createBlockchainCmd.Usage()
			os.Exit(1)
		}
		cli.createBlockchain(*createBlockchainAddress, nodeID)
	}

	if createWalletCmd.Parsed() {
		cli.createWallet(nodeID)
	}

	if listAddressesCmd.Parsed() {
		cli.listAddresses(nodeID)
	}

	if getBalanceCmd.Parsed() {
		if *getBalanceAddress == "" {
			getBalanceCmd.Usage()
			os.Exit(1)
		}
		cli.getBalance(*getBalanceAddress, nodeID)
	}

	if sendCmd.Parsed() {
		if *sendFrom == "" || *sendTo == "" || *sendAmount <= 0 {
			sendCmd.Usage()
			os.Exit(1)
		}
		cli.send(*sendFrom, *sendTo, *sendAmount, nodeID, *sendMine)
	}

	if printChainCmd.Parsed() {
		cli.printChain(nodeID)
	}

	if reindexUTXOCmd.Parsed() {
		cli.reindexUTXO(nodeID)
	}

	if startNodeCmd.Parsed() {
		cli.startNode(nodeID, *startNodeMiner)
	}

	if startWebCmd.Parsed() {
		cli.startWeb(nodeID)
	}
}

// ----- 各命令实现 -----

func (cli *CLI) createBlockchain(address, nodeID string) {
	if !ValidateAddress(address) {
		log.Panic("错误: 地址无效")
	}
	bc := CreateBlockchain(address, nodeID)
	defer bc.CloseDB()

	UTXOSet := UTXOSet{bc}
	UTXOSet.Reindex()

	fmt.Println("区块链创建成功!")
}

// ──────────────────────────────────────────────────
// TODO-1: 实现第2课 CLI 命令
// createWallet: NewWallets → CreateWallet → SaveToFile
// listAddresses: NewWallets → GetAddresses → 打印
// getBalance: ValidateAddress → NewBlockchain → UTXOSet.FindUTXO → 累加
// send: 创建交易 → 如果 -mine 则本地挖矿，否则 sendTx 广播
// ──────────────────────────────────────────────────
func (cli *CLI) createWallet(nodeID string) {
	wallets, _ := NewWallets(nodeID)
	address := wallets.CreateWallet()
	wallets.SaveToFile(nodeID)
	fmt.Printf("新建錢包地址: %s\n", address)
}

func (cli *CLI) listAddresses(nodeID string) {
	wallets, err := NewWallets(nodeID)
	if err != nil {
		log.Panic(err)
	}
	addresses := wallets.GetAddresses()
	for _, address := range addresses {
		fmt.Println(address)
	}
}

func (cli *CLI) getBalance(address, nodeID string) {
	if !ValidateAddress(address) {
		log.Panic("错误: 地址无效")
	}
	bc := NewBlockchain(nodeID)
	defer bc.CloseDB()
	UTXOSet := UTXOSet{bc}

	balance := 0
	pubKeyHash := AddressToBytes(address)
	UTXOs := UTXOSet.FindUTXO(pubKeyHash)
	for _, out := range UTXOs {
		balance += out.Value
	}
	fmt.Printf("地址 %s 的余额: %d\n", address, balance)
}

func (cli *CLI) send(from, to string, amount int, nodeID string, mineNow bool) {
	if !ValidateAddress(from) {
		log.Panic("错误: 发送方地址无效")
	}
	if !ValidateAddress(to) {
		log.Panic("错误: 接收方地址无效")
	}

	bc := NewBlockchain(nodeID)
	defer bc.CloseDB()
	UTXOSet := UTXOSet{bc}

	wallets, err := NewWallets(nodeID)
	if err != nil {
		log.Panic(err)
	}
	wallet := wallets.GetWallet(from)

	tx := NewUTXOTransaction(&wallet, to, amount, &UTXOSet)

	if mineNow {
		cbTx := NewCoinbaseTX(from, "")
		newBlock := bc.MineBlock([]*Transaction{cbTx, tx})
		UTXOSet.Update(newBlock)
		fmt.Println("交易已利用本地挖矿打包")
	} else {
		sendTx(knownNodes[0], tx)
		fmt.Println("交易已广播到网络")
	}
	fmt.Printf("成功: %s 向 %s 转账 %d 币\n", from, to, amount)
}

func (cli *CLI) printChain(nodeID string) {
	bc := NewBlockchain(nodeID)
	defer bc.CloseDB()

	bci := bc.Iterator()

	for {
		block := bci.Next()

		fmt.Printf("============ 区块 %d ============\n", block.Height)
		fmt.Printf("哈希:     %x\n", block.Hash)
		fmt.Printf("前块哈希: %x\n", block.PrevBlockHash)
		fmt.Printf("时间戳:   %d\n", block.Timestamp)
		fmt.Printf("Nonce:    %d\n", block.Nonce)

		pow := NewProofOfWork(block)
		fmt.Printf("PoW 验证: %s\n", strconv.FormatBool(pow.Validate()))

		for _, tx := range block.Transactions {
			fmt.Println(tx)
		}
		fmt.Println()

		if len(block.PrevBlockHash) == 0 {
			break
		}
	}
}

// ──────────────────────────────────────────────────
// TODO-2: 实现第2课 reindexUTXO 命令
// Reindex + CountTransactions + 打印结果
// ──────────────────────────────────────────────────
func (cli *CLI) reindexUTXO(nodeID string) {
	bc := NewBlockchain(nodeID)
	defer bc.CloseDB()
	UTXOSet := UTXOSet{bc}
	UTXOSet.Reindex()
	count := UTXOSet.CountTransactions()
	fmt.Printf("UTXO 集已重建！共有 %d 笔交易的未花费输出\n", count)
}

// ──────────────────────────────────────────────────
// TODO-3: 实现第3课 startNode 命令
// ValidateAddress → StartServer(nodeID, minerAddress)
// ──────────────────────────────────────────────────
func (cli *CLI) startNode(nodeID, minerAddress string) {
	fmt.Printf("启动节点 NODE_ID=%s\n", nodeID)
	if minerAddress != "" {
		if ValidateAddress(minerAddress) {
			fmt.Printf("挖矿开启，奖励地址: %s\n", minerAddress)
		} else {
			log.Panic("错误: 矿工地址无效")
		}
	}
	StartServer(nodeID, minerAddress)
}

// ──────────────────────────────────────────────────
// TODO-4: 实现第4课 startWeb 命令
// go StartJSONRPC(nodeID) + StartWebServer(nodeID)
// ──────────────────────────────────────────────────
func (cli *CLI) startWeb(nodeID string) {
	fmt.Printf("启动 Web 服务器 NODE_ID=%s\n", nodeID)
	go StartJSONRPC(nodeID)
	StartWebServer(nodeID)
}
