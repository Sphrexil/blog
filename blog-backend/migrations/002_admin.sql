-- +goose Up
-- ============================================
-- media 表 — 后台媒体文件记录
-- ============================================
CREATE TABLE IF NOT EXISTS media (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    filename    TEXT NOT NULL,
    url         TEXT NOT NULL,
    mime_type   TEXT NOT NULL DEFAULT 'image/png',
    size        INTEGER NOT NULL DEFAULT 0,
    uploaded_by INTEGER,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- ============================================
-- settings 表 — 站点配置 KV 存储（单行更新模式）
-- ============================================
CREATE TABLE IF NOT EXISTS settings (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    site_name       TEXT    NOT NULL DEFAULT '星光夢幻ノ手帳',
    site_desc       TEXT    NOT NULL DEFAULT '',
    danmaku_enabled INTEGER NOT NULL DEFAULT 0,
    kanban_enabled  INTEGER NOT NULL DEFAULT 1,
    comment_review  INTEGER NOT NULL DEFAULT 1,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 初始化一行默认设置（不存在才插入）
INSERT INTO settings (id, site_name, site_desc, danmaku_enabled, kanban_enabled, comment_review)
SELECT 1, '星光夢幻ノ手帳', '', 0, 1, 1
WHERE NOT EXISTS (SELECT 1 FROM settings WHERE id = 1);

-- ============================================
-- 辅助索引
-- ============================================
CREATE INDEX IF NOT EXISTS idx_comments_status  ON comments(status);
CREATE INDEX IF NOT EXISTS idx_comments_article ON comments(article_id);
CREATE INDEX IF NOT EXISTS idx_media_uploaded   ON media(uploaded_by);
CREATE INDEX IF NOT EXISTS idx_media_created    ON media(created_at);

-- +goose Down
DROP TABLE IF EXISTS media;
DROP TABLE IF EXISTS settings;
