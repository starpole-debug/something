CREATE TABLE IF NOT EXISTS roles (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    subtitle TEXT,
    avatar TEXT,
    description TEXT,
    badges TEXT[],
    profile TEXT,
    examples TEXT,
    sessions TEXT DEFAULT '0',
    rating TEXT DEFAULT '0',
    trending TEXT DEFAULT '0'
);

CREATE TABLE IF NOT EXISTS favorite_roles (
    role_id TEXT REFERENCES roles(id),
    user_id TEXT NOT NULL,
    PRIMARY KEY (role_id, user_id)
);

CREATE TABLE IF NOT EXISTS chat_sessions (
    id TEXT PRIMARY KEY,
    role_id TEXT REFERENCES roles(id),
    mode TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS knowledge_base (
    doc_id TEXT PRIMARY KEY,
    content TEXT,
    embedding vector(1536)
);
