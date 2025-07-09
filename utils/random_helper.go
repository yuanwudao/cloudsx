// utils/random.go
package utils

import (
    crand "crypto/rand"
    "encoding/base64"
    "encoding/hex"
    "math/rand"
    "strings"
    "time"
)

// 常量定义不同场景的字符集
const (
    CharsetAlphanumeric        = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
    CharsetAlphabetic          = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
    CharsetNumeric             = "0123456789"
    CharsetURLFriendly         = "abcdefghijklmnopqrstuvwxyz0123456789-_"
    CharsetPasswordSpecial     = "!@#$%^&*()-_=+[]{}|;:'\",.<>/?"
    CharsetPasswordAlphanumeric = CharsetAlphanumeric + CharsetPasswordSpecial
)

// 初始化随机数种子
func init() {
    rand.Seed(time.Now().UnixNano())
}

// GenerateSecureRandomString 生成安全随机字符串（用于密码、令牌等）
func GenerateSecureRandomString(length int) (string, error) {
    bytesNeeded := (length * 3) / 4
    if (length*3)%4 != 0 {
        bytesNeeded++
    }
    
    randomBytes := make([]byte, bytesNeeded)
    _, err := crand.Read(randomBytes)
    if err != nil {
        return "", err
    }
    
    encoded := base64.RawURLEncoding.EncodeToString(randomBytes)
    return encoded[:length], nil
}

// GenerateRandomString 生成非安全随机字符串（用于测试、临时ID等）
func GenerateRandomString(length int, charset string) string {
    if charset == "" {
        charset = CharsetAlphanumeric
    }
    
    var sb strings.Builder
    sb.Grow(length)
    
    for i := 0; i < length; i++ {
        sb.WriteByte(charset[rand.Intn(len(charset))])
    }
    
    return sb.String()
}

// GenerateRandomDigits 生成纯数字随机字符串
func GenerateRandomDigits(length int) string {
    return GenerateRandomString(length, CharsetNumeric)
}

// GenerateUUIDv4 生成UUID版本4（随机UUID）
func GenerateUUIDv4() (string, error) {
    b := make([]byte, 16)
    _, err := rand.Read(b)
    if err != nil {
        return "", err
    }
    
    // 设置版本为4 (0100)
    b[6] = (b[6] & 0x0f) | 0x40
    // 设置变体为RFC 4122 (10xx)
    b[8] = (b[8] & 0x3f) | 0x80
    
    return hex.EncodeToString(b[:4]) + "-" +
           hex.EncodeToString(b[4:6]) + "-" +
           hex.EncodeToString(b[6:8]) + "-" +
           hex.EncodeToString(b[8:10]) + "-" +
           hex.EncodeToString(b[10:]), nil
}

// GenerateJWTSecret 生成适合JWT签名的安全随机密钥
// length: 密钥字节长度（建议HS256使用32字节，HS512使用64字节）
// 返回Base64编码的字符串
func GenerateJWTSecret(length int) (string, error) {
    if length <= 0 {
        length = 32 // 默认32字节（256位）
    }
    
    bytes := make([]byte, length)
    _, err := rand.Read(bytes)
    if err != nil {
        return "", err
    }
    
    // 使用RawURLEncoding避免特殊字符（如+/=）
    return base64.RawURLEncoding.EncodeToString(bytes), nil
}

// GenerateReadableSecret 生成易读但安全的密钥（适合配置文件）
// length: 密钥字符长度
// 返回包含字母、数字和特殊字符的随机字符串
func GenerateReadableSecret(length int) string {
    if length <= 0 {
        length = 32 // 默认32字符
    }
    
    return GenerateRandomString(length, CharsetPasswordAlphanumeric)
}