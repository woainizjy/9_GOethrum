// ┌──────────────────────────────────────────────────────────────┐
// │  第4次课 · 步骤4：Chrome 钱包插件                                  │
// │  文件：chrome-wallet/popup.js                                    │
// │  前置：完成 jsonrpc.go + server.go                                 │
// │  验证：Chrome 加载扩展 → 创建钱包 → 查余额 → 转账                │
// │                                                                │
// │  AI Prompt:                                                     │
// │  "用 JavaScript 实现 Chrome 钱包插件：                          │
// │   1. rpcCall: 封装 JSON-RPC 2.0 调用                            │
// │   2. 生成新账户: API 创建 + ethers.js 加密存储                 │
// │   3. 导入私钥: 同步到节点 + 本地 keystore 加密                  │
// │   4. 发送交易: 解密验密码 → 同步私钥 → eth_sendTransaction   │
// │   5. chrome.storage.local 持久化账户数据"                    │
// └──────────────────────────────────────────────────────────────┘

document.addEventListener('DOMContentLoaded', async () => {
    // ===== GOethrum 连接配置 =====
    const RPC_URL = 'http://localhost:8545';   // JSON-RPC 端点
    const API_URL = 'http://localhost:8080';   // REST API 端点

    // JSON-RPC 调用封装（示例代码，已实现）
    let rpcId = 1;
    async function rpcCall(method, params = []) {
        const res = await fetch(RPC_URL, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ jsonrpc: '2.0', method, params, id: rpcId++ })
        });
        const data = await res.json();
        if (data.error) throw new Error(data.error.message);
        return data.result;
    }

    // 获取DOM元素
    const initPage = document.getElementById('initPage');
    const mainPage = document.getElementById('mainPage');
    const privateKeyDialog = document.getElementById('privateKeyDialog');
    const sendTxDialog = document.getElementById('sendTxDialog');
    const accountList = document.getElementById('accountList');
    const initButton = document.getElementById('initButton');
    const generateAccountButton = document.getElementById('generateAccount');
    const confirmPasswordButton = document.getElementById('confirmPasswordButton');
    const cancelButton = document.getElementById('cancelButton');
    const privateKeyContainer = document.getElementById('privateKeyContainer');
    const loginPage = document.getElementById('loginPage');
    const timerDisplay = document.getElementById('timerDisplay');

    let selectedAccount = null;
    let autoLockTimer = null;
    let countdownInterval = null;

    // 自动锁定时间（5分钟）
    const AUTO_LOCK_TIME = 5 * 60 * 1000;

    // ─── 倒计时 ────────────────────────────────────────────────────
    function updateTimerDisplay(remainingTime) {
        const minutes = Math.floor(remainingTime / 60000);
        const seconds = Math.floor((remainingTime % 60000) / 1000);
        timerDisplay.textContent = `自动锁定倒计时: ${minutes}:${seconds.toString().padStart(2, '0')}`;
    }

    function startAutoLockTimer() {
        if (autoLockTimer) clearTimeout(autoLockTimer);
        if (countdownInterval) clearInterval(countdownInterval);

        const endTime = Date.now() + AUTO_LOCK_TIME;
        updateTimerDisplay(AUTO_LOCK_TIME);

        countdownInterval = setInterval(() => {
            const remaining = endTime - Date.now();
            if (remaining <= 0) {
                clearInterval(countdownInterval);
                lockWallet();
            } else {
                updateTimerDisplay(remaining);
            }
        }, 1000);

        autoLockTimer = setTimeout(lockWallet, AUTO_LOCK_TIME);
    }

    // ─── 页面切换 ──────────────────────────────────────────────────
    function lockWallet() {
        if (autoLockTimer) clearTimeout(autoLockTimer);
        if (countdownInterval) clearInterval(countdownInterval);
        showLoginPage();
    }

    // 所有页面 ID
    const allPages = ['loginPage','initPage','mainPage','privateKeyDialog','sendTxDialog'];

    function showPage(pageId) {
        allPages.forEach(id => {
            document.getElementById(id).style.display = 'none';
        });
        document.getElementById(pageId).style.display = 'block';
        // navbar 只在主页面和对话框页面显示
        const navbar = document.getElementById('navbar');
        navbar.style.display = ['mainPage','privateKeyDialog','sendTxDialog'].includes(pageId) ? 'flex' : 'none';
    }

    function showLoginPage() {
        showPage('loginPage');
        document.getElementById('loginPassword').value = '';
        document.getElementById('loginError').textContent = '';
    }

    function showInitPage() {
        showPage('initPage');
    }

    function showMainPage() {
        showPage('mainPage');
        startAutoLockTimer();
    }

    // ─── 通用解密函数：用 ethers 在本地解密 keystore ────────────────
    async function decryptWallet(account, password) {
        return await ethers.Wallet.fromEncryptedJson(account.keystore, password);
    }

    // ─── 初始化检查 ────────────────────────────────────────────────
    async function checkInitialization() {
        const data = await chrome.storage.local.get(['walletData']);
        if (data.walletData) {
            showLoginPage();
        } else {
            showInitPage();
        }
    }

    // ─── 渲染账户列表 ──────────────────────────────────────────────
    const avatarColors = ['#f6851b','#037dd6','#28a745','#6f4cd2','#0d7377','#d73847'];

    function renderAccounts(accounts) {
        accountList.innerHTML = '';

        if (accounts.length === 0) {
            accountList.innerHTML = '<div style="text-align:center;color:#9fa6b2;font-size:12px;padding:20px 0;">暂无账户，请先生成或导入账户</div>';
            return;
        }

        accounts.forEach((account, index) => {
            const card = document.createElement('div');
            card.className = 'account-card';
            const color = avatarColors[index % avatarColors.length];
            const shortAddr = account.address.slice(0,6) + '...' + account.address.slice(-4);

            card.innerHTML = `
                <div class="account-top">
                    <div class="account-name-row">
                        <div class="account-avatar" style="background:${color};">${index + 1}</div>
                        <span class="account-name">账户 ${index + 1}</span>
                    </div>
                    <span style="font-size:11px;color:#9fa6b2;">${shortAddr}</span>
                </div>
                <div class="account-balance" id="balance-${index}">-- ETH</div>
                <div class="account-balance-sub">以太坊私链</div>
                <div class="account-address">${account.address}</div>
                <div class="account-actions">
                    <button class="btn btn-primary act-send">📤 发送</button>
                    <button class="btn btn-ghost act-key">🔑 私钥</button>
                    <button class="btn btn-ghost act-select">✓ 选择</button>
                    <button class="btn btn-ghost act-refresh">↻ 刷新</button>
                </div>
            `;
            accountList.appendChild(card);

            // 查询并刷新余额（直接调 GOethrum JSON-RPC）
            function refreshBalance() {
                const el = document.getElementById(`balance-${index}`);
                if (el) el.textContent = '查询中...';
                rpcCall('eth_getBalance', [account.address, 'latest'])
                    .then(hexBal => {
                        const bal = parseInt(hexBal, 16);
                        if (el) el.textContent = `${bal} coins`;
                    })
                    .catch(() => { if (el) el.textContent = '-- coins'; });
            }
            refreshBalance(); // 进入主页面时自动查询一次

            // 绑定按钮
            card.querySelector('.act-send').addEventListener('click', () => handleSendTx(account.address));
            card.querySelector('.act-key').addEventListener('click', () => handleShowPrivateKey(account.address));
            card.querySelector('.act-refresh').addEventListener('click', refreshBalance);
            card.querySelector('.act-select').addEventListener('click', async () => {
                document.querySelectorAll('.account-card').forEach(c => c.classList.remove('selected'));
                card.classList.add('selected');
            });

            // 发交易成功后自动刷新余额
            // 监听 txResult 变化（发交易对话框关闭时刷新）
            refreshBalance();
        });
    }


    // ─── 初始化钱包（改造点①：改用 keystore 加密） ────────────────
    initButton.addEventListener('click', async () => {
        const password = document.getElementById('initPassword').value;
        const confirmPassword = document.getElementById('confirmPassword').value;
        const errorElement = document.getElementById('initError');

        if (password.length < 6) {
            errorElement.textContent = '密码长度必须至少为6个字符！';
            return;
        }
        if (password !== confirmPassword) {
            errorElement.textContent = '两次输入的密码不匹配！';
            return;
        }

        try {
            // ★ 改造点①：不再明文存密码，只存一个空账户列表
            // 密码的正确性通过能否解密 keystore 来验证，不存原文
            await chrome.storage.local.set({
                walletData: {
                    accounts: []   // 不存 password 字段
                }
            });
            showLoginPage();
        } catch (error) {
            errorElement.textContent = '初始化钱包失败，请重试。';
        }
    });

    // ─── 登录（改造点①：用第一个 keystore 验证密码） ─────────────
    document.getElementById('loginButton').addEventListener('click', async () => {
        const password = document.getElementById('loginPassword').value;
        const errorElement = document.getElementById('loginError');

        try {
            const data = await chrome.storage.local.get(['walletData']);
            const accounts = data.walletData.accounts || [];

            if (accounts.length === 0) {
                // 没有账户时无法验证，直接进入
                showMainPage();
                renderAccounts([]);
                return;
            }

            // 尝试解密第一个账户来验证密码
            errorElement.textContent = '验证中，请稍候...';
            await decryptWallet(accounts[0], password);

            showMainPage();
            renderAccounts(accounts);
        } catch (error) {
            errorElement.textContent = '密码错误！';
        }
    });

    // ===== TODO-1: 实现生成新账户 =====
    // 功能：调用 GOethrum API 创建钱包，用 ethers.js 加密存储
    // 步骤：
    //   1. fetch(API_URL + '/api/createwallet') 获取 {address, privateKey}
    //   2. new ethers.Wallet(privateKey).encrypt(password) 生成 keystore
    //   3. 存入 chrome.storage.local
    //   4. renderAccounts 刷新显示
    generateAccountButton.addEventListener('click', async () => {
        alert('TODO-1: 请实现生成新账户');
    });

    // ===== TODO-2: 实现导入私钥 =====
    // 功能：从私钥 hex 导入钱包，同步到 Chrome 存储 + GOethrum 节点
    // 步骤：
    //   1. 验证私钥格式（/^0x[0-9a-fA-F]{64}$/）
    //   2. new ethers.Wallet(privateKey) 推导地址
    //   3. fetch(API_URL + '/api/import') 同步到节点
    //   4. wallet.encrypt(password) 加密存储
    //   5. 存入 chrome.storage.local
    document.getElementById('importAccount').addEventListener('click', async () => {
        alert('TODO-2: 请实现导入私钥');
    });

    // ===== TODO-2b: 实现导入 keystore 文件 =====
    // 功能：读取 keystore JSON 文件 → ethers 解密 → 同步到节点 → 存储
    document.getElementById('importKeystoreFile').addEventListener('click', async () => {
        alert('TODO-2b: 请实现导入 keystore 文件');
    });


    // ─── 显示私钥（改造点①：解密 keystore 后才能看到私钥） ───────
    async function handleShowPrivateKey(address) {
        const data = await chrome.storage.local.get(['walletData']);
        selectedAccount = data.walletData.accounts.find(acc => acc.address === address);
        if (selectedAccount) {
            showPage('privateKeyDialog');
            privateKeyContainer.style.display = 'none';
            document.getElementById('passwordInput').value = '';
            document.getElementById('decryptStatus').textContent = '';
        }
    }

    confirmPasswordButton.addEventListener('click', async () => {
        const password = document.getElementById('passwordInput').value;
        const statusEl = document.getElementById('decryptStatus');
        statusEl.textContent = '解密中...';

        try {
            const wallet = await decryptWallet(selectedAccount, password);

            privateKeyContainer.style.display = 'block';
            privateKeyContainer.innerHTML = `
                <div style="margin-bottom:10px;color:red;">请勿将私钥分享给任何人！</div>
                <div>${wallet.privateKey}</div>
            `;
            statusEl.textContent = '';
            document.getElementById('passwordInput').value = '';
            startAutoLockTimer();
        } catch (error) {
            statusEl.textContent = error.message.includes('密码') ? '密码错误！' : `错误: ${error.message}`;
        }
    });

    cancelButton.addEventListener('click', () => {
        showPage('mainPage');
        privateKeyContainer.style.display = 'none';
        document.getElementById('passwordInput').value = '';
        document.getElementById('decryptStatus').textContent = '';
        selectedAccount = null;
        startAutoLockTimer();
    });

    // ─── 发送交易（改造点②+③） ────────────────────────────────────
    async function handleSendTx(address) {
        const data = await chrome.storage.local.get(['walletData']);
        selectedAccount = data.walletData.accounts.find(acc => acc.address === address);
        if (selectedAccount) {
            showPage('sendTxDialog');
            document.getElementById('txTo').value = '';
            document.getElementById('txValue').value = '';
            document.getElementById('txPassword').value = '';
            document.getElementById('txStatus').textContent = '';
            document.getElementById('txResult').style.display = 'none';
        }
    }

    // ===== TODO-3: 实现发送交易 =====
    // 功能：解密验密码 → 同步私钥到节点 → rpcCall eth_sendTransaction
    // 步骤：
    //   1. 获取 to, value, password
    //   2. decryptWallet 验证密码
    //   3. fetch(API_URL + '/api/import') 同步私钥
    //   4. rpcCall('eth_sendTransaction', [{from, to, value: hex}])
    //   5. 显示交易哈希
    document.getElementById('sendTxButton').addEventListener('click', async () => {
        alert('TODO-3: 请实现发送交易');
    });

    document.getElementById('cancelTxButton').addEventListener('click', () => {
        showPage('mainPage');
        selectedAccount = null;
        startAutoLockTimer();
    });

    // ─── Tab 切换 ─────────────────────────────────────────────────
    document.querySelectorAll('.tab-btn').forEach(btn => {
        btn.addEventListener('click', () => {
            // 所有按钮取消 active
            document.querySelectorAll('.tab-btn').forEach(b => b.classList.remove('active'));
            // 所有面板隐藏
            document.querySelectorAll('.tab-panel').forEach(p => p.style.display = 'none');
            // 当前按钮激活，对应面板显示
            btn.classList.add('active');
            document.getElementById(btn.dataset.tab).style.display = 'block';
        });
    });

    // 手动锁定
    document.getElementById('lockButton').addEventListener('click', lockWallet);

    // 初始化
    checkInitialization();
});