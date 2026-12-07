package utlis

import (
	"crypto/rand"
	"encoding/hex"
)

// RandomHex 将 n 个密码学随机字节编码为 2*n 个小写十六进制字符。n 必须非负。
func RandomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
