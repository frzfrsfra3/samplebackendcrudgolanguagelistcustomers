CREATE TABLE IF NOT EXISTS streams (
    id INT AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(255),
    slug VARCHAR(255) UNIQUE,
    profile_id INT NULL,                              -- changed from INT UNSIGNED
    source_url TEXT NULL,
    source_type VARCHAR(20) DEFAULT 'hls',
    status VARCHAR(20) DEFAULT 'inactive',
    created_by INT NULL,                              -- changed from INT UNSIGNED
    pid INT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (profile_id) REFERENCES tv_profiles(id),
    FOREIGN KEY (created_by) REFERENCES users(id)
);