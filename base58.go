package main

// ┌──────────────────────────────────────────────────────────────┐
// │  第2次课 · 步骤1：Base58 编解码                                │
// │  文件：base58.go                                              │
// │  前置：第1次课全部完成                                          │
// │  验证：go build .                                              │
// │                                                               │
// │  AI Prompt:                                                    │
// │  "用 Go 和 math/big 实现 Base58 编解码，要求：                  │
// │   1. 字符集去掉 0/O/I/l 共58个字符                              │
// │   2. Encode: 大整数反复除以58取余→查表→反转                     │
// │   3. Decode: 每个字符查表→乘58累加→还原字节                     │
// │   4. 处理前导零字节"                                           │
// └──────────────────────────────────────────────────────────────┘

import (
	"bytes"
	"math/big"
)

// ══ 知识点 ══
// Base58 是比特币/以太坊地址的编码方式
// 相比 Base64，去掉了 0(零), O(大写o), I(大写i), l(小写L) 四个易混淆字符

// b58Alphabet Base58 字符集（已提供）
var b58Alphabet = []byte("123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz")

// Base58Encode 将字节数组编码为 Base58（示例代码，已实现）
// 算法：将输入视为大整数，反复除以 58 取余数，余数查表得到字符
func Base58Encode(input []byte) []byte {
	var result []byte

	x := big.NewInt(0).SetBytes(input)

	base := big.NewInt(int64(len(b58Alphabet)))
	zero := big.NewInt(0)
	mod := &big.Int{}

	for x.Cmp(zero) != 0 {
		x.DivMod(x, base, mod)
		result = append(result, b58Alphabet[mod.Int64()])
	}

	ReverseBytes(result)
	for _, b := range input {
		if b == 0x00 {
			result = append([]byte{b58Alphabet[0]}, result...)
		} else {
			break
		}
	}

	return result
}

// ──────────────────────────────────────────────────
// TODO-1: 实现 Base58Decode 函数
// 功能：将 Base58 编码的字节数组解码为原始字节
// 步骤：
//  1. 统计前导 '1' 的个数（对应前导零字节）
//  2. 对剩余字符：查表获取索引，result = result * 58 + index
//  3. 将 result 转为字节，前面补零字节
//
// 提示：bytes.IndexByte(b58Alphabet, b) 查字符在表中的位置
// ──────────────────────────────────────────────────
func Base58Decode(input []byte) []byte {
	result := big.NewInt(0)
	base := big.NewInt(int64(len(b58Alphabet)))

	// 统计前导 '1' 的个数（对应前导零字节）
	leadingOnes := 0
	for _, b := range input {
		if b == b58Alphabet[0] {
			leadingOnes++
		} else {
			break
		}
	}

	// 对剩余字符：查表获取索引，result = result * 58 + index
	for _, b := range input[leadingOnes:] {
		index := bytes.IndexByte(b58Alphabet, b)
		if index == -1 {
			panic("invalid Base58 character")
		}
		result.Mul(result, base)
		result.Add(result, big.NewInt(int64(index)))
	}

	// 将 result 转为字节，前面补零字节
	decoded := result.Bytes()
	for i := 0; i < leadingOnes; i++ {
		decoded = append([]byte{0x00}, decoded...)
	}

	return decoded
}

var _ = bytes.IndexByte
