# 实训4 Web可视化与综合联调实训

**实训项目名称：** Web可视化与综合联调——AI辅助实现区块链浏览器与Chrome钱包

**实训项目学时：** 2学时

## 一、实训目的与原理

1. 理解 RESTful API 设计原则：GET 方法用于读取资源（查询余额、获取区块列表），POST 方法用于写入资源（创建钱包、发送交易），响应统一使用 JSON 格式。
2. 掌握 Go `net/http` 标准库实现 Web 服务器的方法：`http.HandleFunc` 注册路由、`http.FileServer` 提供静态文件服务、`json.NewEncoder` 序列化响应。
3. 理解前后端分离架构：后端（`server.go`）提供 REST API，前端（`web/index.html`）通过 JavaScript `fetch()` 调用 API 获取数据并渲染到页面。
4. 理解 Go 并发挖矿模型：`miner.go` 使用 goroutine + channel 实现挖矿引擎，`sync.Mutex` 保证区块链的并发安全。
5. 了解 Chrome Extension 开发基础：`chrome.storage.local` 持久化钱包数据，`ethers.js` 进行密钥加密/解密，通过 JSON-RPC 与后端通信。
6. 能够完成从创建钱包→创建区块链→挖矿→转账→查看区块的全链路操作，在浏览器中演示区块链的完整功能。

## 二、实训内容

1. 借助 AI 实现 `server.go`：REST API 服务器，包含链概览、区块列表、余额查询、钱包创建、转账、挖矿等接口，以及静态文件服务和挖矿引擎管理。
2. 借助 AI 实现 `miner.go`：后台挖矿引擎，使用 goroutine 持续挖矿，通过 channel 控制启动/停止，`sync.Mutex` 保证并发安全。
3. 借助 AI 实现 `web/index.html` 中的 JavaScript 函数：`loadBlocks` 加载区块列表、`sendTransaction` 发送交易、`queryBalance` 查询余额、`minerStart`/`minerStop` 控制挖矿。
4. 借助 AI 实现 `chrome-wallet/popup.js` 中的 Chrome 钱包功能：生成新账户、导入私钥、发送交易（通过 JSON-RPC）。
5. 实现 `cli.go` 中 `startweb` 命令，编译运行并通过浏览器完成全链路测试。

## 三、实训材料与仪器设备

1. 操作系统：Windows 10/11（64位）。
2. Go 语言环境（Go 1.21 及以上），已完成实训 1~3 的项目编译。
3. 代码编辑器：Windsurf（内置 Cascade AI 助手）或 VS Code + Go 扩展。
4. GOethrum 项目脚手架（实训 1~3 已完成核心层、交易层、网络层）。
5. Chrome 浏览器（用于测试 Web 界面和 Chrome 钱包扩展）。
6. 终端工具：PowerShell 或 CMD。

## 四、实训方法与步骤

### 1. 实现 REST API 服务器（server.go）

**1.1 打开 `server.go`**，阅读已保留的数据结构和示例函数。已保留为示例的内容：
- API 数据结构：`BlockInfo`、`TxInfo`、`InputInfo`、`OutputInfo`、`ChainInfo`、`BalanceInfo`、`SendRequest`
- `StartWebServer` 函数（HTTP 路由注册 + 静态文件服务 + 监听 8080 端口）
- `handleGetChain`（链概览 API，已完整实现）

**1.2 依次实现 TODO 函数**。每个 API handler 遵循相同模式：获取参数 → 打开区块链 → 执行操作 → 返回 JSON。

**实现 `handleGetBlocks`**——返回所有区块的详细信息。在 Cascade 中输入：
```
实现 handleGetBlocks(w, r, nodeID)：
1. NewBlockchain(nodeID) 打开链
2. 用 Iterator 从最新区块向创世区块遍历
3. 每个区块构造 BlockInfo（哈希、前块哈希、时间戳、高度、Nonce、PoW验证结果）
4. 每笔交易构造 TxInfo，包含 InputInfo 和 OutputInfo 列表
5. json.NewEncoder(w).Encode(blockInfos) 返回 JSON 数组
```

**实现 `handleGetBalance`**——查询指定地址余额。在 Cascade 中输入：
```
实现 handleGetBalance(w, r, nodeID)：
1. r.URL.Query().Get("address") 获取地址参数
2. NewBlockchain → UTXOSet → FindUTXO(pubKeyHash)
3. 累加所有 UTXO 的 Value
4. 返回 JSON: {"address": "xxx", "balance": 123}
```

**实现其余 handler**：
- **`handleCreateWallet`**：POST，创建新钱包，返回 `{"address":"xxx","privateKey":"0x..."}`
- **`handleSend`**：POST，从 JSON body 读取 from/to/amount，创建交易并挖矿
- **`handleGetWallets`**：GET，返回所有钱包地址列表
- **`handleImportWallet`**：POST，从 JSON body 读取私钥，导入钱包
- **`handleMinerStart`** / **`handleMinerStop`**：GET，控制后台挖矿引擎启动/停止
- **`handleMine`**：GET，指定地址挖一个区块

**1.3 编译检查**：
```bash
go build -o GOethrum.exe .
```

### 2. 实现挖矿引擎（miner.go）

**2.1 打开 `miner.go`**，阅读已保留的结构体：
```go
type MinerEngine struct {
    nodeID       string
    minerAddress string
    mu           sync.Mutex
    mining       bool
    stopCh       chan struct{}
}
```

理解设计：`stopCh` 是一个无缓冲 channel，用于通知挖矿 goroutine 停止。`mu` 互斥锁保护 `mining` 状态，防止并发启停冲突。

**2.2 实现 TODO 函数**。在 Cascade 中输入：
```
实现 MinerEngine 的方法：

Start()：
1. mu.Lock() 检查是否已在挖矿
2. 设 mining=true，创建 stopCh = make(chan struct{})
3. go me.mineLoop() 启动挖矿 goroutine

Stop()：
1. mu.Lock() 检查是否在挖矿
2. close(stopCh) 发送停止信号
3. 设 mining=false

mineLoop()：
1. 无限循环：
   a. 构造 coinbase 交易给 minerAddress
   b. bc.MineBlock([]*Transaction{coinbaseTX}) 挖矿
   c. UTXOSet.Reindex() 更新 UTXO
   d. 打印 "挖到新区块: %x"
   e. select { case <-me.stopCh: return; default: time.Sleep(500ms) }
```

**2.3 为 `mineLoop` 添加手写注释**：
```go
// 【手写】挖矿循环是一个后台 goroutine
// 每次循环创建一个只包含 coinbase 的区块（空块）
// 通过 select 监听 stopCh：收到停止信号则退出，否则等待 500ms 继续
// 500ms 的等待是为了避免 CPU 占用过高，实际生产中会等更久
```

### 3. 实现 Web 前端交互函数（web/index.html）

**3.1 打开 `web/index.html`**，阅读已有的 HTML 结构和 CSS 样式。页面包含以下面板：
- 链概览仪表盘（区块高度、UTXO 数量、节点 ID）
- 区块列表（可展开查看交易详情）
- 钱包管理（创建钱包、查询余额）
- 转账表单（发送方、接收方、金额）
- 挖矿控制（开始/停止按钮）

已保留为示例的函数：`loadChainInfo()`（调用 `/api/chain` 获取链概览并渲染到页面）。

**3.2 实现 TODO JavaScript 函数**。找到每个 TODO 注释，在 Cascade 中依次实现：

**实现 `loadBlocks`**——加载区块列表：
```
实现 loadBlocks()：
1. fetch('/api/blocks') 获取 JSON 数组
2. 遍历每个区块，创建 HTML 卡片：显示高度、哈希（截断显示前16位...后8位）、时间戳、交易数
3. 每个区块卡片可展开显示交易详情（输入/输出列表）
4. 插入到 id="blockList" 容器中
```

**实现 `sendTransaction`**——发送交易：
```
实现 sendTransaction()：
1. 从表单获取 from、to、amount
2. fetch('/api/send', { method:'POST', body: JSON.stringify({from,to,amount:parseInt(amount)}) })
3. 显示返回结果（成功则显示区块哈希，失败则显示错误信息）
4. 刷新余额和区块列表
```

**实现 `queryBalance`**——查询余额：
```
实现 queryBalance()：
1. 从输入框获取地址
2. fetch('/api/balance?address=' + address)
3. 将返回的余额显示到页面上
```

**实现 `minerStart` / `minerStop`**——挖矿控制：
```
实现 minerStart()：
1. 从输入框获取矿工地址
2. fetch('/api/miner/start?address=' + address)
3. 显示"挖矿已开始"，定时刷新区块列表（setInterval 5秒）

实现 minerStop()：
1. fetch('/api/miner/stop')
2. 显示"挖矿已停止"，停止定时刷新
```

### 4. 实现 Chrome 钱包功能（chrome-wallet/popup.js）

**4.1 打开 `chrome-wallet/popup.js`**，阅读已保留的代码结构。已保留为示例的函数：
- `rpcCall(method, params)`：发送 JSON-RPC 请求到后端 8545 端口
- `decryptWallet(keystore, password)`：用 ethers.js 解密 keystore
- `renderAccounts()`：渲染账户列表到 popup 页面

**4.2 实现 TODO-1——生成新账户**。在 Cascade 中输入：
```
实现 generateAccountButton 的点击事件：
1. fetch(API_URL + '/api/createwallet') 获取 {address, privateKey}
2. const wallet = new ethers.Wallet(privateKey)
3. const keystore = await wallet.encrypt(password)
4. 从 chrome.storage.local 读取现有账户列表
5. 添加新账户 {address, keystore} 到列表
6. chrome.storage.local.set 保存
7. renderAccounts() 刷新显示
```

**4.3 实现 TODO-2——导入私钥**。在 Cascade 中输入：
```
实现 importAccount 的点击事件：
1. 从输入框获取私钥 hex
2. 验证格式：/^0x[0-9a-fA-F]{64}$/
3. const wallet = new ethers.Wallet(privateKey)
4. 获取地址：wallet.address
5. fetch(API_URL + '/api/import', {method:'POST', body: JSON.stringify({privateKey})}) 同步到节点
6. const keystore = await wallet.encrypt(password) 加密存储
7. 存入 chrome.storage.local
8. renderAccounts() 刷新
```

**4.4 实现 TODO-3——发送交易**。在 Cascade 中输入：
```
实现 sendTxButton 的点击事件：
1. 从表单获取 from、to、amount
2. 从 chrome.storage.local 读取账户，找到 from 对应的 keystore
3. await decryptWallet(keystore, password) 解密获取私钥
4. rpcCall('eth_sendTransaction', [{from, to, value: amount}])
5. 显示交易结果
```

### 5. 实现 CLI 命令并启动 Web 服务

**5.1 打开 `cli.go`**，找到 TODO-4（startWeb）。在 Cascade 中输入：
```
实现 cli.startWeb(nodeID string)：
1. 打印 "启动 Web 服务器..."
2. go StartJSONRPC(nodeID) 后台启动 JSON-RPC（端口 8545）
3. StartWebServer(nodeID) 启动 Web 服务器（端口 8080，阻塞）
```

**5.2 编译**：
```bash
go build -o GOethrum.exe .
```

### 6. 全链路测试——浏览器操作

**6.1 准备环境**：
```bash
set NODE_ID=3000

# 清理旧数据（如需重新开始）
del blockchain_3000.db
del wallet_3000.dat

# 启动 Web 服务
GOethrum.exe startweb
# 预期输出:
#   启动 JSON-RPC 服务器，端口 8545...
#   启动 Web 服务器，端口 8080...
# 终端保持运行
```

**6.2 打开浏览器**，访问 `http://localhost:8080`。

**6.3 创建钱包**：
- 在"钱包管理"面板中点击"创建新钱包"按钮
- 记录返回的钱包地址（如 `1AAA...`），这是 Alice
- 再次点击创建第二个钱包（如 `1BBB...`），这是 Bob
- 页面应显示两个钱包地址

**6.4 创建区块链**：
- 回到终端，在另一个终端窗口中运行：
```bash
set NODE_ID=3000
GOethrum.exe createblockchain -address 1AAA...
```
- 刷新浏览器页面，链概览应显示高度=0，区块数=1

**6.5 查询余额**：
- 在"查询余额"输入框中输入 Alice 地址 `1AAA...`
- 点击"查询"，应显示余额 50（创世 coinbase 奖励）
- 查询 Bob 地址 `1BBB...`，余额应为 0

**6.6 手动挖矿**：
- 在"挖矿"面板输入 Alice 地址，点击"挖一个区块"
- 等待数秒，页面显示"挖矿成功"和新区块哈希
- 刷新区块列表，应多出一个区块
- 再次查询 Alice 余额，应增加 50（共 100）

**6.7 发送交易**：
- 在"转账"表单中填写：
  - 发送方：`1AAA...`（Alice）
  - 接收方：`1BBB...`（Bob）
  - 金额：`15`
- 点击"发送"
- 等待结果，显示交易所在的区块哈希
- 查询余额验证：
  - Alice：100 - 15 + 50 = 135（转出 15，挖矿奖励 50）
  - Bob：15

**6.8 查看区块列表**：
- 点击刷新区块列表
- 展开最新区块，查看交易详情
- 确认包含转账交易（15 币给 Bob）和 coinbase 交易（50 币给 Alice）

**6.9 启动持续挖矿**：
- 在"挖矿"面板输入 Alice 地址，点击"开始挖矿"
- 观察区块列表每隔数秒自动增加一个区块
- 点击"停止挖矿"，区块不再增加

**6.10 记录实验数据**：

| 操作步骤 | 区块高度 | Alice 余额 | Bob 余额 | 说明 |
|----------|---------|-----------|----------|------|
| 创世区块 | 0 | 50 | 0 | coinbase 奖励 |
| 手动挖矿 | 1 | 100 | 0 | 空块 |
| 转账 15→Bob | 2 | | | 含 coinbase |
| 持续挖矿 3 块 | 5 | | | 观察余额增长 |

### 7. Chrome 钱包测试（可选加分）

**7.1 加载扩展**：打开 Chrome → 访问 `chrome://extensions/` → 开启"开发者模式" → "加载已解压的扩展程序" → 选择 `chrome-wallet/` 目录。

**7.2 点击扩展图标**，打开 popup 页面。

**7.3 测试生成账户**：输入密码 → 点击"生成新账户" → 确认账户地址出现在列表中。

**7.4 测试导入私钥**：从终端获取 Alice 的私钥（`GOethrum.exe getprivatekey -address 1AAA...`），粘贴到导入框 → 点击"导入" → 确认地址匹配。

**7.5 测试发送交易**：选择发送方 → 输入接收方地址和金额 → 点击"发送" → 确认交易成功。

## 五、实训结果与分析

1. 截图浏览器中的完整页面，标注各面板（链概览、区块列表、钱包管理、转账、挖矿）。
2. 填写步骤 6.10 的余额变化表，解释每一步余额变化的原因。
3. 展开一个包含转账交易的区块，截图交易详情，标注 TXInput（引用了哪个前序交易）和 TXOutput（金额和接收方）。
4. 粘贴 `handleGetBalance` 或 `handleSend` 函数的完整代码及手写注释，解释 REST API 处理请求的流程。
5. 回答：当前 Web 服务器和区块链共享同一个进程。如果两个用户同时发起转账请求，可能出现什么并发问题？`miner.go` 中的 `sync.Mutex` 是如何解决的？

## 六、实训注意事项

1. `startweb` 命令会同时启动 Web 服务器（8080）和 JSON-RPC 服务器（8545）。确保这两个端口未被占用，否则启动失败。可用 `netstat -ano | findstr :8080` 检查端口占用。
2. 创建区块链（`createblockchain`）必须在启动 Web 服务器之前完成，否则 API 请求会因为找不到数据库文件而报错。
3. 浏览器页面中的 JavaScript 代码通过 `fetch('/api/...')` 调用后端 API，前后端在同一域（localhost:8080）下，不存在跨域问题。Chrome 钱包扩展访问 `localhost:8545` 时需要后端设置 CORS 头 `Access-Control-Allow-Origin: *`。
4. 持续挖矿（minerStart）会在后台不断生成空块。如果不需要，请及时点击"停止挖矿"，否则数据库文件会快速增长。
5. Chrome 钱包扩展必须在 `chrome://extensions/` 中以"开发者模式"加载，且 GOethrum Web 服务必须正在运行，否则 RPC 调用会失败。

## 综合考核

### 考核方式

| 考核项 | 权重 | 评分标准 |
|--------|------|---------|
| 功能完整性 | 30% | 所有 CLI 命令可正常运行，Web 界面功能正常 |
| 手写注释 | 25% | 每个核心函数有原理注释，非 AI 模板注释 |
| 现场答辩 | 30% | 能解释 PoW、UTXO、签名、同步等核心原理 |
| 扩展加分 | 15% | 实现额外功能（见下方） |

### 扩展挑战（加分项，任选其一）

1. **难度动态调整**：每 N 个区块自动调整 targetBits
2. **交易手续费**：发送方可附加手续费，矿工优先打包高手续费交易
3. **区块大小限制**：每个区块最多包含 N 笔交易
4. **节点发现优化**：实现 DNS Seed 或种子节点机制
5. **轻节点**：只下载区块头，使用 Merkle 证明验证交易

### 提交要求

1. 完整项目源码（可编译运行）
2. 实验报告（含运行截图、架构图、心得体会）
3. 关键函数的手写注释截图

## 总结与思考

1. GOethrum 项目中，数据从底层到用户经历了哪些模块？请按照 BoltDB → Block → Blockchain → UTXOSet → REST API → Web UI 的顺序，描述一次"查询余额"请求的完整数据流。
2. 当前的 Web 服务器在每次 API 请求中都打开和关闭数据库（`NewBlockchain` → `CloseDB`）。这种设计有什么优缺点？如果改为全局共享一个数据库连接，需要注意什么？（提示：并发安全）
3. 比较 GOethrum（UTXO + PoW）与以太坊（账户模型 + PoS）在架构设计上的异同，从数据模型、共识机制、智能合约支持三个角度进行分析。
