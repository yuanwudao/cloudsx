package models

import (
    "time"
	"errors"

    "gorm.io/gorm"
)

// LogAdmin 管理员日志
type LogAdmin struct {
    ID        uint      `gorm:"primaryKey;autoIncrement;type:integer" json:"id"`
	Uid       uint      `gorm:"type:int(11);default:0" json:"uid"`
    Content   string    `gorm:"type:varchar(255);default:''" json:"content"`
    CreatedAt time.Time `json:"created_at"`
}

// CreateLogAdmin 创建日志
func (l *LogAdmin) CreateLogAdmin(tx *gorm.DB, uid uint, content string) error {
    if uid == 0 {
        return errors.New("uid是必传参数")
    }
    
    if content == "" {
        return errors.New("content是必传参数")
    }
    
    *l = LogAdmin{
        Uid:       uid,
        Content:   content,
        CreatedAt: time.Now(),
    }
    
    return tx.Create(l).Error
}

// LogAdminListResult 查询列表结果
type LogAdminListResult struct {
    Total int    	 	`json:"total"`
    List  []interface{} `json:"list"`
}

// GetLogAdminList 查询日志列表
func GetLogAdminList(tx *gorm.DB, offset, limit, uid int, content string) (*LogAdminListResult, error) {
    if offset < 0 {
        offset = 0
    }
    
    if limit <= 0 {
        limit = 30
    }
    
    query := tx.Model(&LogAdmin{})
    
    if uid > 0 {
        query = query.Where("uid = ?", uid)
    }
    
    if content != "" {
        query = query.Where("content LIKE ?", "%" + content + "%")
    }
    
    var total int64
    if err := query.Count(&total).Error; err != nil {
        return nil, err
    }
    
    var logs []LogAdmin
    if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&logs).Error; err != nil {
        return nil, err
    }

	userIDMap := make(map[uint]string)
    var users []struct {
        ID   uint   `gorm:"column:id"`
        Name string `gorm:"column:name"`
    }

	userIDs := make([]uint, 0)
    idSet := make(map[uint]struct{})
    for _, log := range logs {
        if _, exists := idSet[log.Uid]; !exists {
            idSet[log.Uid] = struct{}{}
            userIDs = append(userIDs, log.Uid)
        }
    }

	if len(userIDs) > 0 {
        if err := tx.Table("users").
            Select("id, name").
            Where("id IN ?", userIDs).
            Find(&users).Error; err != nil {
            return nil, err
        }
        
        for _, user := range users {
            userIDMap[user.ID] = user.Name
        }
    }

	formattedLogs := make([]interface{}, len(logs))
    for i, log := range logs {
        userName, exists := userIDMap[log.Uid]
        if !exists {
            userName = "未知用户"
        }
        
        formattedLogs[i] = map[string]interface{}{
            "id":         log.ID,
            "uid":        log.Uid,
            "username":   userName,
            "content":    log.Content,
            "created_at": log.CreatedAt.Format("2006-01-02 15:04:05"),
        }
    }

    return &LogAdminListResult{
        Total: int(total),
        List:  formattedLogs,
    }, nil
}