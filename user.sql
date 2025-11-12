-- Tạo database (nếu chưa tồn tại)
CREATE DATABASE IF NOT EXISTS demo_db;
USE demo_db;

-- Tạo bảng users
CREATE TABLE IF NOT EXISTS users (
    id INT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    dob DATE,
    avatar VARCHAR(500),
    created_at TIMESTAMP NULL DEFAULT NULL,
    updated_at TIMESTAMP NULL DEFAULT NULL,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    
    INDEX idx_email (email),
    INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Chèn dữ liệu mẫu
INSERT INTO users (name, email, password, dob, avatar, created_at, updated_at) VALUES
('John Doe', 'john.doe@example.com', '$2a$10$abc123', '1990-05-15', 'avatars/john.png', NOW(), NOW()),
('Jane Smith', 'jane.smith@example.com', '$2a$10$def456', '1985-08-22', 'avatars/jane.png', NOW(), NOW()),
('Bob Johnson', 'bob.johnson@example.com', '$2a$10$ghi789', '1992-12-01', 'avatars/bob.png', NOW(), NOW()),
('Alice Brown', 'alice.brown@example.com', '$2a$10$jkl012', '1988-03-30', NULL, NOW(), NOW()),
('Charlie Wilson', 'charlie.wilson@example.com', '$2a$10$mno345', '1995-07-18', 'avatars/charlie.png', NOW(), NOW());

-- Xem dữ liệu đã chèn
SELECT * FROM users;