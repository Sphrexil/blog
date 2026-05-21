package service

import (
	"github.com/yourname/hoshizora-blog/internal/model"
	"github.com/yourname/hoshizora-blog/internal/repository"
)

// SettingsService 站点配置业务逻辑（单行 all-or-nothing 更新）
type SettingsService struct {
	repo repository.SettingsRepo
}

func NewSettingsService(repo repository.SettingsRepo) *SettingsService {
	return &SettingsService{repo: repo}
}

// defaultSetting is the fallback used when the settings row does not exist yet.
var defaultSetting = model.Setting{
	SiteName:       "星光夢幻ノ手帳",
	SiteDesc:       "一个二次元风格的个人博客",
	DanmakuEnabled: false,
	KanbanEnabled:  false,
	CommentReview:  false,
}

func (s *SettingsService) Get() (*model.Setting, error) {
	existing, err := s.repo.Get()
	if err != nil {
		// Auto-create default row on first access
		if err := s.repo.Create(&defaultSetting); err != nil {
			return nil, err
		}
		return &defaultSetting, nil
	}
	return existing, nil
}

func (s *SettingsService) Update(req *model.Setting) error {
	existing, err := s.repo.Get()
	if err != nil {
		// Row not found — create it from the request
		merged := defaultSetting
		if req.SiteName != "" {
			merged.SiteName = req.SiteName
		}
		if req.SiteDesc != "" {
			merged.SiteDesc = req.SiteDesc
		}
		merged.DanmakuEnabled = req.DanmakuEnabled
		merged.KanbanEnabled = req.KanbanEnabled
		merged.CommentReview = req.CommentReview
		return s.repo.Create(&merged)
	}
	// 仅覆盖非零值字段，支持部分更新
	if req.SiteName != "" {
		existing.SiteName = req.SiteName
	}
	if req.SiteDesc != "" {
		existing.SiteDesc = req.SiteDesc
	}
	existing.DanmakuEnabled = req.DanmakuEnabled
	existing.KanbanEnabled = req.KanbanEnabled
	existing.CommentReview = req.CommentReview
	return s.repo.Update(existing)
}
