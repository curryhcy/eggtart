CREATE TABLE IF NOT EXISTS `t_abnormal_login_ip` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `user_id` bigint unsigned NOT NULL COMMENT '用户ID',
  `username` varchar(64) NOT NULL DEFAULT '' COMMENT '登录账号',
  `agent_name` varchar(64) NOT NULL DEFAULT '' COMMENT '坐席姓名',
  `department_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '部门ID',
  `department_name` varchar(100) NOT NULL DEFAULT '' COMMENT '部门名称',
  `ip_address` varchar(64) NOT NULL DEFAULT '' COMMENT '异常IP地址',
  `ip_address_location` varchar(255) NOT NULL DEFAULT '' COMMENT 'IP归属地',
  `role_names` json NOT NULL COMMENT '角色名称JSON',
  `login_at` datetime NOT NULL COMMENT '登录时间',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_user_login_at` (`user_id`, `login_at`),
  KEY `idx_department_login_at` (`department_id`, `login_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='异常登录IP记录';
