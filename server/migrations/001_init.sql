-- ============================================================
-- IM Office 初始化脚本（MySQL 8.0）
-- 说明：服务端 AutoMigrate 会自动建表，本脚本用于「手动建库」或 DBA 审核
-- ============================================================

CREATE DATABASE IF NOT EXISTS `im_office`
  DEFAULT CHARACTER SET utf8mb4
  COLLATE utf8mb4_0900_ai_ci;

USE `im_office`;

-- ----------------------------
-- 用户表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `users` (
  `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `uid`           VARCHAR(16)     NOT NULL COMMENT '对外唯一号，如 u_7k2qf9',
  `username`      VARCHAR(32)     NOT NULL COMMENT '登录名',
  `email`         VARCHAR(128)    NULL COMMENT '邮箱',
  `phone`         VARCHAR(20)     NULL COMMENT '手机号',
  `password_hash` VARCHAR(72)     NOT NULL COMMENT 'bcrypt',
  `nickname`      VARCHAR(32)     NOT NULL COMMENT '显示名',
  `avatar`        VARCHAR(255)    NOT NULL DEFAULT '' COMMENT '头像 URL',
  `gender`        TINYINT         NOT NULL DEFAULT 0 COMMENT '0 未知 1 男 2 女',
  `signature`     VARCHAR(140)    NOT NULL DEFAULT '' COMMENT '个性签名',
  `region`        VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '地区',
  `status`        TINYINT         NOT NULL DEFAULT 0 COMMENT '0 正常 1 禁用',
  `last_login_at` DATETIME        NULL,
  `created_at`    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at`    DATETIME(3)     NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_users_uid` (`uid`),
  UNIQUE KEY `uk_users_username` (`username`),
  UNIQUE KEY `uk_users_email` (`email`),
  UNIQUE KEY `uk_users_phone` (`phone`),
  KEY `idx_users_nickname` (`nickname`),
  KEY `idx_users_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户';

-- ----------------------------
-- 好友关系（双向双行）
-- ----------------------------
CREATE TABLE IF NOT EXISTS `friendships` (
  `id`         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id`    BIGINT UNSIGNED NOT NULL COMMENT '归属人',
  `friend_id`  BIGINT UNSIGNED NOT NULL COMMENT '对方',
  `remark`     VARCHAR(32)     NOT NULL DEFAULT '' COMMENT '我给对方设的备注',
  `group_name` VARCHAR(32)     NOT NULL DEFAULT '我的好友' COMMENT '分组',
  `is_star`    TINYINT(1)      NOT NULL DEFAULT 0 COMMENT '星标',
  `status`     TINYINT         NOT NULL DEFAULT 1 COMMENT '1 正常 2 拉黑',
  `created_at` DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` DATETIME(3)     NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_friend_pair` (`user_id`, `friend_id`),
  KEY `idx_friend_group` (`group_name`),
  KEY `idx_friendships_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='好友关系';

-- ----------------------------
-- 好友自定义分组（默认分组「我的好友」不落表）
-- ----------------------------
CREATE TABLE IF NOT EXISTS `friend_groups` (
  `id`         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id`    BIGINT UNSIGNED NOT NULL COMMENT '归属人',
  `name`       VARCHAR(32)     NOT NULL COMMENT '分组名',
  `sort`       INT             NOT NULL DEFAULT 0 COMMENT '排序，越小越靠前',
  `created_at` DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_group_name` (`user_id`, `name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='好友分组';

-- ----------------------------
-- 好友申请
-- ----------------------------
CREATE TABLE IF NOT EXISTS `friend_requests` (
  `id`           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `from_user_id` BIGINT UNSIGNED NOT NULL COMMENT '申请人',
  `to_user_id`   BIGINT UNSIGNED NOT NULL COMMENT '被申请人',
  `message`      VARCHAR(140)    NOT NULL DEFAULT '' COMMENT '验证消息',
  `remark`       VARCHAR(32)     NOT NULL DEFAULT '' COMMENT '申请人建议的备注',
  `source`       VARCHAR(16)     NOT NULL DEFAULT 'search',
  `status`       TINYINT         NOT NULL DEFAULT 0 COMMENT '0 待处理 1 同意 2 拒绝 3 撤销 4 过期',
  `handled_at`   DATETIME(3)     NULL,
  `created_at`   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_req_from` (`from_user_id`, `status`),
  KEY `idx_req_to` (`to_user_id`, `status`),
  KEY `idx_req_pair` (`from_user_id`, `to_user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='好友申请';

-- ----------------------------
-- P1 预留：会话与消息（本期不建接口，先占位便于后续迭代）
-- ----------------------------
CREATE TABLE IF NOT EXISTS `conversations` (
  `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `type`        TINYINT         NOT NULL DEFAULT 1 COMMENT '1 单聊 2 群聊',
  `name`        VARCHAR(64)     NOT NULL DEFAULT '',
  `avatar`      VARCHAR(255)    NOT NULL DEFAULT '',
  `owner_id`    BIGINT UNSIGNED NOT NULL DEFAULT 0,
  `last_msg_id` BIGINT UNSIGNED NOT NULL DEFAULT 0,
  `last_msg_at` DATETIME(3)     NULL,
  `created_at`  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_conv_last_msg` (`last_msg_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='会话';

CREATE TABLE IF NOT EXISTS `conversation_members` (
  `id`                BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `conversation_id`   BIGINT UNSIGNED NOT NULL,
  `user_id`           BIGINT UNSIGNED NOT NULL,
  `unread_count`      INT             NOT NULL DEFAULT 0,
  `last_read_msg_id`  BIGINT UNSIGNED NOT NULL DEFAULT 0,
  `mute`              TINYINT(1)      NOT NULL DEFAULT 0,
  `pinned`            TINYINT(1)      NOT NULL DEFAULT 0,
  `created_at`        DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`        DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_conv_user` (`conversation_id`, `user_id`),
  KEY `idx_member_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='会话成员';

CREATE TABLE IF NOT EXISTS `messages` (
  `id`              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `conversation_id` BIGINT UNSIGNED NOT NULL,
  `sender_id`       BIGINT UNSIGNED NOT NULL,
  `msg_type`        TINYINT         NOT NULL DEFAULT 1 COMMENT '1 文本 2 图片 3 文件 4 系统',
  `content`         TEXT            NOT NULL,
  `extra`           JSON            NULL,
  `status`          TINYINT         NOT NULL DEFAULT 0 COMMENT '0 正常 1 已撤回 2 已删除',
  `created_at`      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_msg_conv` (`conversation_id`, `id`),
  KEY `idx_msg_sender` (`sender_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='消息';

CREATE TABLE IF NOT EXISTS `user_settings` (
  `user_id`      BIGINT UNSIGNED NOT NULL,
  `notify_json`  JSON            NULL,
  `theme`        VARCHAR(16)     NOT NULL DEFAULT 'light',
  `shortcut_json` JSON           NULL,
  `created_at`   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户偏好';
