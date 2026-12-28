DROP TABLE IF EXISTS task_item;
CREATE TABLE task_item (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME,
    project_id INTEGER,
    title TEXT,
    content TEXT,
    complete INTEGER,
    start_date INTEGER,
    user_id INTEGER,
    status TEXT
);

DROP TABLE IF EXISTS project;
CREATE TABLE project (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME,
    name TEXT,
    inveite_code TEXT,
    user_id INTEGER
);

CREATE TABLE IF NOT EXISTS chat (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NULL,
    name TEXT,
    content TEXT,
    user_id INTEGER
);

CREATE TABLE IF NOT EXISTS chat_post (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NULL,
    chat_id INTEGER,
    user_id INTEGER,
    title TEXT,
    body TEXT
);

CREATE TABLE IF NOT EXISTS thread (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NULL,
    chat_id INTEGER,
    chat_post_id INTEGER,
    user_id INTEGER,
    title TEXT,
    body TEXT
);

CREATE TABLE IF NOT EXISTS Book_mark (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NULL,
    chat_id INTEGER,
    chat_post_id INTEGER,
    user_id INTEGER
);

CREATE TABLE IF NOT EXISTS user (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NULL,
    password TEXT NOT NULL,
    email TEXT NOT NULL,
    name TEXT
);
CREATE UNIQUE INDEX user_email_key ON user(email);

CREATE TABLE IF NOT EXISTS todos (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
