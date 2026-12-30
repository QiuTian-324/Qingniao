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
-- 会话与消息（P1/P2，由 AutoMigrate 同步字段）
-- ----------------------------
CREATE TABLE IF NOT EXISTS `conversations` (
  `id`           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `type`         TINYINT         NOT NULL DEFAULT 1 COMMENT '1 单聊 2 群聊',
  `name`         VARCHAR(64)     NOT NULL DEFAULT '',
  `avatar`       VARCHAR(255)    NOT NULL DEFAULT '',
  `owner_id`     BIGINT UNSIGNED NULL,
  `last_msg_id`  BIGINT UNSIGNED NULL,
  `last_msg_at`  DATETIME(3)     NULL,
  `last_msg_seq` BIGINT UNSIGNED NOT NULL DEFAULT 0,
  `created_at`   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_conv_last_msg` (`last_msg_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='会话';

CREATE TABLE IF NOT EXISTS `conversation_members` (
  `id`               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `conversation_id`  BIGINT UNSIGNED NOT NULL,
  `user_id`          BIGINT UNSIGNED NOT NULL,
  `role`             TINYINT         NOT NULL DEFAULT 0 COMMENT '0 普通 1 群主 2 管理员',
  `unread_count`     INT             NOT NULL DEFAULT 0,
  `last_read_msg_id` BIGINT UNSIGNED NULL,
  `last_read_seq`    BIGINT UNSIGNED NOT NULL DEFAULT 0,
  `mute`             TINYINT(1)      NOT NULL DEFAULT 0,
  `pinned`           TINYINT(1)      NOT NULL DEFAULT 0,
  `draft`            VARCHAR(500)    NOT NULL DEFAULT '',
  `joined_at`        DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `left_at`          DATETIME(3)     NULL,
  `created_at`       DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`       DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_conv_user` (`conversation_id`, `user_id`),
  KEY `idx_user_conv` (`user_id`, `conversation_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='会话成员';

CREATE TABLE IF NOT EXISTS `messages` (
  `id`              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `conversation_id` BIGINT UNSIGNED NOT NULL,
  `sender_id`       BIGINT UNSIGNED NOT NULL,
  `client_msg_id`   VARCHAR(64)     NOT NULL,
  `seq`             BIGINT UNSIGNED NOT NULL DEFAULT 0,
  `msg_type`        TINYINT         NOT NULL DEFAULT 1 COMMENT '1 文本 2 图片 3 文件 4 语音 5 系统 6 分享卡',
  `content`         TEXT            NOT NULL,
  `extra`           JSON            NULL,
  `reply_to`        BIGINT UNSIGNED NULL,
  `status`          TINYINT         NOT NULL DEFAULT 1 COMMENT '0 已撤回 1 正常 2 审核中',
  `created_at`      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_conv_client_msg` (`conversation_id`, `client_msg_id`),
  KEY `idx_conv_seq` (`conversation_id`, `seq`),
  KEY `idx_conv_created` (`conversation_id`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='消息';

CREATE TABLE IF NOT EXISTS `files` (
  `id`         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `hash`       VARCHAR(64)     NOT NULL COMMENT 'SHA-256 内容哈希',
  `path`       VARCHAR(255)    NOT NULL,
  `thumb_path` VARCHAR(255)    NOT NULL DEFAULT '',
  `size`       BIGINT          NOT NULL DEFAULT 0,
  `mime`       VARCHAR(64)     NOT NULL DEFAULT '',
  `kind`       TINYINT         NOT NULL DEFAULT 2 COMMENT '1 图片 2 文件 3 语音',
  `width`      INT             NOT NULL DEFAULT 0,
  `height`     INT             NOT NULL DEFAULT 0,
  `duration`   INT             NOT NULL DEFAULT 0,
  `ref_count`  INT             NOT NULL DEFAULT 0,
  `created_at` DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_hash` (`hash`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='去重文件';

CREATE TABLE IF NOT EXISTS `message_deletions` (
  `id`         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `message_id` BIGINT UNSIGNED NOT NULL,
  `user_id`    BIGINT UNSIGNED NOT NULL,
  `created_at` DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_msg_user` (`message_id`, `user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='单方消息删除记录';

CREATE TABLE IF NOT EXISTS `moments` (
  `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `author_id`     BIGINT UNSIGNED NOT NULL,
  `content`       TEXT            NOT NULL,
  `media`         JSON            NULL COMMENT '图片 hash 数组，最多 9 张',
  `visibility`    TINYINT         NOT NULL DEFAULT 0 COMMENT '0 公开 1 私密 2 部分可见 3 不给谁看',
  `visible_users` JSON            NULL COMMENT '内部 user_id 数组，配合 visibility=2/3',
  `like_count`    INT             NOT NULL DEFAULT 0,
  `comment_count` INT             NOT NULL DEFAULT 0,
  `created_at`    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_moment_author` (`author_id`),
  KEY `idx_moment_visibility` (`visibility`),
  KEY `idx_moment_created` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='朋友圈动态';

CREATE TABLE IF NOT EXISTS `moment_likes` (
  `id`         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `moment_id`  BIGINT UNSIGNED NOT NULL,
  `user_id`    BIGINT UNSIGNED NOT NULL,
  `created_at` DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_moment_like_user` (`moment_id`, `user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='朋友圈点赞';

CREATE TABLE IF NOT EXISTS `moment_comments` (
  `id`         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `moment_id`  BIGINT UNSIGNED NOT NULL,
  `user_id`    BIGINT UNSIGNED NOT NULL,
  `reply_to`   BIGINT UNSIGNED NULL COMMENT '被回复的评论 id',
  `content`    VARCHAR(500)    NOT NULL,
  `created_at` DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_moment_comment` (`moment_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='朋友圈评论';

CREATE TABLE IF NOT EXISTS `ai_conversations` (
  `id`              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id`         BIGINT UNSIGNED NOT NULL,
  `title`           VARCHAR(120)    NOT NULL DEFAULT '新对话',
  `model`           VARCHAR(80)     NOT NULL DEFAULT '',
  `last_message_at` DATETIME(3)     NULL,
  `created_at`      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at`      DATETIME(3)     NULL,
  PRIMARY KEY (`id`),
  KEY `idx_ai_conv_user` (`user_id`),
  KEY `idx_ai_conversations_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='AI 助手会话';

CREATE TABLE IF NOT EXISTS `ai_messages` (
  `id`                BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `conversation_id`   BIGINT UNSIGNED NOT NULL,
  `user_id`           BIGINT UNSIGNED NOT NULL,
  `role`              VARCHAR(16)     NOT NULL COMMENT 'user / assistant',
  `kind`              VARCHAR(16)     NOT NULL DEFAULT 'text' COMMENT 'text / image',
  `content`           LONGTEXT        NULL,
  `reasoning`         LONGTEXT        NULL COMMENT '深度思考的思维链',
  `model`             VARCHAR(80)     NOT NULL DEFAULT '',
  `images`            JSON            NULL COMMENT '图片数组：[{hash,url,thumbUrl,width,height}]',
  `status`            VARCHAR(16)     NOT NULL DEFAULT 'ok' COMMENT 'ok / partial / error',
  `prompt_tokens`     INT             NOT NULL DEFAULT 0,
  `completion_tokens` INT             NOT NULL DEFAULT 0,
  `created_at`        DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`        DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_ai_msg_conv` (`conversation_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='AI 助手消息';

CREATE TABLE IF NOT EXISTS `user_settings` (
  `user_id`      BIGINT UNSIGNED NOT NULL,
  `notify_json`  JSON            NULL,
  `theme`        VARCHAR(16)     NOT NULL DEFAULT 'light',
  `shortcut_json` JSON           NULL,
  `created_at`   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户偏好';
