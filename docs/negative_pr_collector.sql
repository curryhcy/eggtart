CREATE TABLE IF NOT EXISTS `t_negative_pr_chat_cursor` (
  `chat_id` varchar(128) NOT NULL COMMENT '飞书群聊ID',
  `last_ts` bigint NOT NULL COMMENT '已扫描窗口右端时间戳，单位秒',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`chat_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='负面舆情群消息采集游标';

CREATE TABLE IF NOT EXISTS `t_negative_pr_seen_message` (
  `message_id` varchar(128) NOT NULL COMMENT '飞书消息ID',
  `chat_id` varchar(128) NOT NULL COMMENT '飞书群聊ID',
  `created_at_ts` bigint NOT NULL COMMENT '消息创建时间戳，单位秒',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`message_id`),
  KEY `idx_chat_id` (`chat_id`),
  KEY `idx_created_at_ts` (`created_at_ts`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='负面舆情群消息采集去重表';
