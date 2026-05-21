package model

import "time"

// Media 记录上传的媒体文件信息
type Media struct {
	ID         uint   `gorm:"primarykey" json:"id"`
	Filename   string `json:"filename"`
	URL        string `json:"url"`
	MimeType   string `json:"mime_type"`
	Size       int64  `json:"size"`
	UploadedBy *uint  `json:"uploaded_by"`
	CreatedAt  time.Time `json:"created_at"`
}

func (Media) TableName() string { return "media" }
