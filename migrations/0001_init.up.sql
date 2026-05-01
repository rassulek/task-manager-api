CREATE TABLE users (
id SERIAL PRIMARY KEY,
email TEXT UNIQUE,
password TEXT
);

CREATE TABLE boards (
id SERIAL PRIMARY KEY,
name TEXT,
user_id INT
);

CREATE TABLE tasks (
id SERIAL PRIMARY KEY,
title TEXT,
status TEXT,
deadline TIMESTAMP,
board_id INT
);

CREATE TABLE favorites (
id SERIAL PRIMARY KEY,
user_id INT,
task_id INT,
created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);