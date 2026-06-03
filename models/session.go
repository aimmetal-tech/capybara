package models

type Session struct {
	ID        string `gorm:"primaryKey"`
	Title     string `gorm:"size:255"`
	CreatedAt int64  `gorm:"autoCreateTime"`
	UpdatedAt int64  `gorm:"autoUpdateTime"`
}

type Message struct {
	ID        uint   `gorm:"primaryKey;autoIncrement"`
	SessionID string `gorm:"index"`
	CreatedAt int64  `gorm:"autoCreateTime"`
	Role      string `gorm:"size:32"`
	Content   string `gorm:"type:text"`
}
