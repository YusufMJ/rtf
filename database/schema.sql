CREATE TABLE IF NOT EXISTS users (
    "id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    "nick" TEXT,
    "first_name" TEXT,
    "last_name" TEXT,
    "email" TEXT,
    "age" INTEGER,
    "gender" TEXT,
    "password" TEXT
);

CREATE TABLE IF NOT EXISTS posts (
    "id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    "post_title" TEXT,
    "post_content" TEXT
);
