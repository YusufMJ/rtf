PRAGMA foreign_keys = ON; 

CREATE TABLE IF NOT EXISTS users (
    "id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    "nick" TEXT,
    "first_name" TEXT,
    "last_name" TEXT,
    "email" TEXT,
    "age" INTEGER,
    "gender" TEXT,
    "password" TEXT,
    "session_id" TEXT UNIQUE
);

CREATE TABLE IF NOT EXISTS posts (
    "id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    "post_title" TEXT,
    "post_content" TEXT,
    "user_id" INTEGER NOT NULL,
    "created_at" DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY ("user_id") REFERENCES users("id") ON DELETE CASCADE

);

CREATE TABLE IF NOT EXISTS categories (
    "id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    "post_category" TEXT
);

CREATE TABLE IF NOT EXISTS post_cat_relation (
    "id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    "post_id" INTEGER NOT NULL,
    "category_id" INTEGER NOT NULL,
    FOREIGN KEY ("post_id") REFERENCES posts("id") ON DELETE CASCADE,
    FOREIGN KEY ("category_id") REFERENCES categories("id") ON DELETE CASCADE
);

INSERT INTO categories (post_category)
SELECT * FROM (
    SELECT 'general' AS post_category UNION ALL
    SELECT 'entertainment' UNION ALL
    SELECT 'education' UNION ALL
    SELECT 'sports'
) AS new_categories
WHERE NOT EXISTS (SELECT 1 FROM categories);


CREATE TABLE IF NOT EXISTS comments (
    "id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    "post_comment" TEXT,
    "user_id" INTEGER NOT NULL,
    "post_id" INTEGER NOT NULL,
    FOREIGN KEY ("user_id") REFERENCES users("id") ON DELETE CASCADE,
    FOREIGN KEY ("post_id") REFERENCES posts("id") ON DELETE CASCADE
);


CREATE TABLE IF NOT EXISTS messages (
    "id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    "sender" TEXT NOT NULL,
    "receiver" TEXT NOT NULL,
    "message" TEXT NOT NULL,
    "timestamp" DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY ("sender") REFERENCES users("nick") ON DELETE CASCADE,
    FOREIGN KEY ("receiver") REFERENCES users("nick") ON DELETE CASCADE
);
