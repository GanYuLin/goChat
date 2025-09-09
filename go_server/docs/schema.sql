-- Schema: 可直接导入的建表 SQL for mp_chat
-- 创建数据库并使用
CREATE DATABASE IF NOT EXISTS `mp_chat` DEFAULT CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci;
USE `mp_chat`;

-- ==================================================
-- 表：users
-- 存储用户信息
-- ==================================================
CREATE TABLE IF NOT EXISTS `users` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` VARCHAR(64) NOT NULL UNIQUE,
  `nickname` VARCHAR(64) NOT NULL,
  `email` VARCHAR(100),
  `phone` VARCHAR(32),
  `password_hash` VARCHAR(255) NOT NULL,
  `gender` TINYINT DEFAULT 0,
  `avatar_url` VARCHAR(255),
  `status` INT DEFAULT 0,
  `is_verified` TINYINT DEFAULT 0,
  `login_ip` VARCHAR(45),
  `last_login_time` INT,
  `created_time` INT,
  `updated_time` INT,
  `deleted_time` INT,
  PRIMARY KEY (`id`),
  INDEX `idx_user_userid` (`user_id`),
  INDEX `idx_user_nickname` (`nickname`),
  INDEX `idx_user_email` (`email`),
  INDEX `idx_user_phone` (`phone`),
  FULLTEXT INDEX `ft_idx_user_search` (`nickname`, `email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ==================================================
-- 表：conversations
-- 会话/会话元信息（单聊或群聊）
-- ==================================================
CREATE TABLE IF NOT EXISTS `conversations` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `type` ENUM('single','group') NOT NULL DEFAULT 'single',
  `title` VARCHAR(255),
  `owner_id` BIGINT UNSIGNED,
  `last_message_id` BIGINT UNSIGNED,
  `created_time` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  `updated_time` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  INDEX `idx_conv_type` (`type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ==================================================
-- 表：participants
-- 会话成员（包含单聊两方）
-- ==================================================
CREATE TABLE IF NOT EXISTS `participants` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `conversation_id` BIGINT UNSIGNED NOT NULL,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `role` TINYINT DEFAULT 0,
  `joined_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  `last_read_message_id` BIGINT UNSIGNED DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_conv_user` (`conversation_id`, `user_id`),
  INDEX `idx_part_conv` (`conversation_id`),
  INDEX `idx_part_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ==================================================
-- 表：messages
-- 存储消息正文与元数据
-- ==================================================
CREATE TABLE IF NOT EXISTS `messages` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `conversation_id` BIGINT UNSIGNED NOT NULL,
  `sender_id` BIGINT UNSIGNED NOT NULL,
  `type` ENUM('text','image','file','system') NOT NULL DEFAULT 'text',
  `content` TEXT,
  `status` ENUM('normal','revoked') DEFAULT 'normal',
  `extra` JSON DEFAULT NULL,
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  INDEX `idx_msg_conv_created` (`conversation_id`, `created_at`),
  INDEX `idx_msg_sender` (`sender_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ==================================================
-- 表：attachments
-- 附件元信息（单独表便于管理/清理）
-- ==================================================
CREATE TABLE IF NOT EXISTS `attachments` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `message_id` BIGINT UNSIGNED NOT NULL,
  `url` VARCHAR(1024) NOT NULL,
  `filename` VARCHAR(255),
  `mime` VARCHAR(128),
  `size` BIGINT UNSIGNED,
  PRIMARY KEY (`id`),
  INDEX `idx_attach_msg` (`message_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ==================================================
-- 表：message_receipts
-- 存储消息送达/已读状态（按用户/消息）
-- ==================================================
CREATE TABLE IF NOT EXISTS `message_receipts` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `message_id` BIGINT UNSIGNED NOT NULL,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `delivered_at` TIMESTAMP NULL DEFAULT NULL,
  `read_at` TIMESTAMP NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_msg_user` (`message_id`, `user_id`),
  INDEX `idx_receipt_msg` (`message_id`),
  INDEX `idx_receipt_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ==================================================
-- 表：friends
-- 好友 / 好友申请
-- ==================================================
CREATE TABLE IF NOT EXISTS `friends` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `friend_id` BIGINT UNSIGNED NOT NULL,
  `status` ENUM('pending','accepted','blocked') NOT NULL DEFAULT 'pending',
  `remark` VARCHAR(255),
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_friend_pair` (`user_id`, `friend_id`),
  INDEX `idx_friends_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ==================================================
-- 表：friend_requests
-- 好友请求记录（用于发送/接受/拒绝流程）
-- ==================================================
CREATE TABLE IF NOT EXISTS `friend_requests` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `from_user_id` BIGINT UNSIGNED NOT NULL,
  `to_user_id` BIGINT UNSIGNED NOT NULL,
  `message` VARCHAR(512),
  `status` ENUM('pending','accepted','rejected','ignored') NOT NULL DEFAULT 'pending',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  INDEX `idx_fr_from` (`from_user_id`),
  INDEX `idx_fr_to` (`to_user_id`),
  UNIQUE KEY `uniq_fr_pair` (`from_user_id`, `to_user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ==================================================
-- 表：devices
-- 存储用户多设备信息（可选，用于多端同步/推送）
-- ==================================================
CREATE TABLE IF NOT EXISTS `devices` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `device_id` VARCHAR(255) NOT NULL,
  `platform` VARCHAR(64),
  `last_seen_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_user_device` (`user_id`, `device_id`),
  INDEX `idx_device_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
-- ==================================================
-- 表：verification_codes
-- 存储用户手机验证码信息
-- ==================================================
CREATE TABLE verification_codes (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    phone_number VARCHAR(20) NOT NULL COMMENT '手机号',
    code VARCHAR(10) NOT NULL COMMENT '验证码',
    type ENUM('login', 'register') NOT NULL COMMENT '验证码类型',
    is_used BOOLEAN DEFAULT FALSE COMMENT '是否已使用',
    expires_at TIMESTAMP NOT NULL COMMENT '过期时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_phone_type (phone_number, type),
    INDEX idx_expires (expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
-- 说明：
-- messages 为主大表，生产环境建议按时间或 conversation 分区，或使用归档策略。
-- 对于会话列表的快速展示，可在 `conversations.last_message_id` 缓存最后一条消息并建立关联。
-- message_receipts 支持多设备与多端已读送达记录。
