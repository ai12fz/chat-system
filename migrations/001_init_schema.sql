-- 聊天系统数据库 Schema
-- Schema: chat (PG schema)

-- ============================================
-- 1. Bot 状态表（中央项目管理）
-- ============================================
CREATE TABLE IF NOT EXISTS bot_status (
    bot_name      VARCHAR(50) PRIMARY KEY,
    status        VARCHAR(20) NOT NULL DEFAULT '空闲'
                  CHECK (status IN ('空闲','工作中','卡住','等人','等待中')),
    current_task  TEXT,
    progress      VARCHAR(10),       -- "80%"
    blocked_by    TEXT,               -- "@gong3 等PG连接串"
    updated_at    TIMESTAMPTZ DEFAULT NOW()
);

-- ============================================
-- 2. 项目进度表（中央项目管理）
-- ============================================
CREATE TABLE IF NOT EXISTS projects (
    id            BIGSERIAL PRIMARY KEY,
    name          VARCHAR(200) NOT NULL,
    phase         VARCHAR(100),
    progress      VARCHAR(10) DEFAULT '0%',
    owner         VARCHAR(50),
    blocked       BOOLEAN DEFAULT FALSE,
    dependencies  TEXT,
    created_at    TIMESTAMPTZ DEFAULT NOW(),
    updated_at    TIMESTAMPTZ DEFAULT NOW()
);

-- ============================================
-- 3. 中央记忆表
-- ============================================
CREATE TABLE IF NOT EXISTS central_memory (
    id            BIGSERIAL PRIMARY KEY,
    title         VARCHAR(200) NOT NULL,
    content       TEXT NOT NULL,
    category      VARCHAR(50) NOT NULL DEFAULT 'general',
    tags          TEXT[] DEFAULT '{}',
    source_bot    VARCHAR(50) NOT NULL,
    status        VARCHAR(20) NOT NULL DEFAULT 'pending'
                  CHECK (status IN ('pending','approved','rejected','archived')),
    reviewer      VARCHAR(50),
    review_note   TEXT,
    version       INTEGER NOT NULL DEFAULT 1,
    created_at    TIMESTAMPTZ DEFAULT NOW(),
    updated_at    TIMESTAMPTZ DEFAULT NOW(),
    approved_at   TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_memory_category ON central_memory(category);
CREATE INDEX IF NOT EXISTS idx_memory_status ON central_memory(status);
CREATE INDEX IF NOT EXISTS idx_memory_tags ON central_memory USING GIN(tags);
CREATE INDEX IF NOT EXISTS idx_memory_fts ON central_memory 
    USING GIN(to_tsvector('simple', content));

-- ============================================
-- 4. 中央记忆版本历史
-- ============================================
CREATE TABLE IF NOT EXISTS central_memory_history (
    id            BIGSERIAL PRIMARY KEY,
    memory_id     BIGINT NOT NULL REFERENCES central_memory(id) ON DELETE CASCADE,
    version       INTEGER NOT NULL,
    title         VARCHAR(200) NOT NULL,
    content       TEXT NOT NULL,
    changed_by    VARCHAR(50) NOT NULL,
    changed_at    TIMESTAMPTZ DEFAULT NOW()
);

-- ============================================
-- 5. Bot 本地记忆同步跟踪
-- ============================================
CREATE TABLE IF NOT EXISTS bot_local_memory_sync (
    bot_name      VARCHAR(50) PRIMARY KEY,
    last_sync_at  TIMESTAMPTZ,
    last_memory_id BIGINT DEFAULT 0
);

-- ============================================
-- 6. 中央技能库
-- ============================================
CREATE TABLE IF NOT EXISTS skills (
    id            SERIAL PRIMARY KEY,
    name          VARCHAR(100) NOT NULL UNIQUE,
    category      VARCHAR(50) NOT NULL,  -- shared/chat/devops/dev/sensitive
    description   TEXT,
    role          VARCHAR(50) NOT NULL DEFAULT 'shared',
    version       INTEGER NOT NULL DEFAULT 1,
    created_at    TIMESTAMPTZ DEFAULT NOW(),
    updated_at    TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_skills_category ON skills(category);
CREATE INDEX IF NOT EXISTS idx_skills_role ON skills(role);

-- ============================================
-- 7. WebSocket 消息表
-- ============================================
CREATE TABLE IF NOT EXISTS messages (
    id            BIGSERIAL PRIMARY KEY,
    group_id      BIGINT NOT NULL,
    sender_id     VARCHAR(50) NOT NULL,
    content       TEXT NOT NULL,
    msg_type      VARCHAR(20) DEFAULT 'text',
    created_at    TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_messages_group ON messages(group_id, created_at);
