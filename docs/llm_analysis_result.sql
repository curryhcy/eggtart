CREATE TABLE IF NOT EXISTS `t_llm_analysis_result` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `cno` varchar(64) DEFAULT NULL COMMENT '座席号',
  `sentence_begin_timestamp` bigint NOT NULL DEFAULT 0 COMMENT '句子开始时间戳(毫秒)',
  `monitor_side` tinyint NOT NULL DEFAULT 0 COMMENT '监控方',
  `main_unique_id` varchar(128) DEFAULT NULL COMMENT '主通话ID',
  `text` text COMMENT '转写文本',
  `hit` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否命中',
  `category` varchar(64) DEFAULT NULL COMMENT '命中分类',
  `sub_type` varchar(128) DEFAULT NULL COMMENT '具体子类型',
  `raw_body` longtext COMMENT '原始请求体',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_cno` (`cno`),
  KEY `idx_main_unique_id` (`main_unique_id`),
  KEY `idx_main_begin_ts` (`main_unique_id`, `sentence_begin_timestamp`),
  KEY `idx_hit` (`hit`),
  KEY `idx_category` (`category`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='LLM分析结果表';
