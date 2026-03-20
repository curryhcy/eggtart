-- =====================================================
-- 客服坐席档案表 agent_profiles
-- 存储客服角色的专属配置字段
-- =====================================================
CREATE TABLE IF NOT EXISTS `agent_profiles` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
    `accept_order_switch` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '接单开关 0=关闭 1=开启',
    `max_unfinished_tickets` INT NOT NULL DEFAULT 10 COMMENT '单人未完结工单上限',
    `emergency_priority` TINYINT(1) NOT NULL DEFAULT 1 COMMENT '紧急程度优先级 1=普通 2=高 3=紧急',
    `daily_max_tickets` INT NOT NULL DEFAULT 50 COMMENT '每日接单上限',
    `auto_assign_enabled` TINYINT(1) NOT NULL DEFAULT 1 COMMENT '自动分配开关 0=关闭 1=开启',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '更新人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `is_deleted` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '软删除标志：0-未删除，1-已删除',
    `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    -- 唯一索引：用户ID唯一
    UNIQUE KEY `uk_user_id` (`user_id`),
    -- 索引：接单开关查询（用于获取可接单的坐席列表）
    KEY `idx_accept_order_switch` (`accept_order_switch`, `is_deleted`),
    -- 索引：自动分配开关查询
    KEY `idx_auto_assign_enabled` (`auto_assign_enabled`, `is_deleted`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '客服坐席档案表';

-- =====================================================
-- 迁移说明
-- =====================================================
/*
1. 如果之前 users 表有 accept_order_switch 字段，需要迁移数据：

-- 将 users 表的 accept_order_switch 数据迁移到 agent_profiles 表
INSERT INTO agent_profiles (user_id, accept_order_switch, created_at, updated_at)
SELECT id, accept_order_switch, NOW(), NOW()
FROM users
WHERE accept_order_switch = 1;

-- 删除 users 表的 accept_order_switch 字段
ALTER TABLE users DROP COLUMN accept_order_switch;

2. 如果之前已经创建了 agent_settings 表，需要重命名：

-- 重命名表
RENAME TABLE agent_settings TO agent_profiles;

3. 索引设计说明：
- uk_user_id: 确保每个用户只有一条坐席档案记录
- idx_accept_order_switch: 用于工单分配时快速查询开启接单的坐席
- idx_auto_assign_enabled: 用于查询开启自动分配的坐席

4. 默认值说明：
- accept_order_switch=0: 默认关闭接单，需要手动开启
- max_unfinished_tickets=10: 默认最多同时处理10个未完结工单
- emergency_priority=1: 默认普通优先级
- daily_max_tickets=50: 默认每日最多接50单
- auto_assign_enabled=1: 默认开启自动分配
*/
