CREATE TABLE IF NOT EXISTS `department_login_ip_configs` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `department_id` bigint unsigned NOT NULL COMMENT '部门ID',
  `ip_list` text NOT NULL COMMENT '允许登录的IP列表，英文逗号分隔',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `is_deleted` tinyint(1) NOT NULL DEFAULT 0 COMMENT '软删除标志：0-未删除，1-已删除',
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_department_login_ip_department` (`department_id`),
  KEY `idx_department_login_ip_deleted` (`is_deleted`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='部门登录IP配置';
