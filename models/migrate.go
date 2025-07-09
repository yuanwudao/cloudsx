package models

import "gorm.io/gorm"

// Migrate 执行数据库迁移
func Migrate(db *gorm.DB) error {
    return db.AutoMigrate(
        &User{},
        &Monitor{},
        &LogAdmin{},
        &DBCredential{},
        &FTPUser{},
    )
}