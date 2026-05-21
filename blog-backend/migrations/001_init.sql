-- +goose Up
CREATE TABLE IF NOT EXISTS articles (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    title       TEXT NOT NULL,
    slug        TEXT NOT NULL UNIQUE,
    excerpt     TEXT,
    content     TEXT NOT NULL,
    category    TEXT NOT NULL DEFAULT 'life',
    cover       TEXT,
    status      TEXT NOT NULL DEFAULT 'published',
    view_count  INTEGER NOT NULL DEFAULT 0,
    like_count  INTEGER NOT NULL DEFAULT 0,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS comments (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    article_id   INTEGER NOT NULL,
    user_id      INTEGER,
    nickname     TEXT NOT NULL,
    avatar_color TEXT NOT NULL DEFAULT '#ff6b9d',
    content      TEXT NOT NULL,
    likes        INTEGER NOT NULL DEFAULT 0,
    status       TEXT NOT NULL DEFAULT 'approved',
    created_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (article_id) REFERENCES articles(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS users (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    username  TEXT NOT NULL UNIQUE,
    email     TEXT NOT NULL UNIQUE,
    password  TEXT NOT NULL,
    avatar_url TEXT,
    is_admin  BOOLEAN NOT NULL DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS likes (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    article_id INTEGER NOT NULL,
    user_id    INTEGER NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (article_id) REFERENCES articles(id) ON DELETE CASCADE,
    UNIQUE(article_id, user_id)
);

CREATE TABLE IF NOT EXISTS bookmarks (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    article_id INTEGER NOT NULL,
    user_id    INTEGER NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (article_id) REFERENCES articles(id) ON DELETE CASCADE,
    UNIQUE(article_id, user_id)
);

-- 插入默认管理员用户 (密码: admin123，⚠️ 生产环境必须修改)
INSERT INTO users (username, email, password, is_admin)
VALUES ('admin', 'admin@hoshizora.dev', 'admin123', 1);

-- 插入示例文章
INSERT INTO articles (title, slug, excerpt, content, category, status)
VALUES (
    '欢迎来到星光夢幻ノ手帳',
    'welcome-to-hoshizora',
    '这是一个用 Go + Astro 构建的二次元个人博客',
    '# 欢迎

这是我的个人博客「**星光夢幻ノ手帳**」。

在这里我会记录关于技术、动漫和生活的点点滴滴。',
    'life',
    'published'
);

INSERT INTO articles (title, slug, excerpt, content, category, status)
VALUES (
    'Hello World — 博客启动篇',
    'hello-world',
    '博客搭建的第一步',
    '这是我的第一篇文章。博客正在搭建中，更多内容敬请期待！',
    'tech',
    'published'
);