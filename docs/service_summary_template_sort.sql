ALTER TABLE `t_service_summary_template`
    ADD COLUMN `sort` int NOT NULL DEFAULT 0 COMMENT '排序值' AFTER `field_config`,
    ADD INDEX `idx_sort` (`sort`);
