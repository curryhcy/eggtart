package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha1"
	"encoding/hex"

	"golang.org/x/crypto/bcrypt"
)

// HashPassword 加密密码
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword 验证密码
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// 天润要的密码必须加密
func Encrypt(plainText, password string) string {
	if password == "" {
		password = ""
	}

	// 1️⃣ 根据密码生成 16 字节密钥（模拟 Java SecureRandom SHA1PRNG）
	key := generateKey(password)

	// 2️⃣ 创建 AES 块
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}

	// 3️⃣ 明文补齐到 block size（AES block size = 16）
	data := pkcs5Padding([]byte(plainText), block.BlockSize())

	// 4️⃣ ECB 加密
	encrypted := ecbEncrypt(block, data)

	// 5️⃣ 转 hex
	return hex.EncodeToString(encrypted)
}

// 生成 16 字节 AES key（模拟 Java KeyGenerator + SHA1PRNG）
func generateKey(password string) []byte {
	h := sha1.New()
	h.Write([]byte(password))
	hash := h.Sum(nil)
	return hash[:16] // 取前16字节作为 AES-128 key
}

// PKCS5 填充
func pkcs5Padding(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padtext := make([]byte, padding)
	for i := range padtext {
		padtext[i] = byte(padding)
	}
	return append(data, padtext...)
}

// ECB 加密（AES block cipher）
func ecbEncrypt(block cipher.Block, data []byte) []byte {
	if len(data)%block.BlockSize() != 0 {
		panic("plaintext is not a multiple of the block size")
	}
	encrypted := make([]byte, len(data))
	for start := 0; start < len(data); start += block.BlockSize() {
		block.Encrypt(encrypted[start:start+block.BlockSize()], data[start:start+block.BlockSize()])
	}
	return encrypted
}
