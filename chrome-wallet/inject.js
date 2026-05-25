// inject.js — 注入到网页上下文，提供 window.goethrum（类似 MetaMask 的 window.ethereum）
// 这个脚本在页面上下文中运行，通过 postMessage 与 content.js 通信

(function() {
    if (window.goethrum) return; // 防止重复注入

    let _requestId = 0;
    const _pending = {};

    // 监听 content.js 回传的结果
    window.addEventListener('message', (event) => {
        if (event.source !== window) return;
        if (event.data && event.data.type === 'GOETHRUM_RESPONSE') {
            const { id, result, error } = event.data;
            if (_pending[id]) {
                if (error) {
                    _pending[id].reject(new Error(error));
                } else {
                    _pending[id].resolve(result);
                }
                delete _pending[id];
            }
        }
        // 账户变更事件
        if (event.data && event.data.type === 'GOETHRUM_ACCOUNTS_CHANGED') {
            window.goethrum._accounts = event.data.accounts || [];
            window.goethrum._connected = event.data.accounts && event.data.accounts.length > 0;
            if (window.goethrum._onAccountsChanged) {
                window.goethrum._onAccountsChanged(event.data.accounts);
            }
        }
    });

    // GOethrum Provider（EIP-1193 兼容）
    window.goethrum = {
        isGOethrum: true,
        _connected: false,
        _accounts: [],
        _listeners: {},

        // EIP-1193 request 方法
        request: function(args) {
            return new Promise((resolve, reject) => {
                const id = ++_requestId;
                _pending[id] = { resolve, reject };
                window.postMessage({
                    type: 'GOETHRUM_REQUEST',
                    id: id,
                    method: args.method,
                    params: args.params || []
                }, '*');

                // 超时 30 秒
                setTimeout(() => {
                    if (_pending[id]) {
                        _pending[id].reject(new Error('请求超时'));
                        delete _pending[id];
                    }
                }, 30000);
            });
        },

        // 事件监听
        on: function(event, callback) {
            if (event === 'accountsChanged') {
                this._onAccountsChanged = callback;
            }
        },

        // 是否已连接
        isConnected: function() {
            return this._connected;
        }
    };

    // 通知页面 provider 已就绪
    window.dispatchEvent(new Event('goethrum#initialized'));
    console.log('[GOethrum Wallet] Provider 已注入');
})();
