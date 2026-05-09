CREATE TABLE IF NOT EXISTS tv (
    id INT AUTO_INCREMENT PRIMARY KEY,
    first_name VARCHAR(255),
    last_name VARCHAR(255),
    username VARCHAR(255) UNIQUE,
    password VARCHAR(255),
    phone_number VARCHAR(50),
    profile_id INT,                                   -- changed from INT UNSIGNED
    expired_date DATE,
    mac_address VARCHAR(50) NULL,
    device_number VARCHAR(50) NULL,
    status TINYINT DEFAULT 1,
    activate_status VARCHAR(20) DEFAULT 'pending',
    activated_date DATE NULL,
    last_activation_data TEXT NULL,
    stream_token VARCHAR(64) UNIQUE NULL,
    activated_by_id INT NULL,                        -- changed from INT UNSIGNED
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (profile_id) REFERENCES tv_profiles(id),
    FOREIGN KEY (activated_by_id) REFERENCES users(id)
);