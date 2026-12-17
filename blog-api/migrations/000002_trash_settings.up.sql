-- 回收站（文章软删除）与站点设置
ALTER TABLE posts ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;
CREATE INDEX IF NOT EXISTS idx_posts_deleted_at ON posts (deleted_at);

CREATE TABLE IF NOT EXISTS site_settings (
    key        VARCHAR(64) PRIMARY KEY,
    value      TEXT        NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ DEFAULT now()
);
