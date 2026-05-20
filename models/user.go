package models

import (
    "time"
	"errors"
	"encoding/hex"
	"crypto/md5"
	"fmt"
	"sync"

    "gorm.io/gorm"
	"github.com/dgrijalva/jwt-go"

	"github.com/nabin13862715183/cloudsx/config"
)

// User 用户模型
type User struct {
    ID        	uint    		`gorm:"primaryKey;autoIncrement;type:integer" json:"id"`
    Name      	string    		`gorm:"type:varchar(255);default:''" json:"name"`
    Password  	string    		`gorm:"type:varchar(255);default:''" json:"password"`
    CreatedAt 	time.Time 		`json:"created_at"`
    UpdatedAt 	time.Time 		`json:"updated_at"`
    DeletedAt   gorm.DeletedAt 	`gorm:"index"`
}

// CreateOrUpdateUser 创建或更新用户
func (u *User) CreateOrUpdateUser(tx *gorm.DB, id uint, name, password string) (*User, error) {
    if name == "" || password == "" {
        return nil, errors.New("用户名和密码是必需的")
    }

	cfg := config.Get()

	if cfg == nil || cfg.Salt == "" {
		return nil, errors.New("配置未加载或salt字段为空")
	}
    
    encryptedPassword := encryptPassword(password, cfg.Salt)
    
    if id > 0 {
		if err := tx.First(u, id).Error; err != nil {
			return nil, errors.New("用户不存在：" + err.Error())
		}
		
		u.Name = name
		u.Password = encryptedPassword
		u.UpdatedAt = time.Now()
		
		if err := tx.Save(u).Error; err != nil {
			return nil, errors.New("更新用户失败：" + err.Error())
		}
	} else {
		var count int64
		if err := tx.Model(User{}).Where("name = ?", name).Count(&count).Error; err != nil {
			return nil, errors.New("检查用户名失败：" + err.Error())
		}
		if count > 0 {
			return nil, errors.New("用户名已存在")
		}
		
		*u = User{
			Name:      name,
			Password:  encryptedPassword,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		
		if err := tx.Create(u).Error; err != nil {
			return nil, errors.New("创建用户失败：" + err.Error())
		}
	}

	return u, nil
}

// encryptPassword 密码加密：MD5(密码 + salt)
func encryptPassword(rawPassword, salt string) string {
	data := []byte(rawPassword + salt)
	hash := md5.Sum(data)
	
	return hex.EncodeToString(hash[:])
}

// DeleteUserByID 根据用户ID软删除用户
func (u *User) DeleteUserByID(tx *gorm.DB, userID uint) error {
    user := User{ID: userID}
    result := tx.Delete(&user)
    
    if result.Error != nil {
        return result.Error
    }
    
    if result.RowsAffected == 0 {
        return gorm.ErrRecordNotFound
    }
    
    return nil
}   

// GetUserByID 根据用户ID获取用户信息
func (u *User) GetUserByID(tx *gorm.DB, userID uint) (*User, error) {
	var user User
	if err := tx.First(&user, userID).Error; err != nil {
		return nil, fmt.Errorf("获取用户失败: %w", err)
	}
	return &user, nil
}

// JwtCustomClaims JWT自定义声明
type JwtCustomClaims struct {
	UserID uint `json:"user_id"`
	jwt.StandardClaims
}

// LoginResponse 登录响应结构
type LoginResponse struct {
    Token     string `json:"token"`      // JWT令牌
    ExpiresAt int64  `json:"expires_at"` // 过期时间戳
    UserID    uint   `json:"user_id"`    // 用户ID
    Username  string `json:"username"`   // 用户名
}

// LoginUserByAccount 用户登录，验证凭证并生成JWT
func LoginUserByAccount(tx *gorm.DB, name, password string) (*LoginResponse, error) {
	if name == "" || password == "" {
		return nil, errors.New("用户名和密码不能为空")
	}

	// 查询用户
	var user User
	if err := tx.Where("name = ?", name).First(&user).Error; err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 验证密码
	cfg := config.Get()
	if cfg == nil || cfg.Salt == "" {
		return nil, errors.New("配置未加载或salt字段为空")
	}
	
	encryptedPassword := encryptPassword(password, cfg.Salt)
	if encryptedPassword != user.Password {
		return nil, errors.New("用户名或密码错误")
	}

	expiresAt := time.Now().Add(time.Hour * 12).Unix()
	// 生成JWT
	claims := JwtCustomClaims{
		user.ID,
		jwt.StandardClaims{
			ExpiresAt: expiresAt,
			Issuer:    "cloudsx",
		},
	}

	// 创建token对象
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	
	// 生成签名字符串
	if cfg.JWTSecret == "" {
		return nil, errors.New("配置未加载或jwtSecret字段为空")
	}
	
	tokenString, err := token.SignedString([]byte(cfg.JWTSecret))
	if err != nil {
		return nil, fmt.Errorf("生成JWT失败: %w", err)
	}

	return &LoginResponse{
        Token:     tokenString,
        ExpiresAt: expiresAt,
        UserID:    user.ID,
        Username:  user.Name,
    }, nil
}

// LogoutUser 用户退出登录
// 注意：JWT是无状态的，服务端无法主动使令牌失效
// 这里实现一个简单的黑名单机制，实际项目可能需要使用Redis等存储
var tokenBlacklist sync.Map

func LogoutUser(tokenString string) error {
	if tokenString == "" {
		return errors.New("无效的token")
	}

	// 将token添加到黑名单
	tokenBlacklist.Store(tokenString, true)
	return nil
}

// VerifyToken 验证JWT有效性
func VerifyToken(tokenString string) (*JwtCustomClaims, error) {
	// 检查黑名单
	if _, blacklisted := tokenBlacklist.Load(tokenString); blacklisted {
		return nil, errors.New("已登出的token")
	}

	// 解析token
	token, err := jwt.ParseWithClaims(tokenString, &JwtCustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		cfg := config.Get()
		if cfg == nil || cfg.JWTSecret == "" {
			return nil, errors.New("配置未加载或jwtSecret字段为空")
		}
		return []byte(cfg.JWTSecret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("token验证失败: %w", err)
	}

	if claims, ok := token.Claims.(*JwtCustomClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("无效的token")
}

// GetUserByToken 通过JWT Token获取对应的用户信息
func (u *User) GetUserByToken(tx *gorm.DB, tokenString string) (*User, error) {
    // 1. 验证Token并解析出claims
    claims, err := VerifyToken(tokenString)
    if err != nil {
        return nil, fmt.Errorf("token无效或已过期: %w", err)
    }

    // 2. 根据Token中的UserID查询用户信息
    user, err := u.GetUserByID(tx, claims.UserID)
    if err != nil {
        return nil, fmt.Errorf("根据Token中的用户ID查询失败: %w", err)
    }

    return user, nil
}

// UserListResult 查询列表结果
type UserListResult struct {
    Total int    `json:"total"`
    List  []User `json:"list"`
}

// GetUserList 查询用户列表
func GetUserList(tx *gorm.DB, offset, limit int, name string) (*UserListResult, error) {
    if offset < 0 {
        offset = 0
    }
    
    if limit <= 0 {
        limit = 30
    }
    
    query := tx.Model(&User{})
    
    if name != "" {
        query = query.Where("name LIKE ?", "%" + name + "%")
    }
    
    var total int64
    if err := query.Count(&total).Error; err != nil {
        return nil, err
    }
    
    var users []User
    if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&users).Error; err != nil {
        return nil, err
    }
    
    // 返回结果
    return &UserListResult{
        Total: int(total),
        List:  users,
    }, nil
}