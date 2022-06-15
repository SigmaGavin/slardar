package codecx

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
)

// B64Decode base64解码
func B64Decode(key string) (result string, err error) {
	data, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return
	}

	result = string(data)
	return
}

// MD5 获取字符串的md5
func MD5(s string) string {
	signByte := []byte(s)
	hash := md5.New()
	hash.Write(signByte)
	return hex.EncodeToString(hash.Sum(nil))
}
