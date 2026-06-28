package model

import (
	"time"
)

// User 用户表模型
type User struct {
	Id          int64     `db:"id"`          // 用户ID
	Username    string    `db:"username"`    // 用户名
	Password    string    `db:"password"`    // 密码
	Email       string    `db:"email"`       // 邮箱
	CreatedAt   time.Time `db:"created_at"`  // 创建时间
	MemberLevel int64     `db:"member_level"` // 会员等级
}