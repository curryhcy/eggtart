-- =====================================================
-- 售后工单管理系统 - 数据库表结构
-- 注意：所有表使用 InnoDB 引擎，UTF8MB4 字符集
-- 
-- 数据量预估：
-- - t_ticket: 50万/年
-- - t_ticket_feedback_firstline: 100万/年
-- - t_ticket_feedback_text: 50万/年
-- - t_ticket_record: 150万/年
-- - sys_operation_log: 300万+/年（所有增删改操作）
-- =====================================================
-- =====================================================
-- 1. 工单主表 t_ticket
-- =====================================================
CREATE TABLE IF NOT EXISTS `t_ticket` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `ticket_no` VARCHAR(20) NOT NULL COMMENT '工单编号:YYYYMMDD+6位自增序列',
    `business_type` VARCHAR(32) NOT NULL COMMENT '业务主体，如车险业务、健康险业务等',
    `source` TINYINT NOT NULL DEFAULT 1 COMMENT '工单来源:1-一线升级,2-系统自动创建,3-手动创建',
    `create_type` TINYINT NOT NULL DEFAULT 1 COMMENT '创建方式:1-自动创建,2-手动创建',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '更新人ID',
    `assignee_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '处理人ID',
    `assignee_name` VARCHAR(64) DEFAULT NULL COMMENT '处理人姓名',
    `complaint_time` DATETIME DEFAULT NULL COMMENT '投诉时间',
    `complaint_phone` VARCHAR(32) NOT NULL COMMENT '投诉电话',
    `complaint_source` VARCHAR(64) DEFAULT NULL COMMENT '投诉来源（字典value）',
    `initiator` TINYINT DEFAULT NULL COMMENT '发起方:11-内部一线升级,12-内部AI升级,13-内部其他,21-外部AI升级,22-外部邮件,23-外部其他',
    `policyholder_phone` VARCHAR(32) DEFAULT NULL COMMENT '投保人手机号',
    `policyholder_name` VARCHAR(64) DEFAULT NULL COMMENT '投保人姓名',
    `category_1` VARCHAR(64) DEFAULT NULL COMMENT '一级分类（字典value）',
    `category_2` VARCHAR(64) DEFAULT NULL COMMENT '二级分类（字典value）',
    `collection` TINYINT NOT NULL DEFAULT 0 COMMENT '收藏:0-否,1-是',
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '工单状态:1-待分配,2-待处理,3-处理中,4-挂起中,5-已关闭',
    `suspend_type` TINYINT DEFAULT NULL COMMENT '挂起类型:1-常规挂起,2-异常挂起',
    `suspend_reason` VARCHAR(255) DEFAULT NULL COMMENT '挂起原因',
    `suspend_time` DATETIME DEFAULT NULL COMMENT '挂起时间',
    `resume_time` DATETIME DEFAULT NULL COMMENT '恢复时间',
    `close_reason` VARCHAR(255) DEFAULT NULL COMMENT '关闭原因',
    `close_time` DATETIME DEFAULT NULL COMMENT '关闭时间',
    `satisfaction` TINYINT DEFAULT NULL COMMENT '满意度:1-5星',
    `first_assign_time` DATETIME DEFAULT NULL COMMENT '首次分配时间',
    `first_handle_time` DATETIME DEFAULT NULL COMMENT '首次处理时间',
    `handle_duration` INT DEFAULT 0 COMMENT '处理时长(秒)',
    `suspend_duration` INT DEFAULT 0 COMMENT '挂起时长(秒)',
    `remark` TEXT COMMENT '备注',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `is_deleted` TINYINT NOT NULL DEFAULT '0' COMMENT '是否删除：0=否 1=是',
    `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    -- 唯一索引
    UNIQUE KEY `uk_ticket_no` (`ticket_no`),
    -- 业务查询索引
    KEY `idx_status` (`status`),
    KEY `idx_assignee` (`assignee_id`),
    KEY `idx_complaint_phone` (`complaint_phone`),
    KEY `idx_policyholder_phone` (`policyholder_phone`),
    -- 复合索引：用于列表查询（状态+时间倒序）
    KEY `idx_status_created` (`status`, `created_at` DESC),
    -- 复合索引：用于处理人查询（处理人+状态）
    KEY `idx_assignee_status` (`assignee_id`, `status`),
    -- 复合索引：用于业务类型查询
    KEY `idx_business_created` (`business_type`, `created_at` DESC),
    -- 复合索引：用于分类查询
    KEY `idx_category` (`category_1`, `category_2`),
    -- 收藏筛选索引
    KEY `idx_collection` (`collection`),
    -- 软删除索引
    KEY `idx_is_deleted` (`is_deleted`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '工单主表';

-- 存量库升级：新增投诉来源、发起方字段
-- ALTER TABLE `t_ticket`
--     ADD COLUMN `complaint_source` VARCHAR(64) DEFAULT NULL COMMENT '投诉来源（字典value）' AFTER `complaint_phone`,
--     ADD COLUMN `initiator` TINYINT DEFAULT NULL COMMENT '发起方:11-内部一线升级,12-内部AI升级,13-内部其他,21-外部AI升级,22-外部邮件,23-外部其他' AFTER `complaint_source`;

-- 2026-07-07 新增收藏字段
ALTER TABLE `t_ticket`
    ADD COLUMN `collection` TINYINT NOT NULL DEFAULT 0 COMMENT '收藏:0-否,1-是' AFTER `priority_level`,
    ADD KEY `idx_collection` (`collection`);

-- =====================================================
-- 2. 一线升级工单反馈内容表 t_ticket_feedback_firstline
-- =====================================================
CREATE TABLE IF NOT EXISTS `t_ticket_feedback_firstline` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `ticket_id` BIGINT UNSIGNED NOT NULL COMMENT '关联工单ID',
    `call_time` DATETIME NOT NULL COMMENT '进线时间',
    `call_phone` VARCHAR(32) NOT NULL COMMENT '进线号码',
    `upgrade_reason` VARCHAR(255) NOT NULL COMMENT '升级原因',
    `category_1` VARCHAR(64) DEFAULT NULL COMMENT '一级分类（字典value）',
    `category_2` VARCHAR(64) DEFAULT NULL COMMENT '二级分类（字典value）',
    `related_policy` VARCHAR(64) DEFAULT NULL COMMENT '关联保单',
    `service_record` TEXT COMMENT '服务记录',
    `seat_name` VARCHAR(64) NOT NULL COMMENT '接线坐席',
    `seat_id` VARCHAR(32) DEFAULT NULL COMMENT '坐席ID',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '更新人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `is_deleted` TINYINT NOT NULL DEFAULT '0' COMMENT '是否删除：0=否 1=是',
    `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    -- 核心索引：工单ID查询
    KEY `idx_ticket_id` (`ticket_id`),
    -- 复合索引：工单+时间（用于查询工单的反馈历史）
    KEY `idx_ticket_created` (`ticket_id`, `created_at` DESC),
    -- 索引：进线号码查询
    KEY `idx_call_phone` (`call_phone`),
    -- 索引：坐席查询
    KEY `idx_seat_id` (`seat_id`),
    -- 索引：进线时间范围查询
    KEY `idx_call_time` (`call_time`),
    -- 软删除索引
    KEY `idx_is_deleted` (`is_deleted`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '一线升级工单反馈内容表';

-- =====================================================
-- 3. 其他来源工单反馈内容表 t_ticket_feedback_text
-- =====================================================
CREATE TABLE IF NOT EXISTS `t_ticket_feedback_text` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `ticket_id` BIGINT UNSIGNED NOT NULL COMMENT '关联工单ID',
    `content` TEXT NOT NULL COMMENT '富文本内容',
    `category_1` VARCHAR(64) DEFAULT NULL COMMENT '一级分类（字典value）',
    `category_2` VARCHAR(64) DEFAULT NULL COMMENT '二级分类（字典value）',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '更新人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `is_deleted` TINYINT NOT NULL DEFAULT '0' COMMENT '是否删除：0=否 1=是',
    `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    -- 核心索引：工单ID查询
    KEY `idx_ticket_id` (`ticket_id`),
    -- 复合索引：工单+时间（用于查询工单的反馈历史）
    KEY `idx_ticket_created` (`ticket_id`, `created_at` DESC),
    -- 软删除索引
    KEY `idx_is_deleted` (`is_deleted`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '其他来源工单反馈内容表';

-- =====================================================
-- 4. 工单记录表 t_ticket_record
-- =====================================================
CREATE TABLE IF NOT EXISTS `t_ticket_record` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `record_no` VARCHAR(32) NOT NULL COMMENT '工单记录编号:SR+时间戳+随机数',
    `ticket_id` BIGINT UNSIGNED NOT NULL COMMENT '关联工单ID',
    `call_id` VARCHAR(64) DEFAULT NULL COMMENT '关联通话ID',
    `record_type` TINYINT NOT NULL COMMENT '记录类型:1-手动记录,2-上传录音,3-外呼记录',
    `record_time` DATETIME DEFAULT NULL COMMENT '记录时间（用户传入）',
    `is_answered` TINYINT DEFAULT 1 COMMENT '是否接听:0-否,1-是',
    `duration` INT DEFAULT 0 COMMENT '通话时长(秒)',
    `recording_url` VARCHAR(512) DEFAULT NULL COMMENT '录音URL',
    `recording_name` VARCHAR(255) DEFAULT NULL COMMENT '录音文件名',
    `remark` TEXT COMMENT '备注',
    `seat_visible` TINYINT NOT NULL DEFAULT '1' COMMENT '坐席是否可见：0-否，1-是',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '更新人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `is_deleted` TINYINT NOT NULL DEFAULT '0' COMMENT '是否删除：0=否 1=是',
    `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    -- 唯一索引
    UNIQUE KEY `uk_record_no` (`record_no`),
    -- 核心索引：工单ID查询
    KEY `idx_ticket_id` (`ticket_id`),
    -- 复合索引：工单+时间（用于查询工单的服务记录）
    KEY `idx_ticket_created` (`ticket_id`, `created_at` DESC),
    -- 索引：通话ID查询（外呼记录关联）
    KEY `idx_call_id` (`call_id`),
    -- 索引：记录类型查询
    KEY `idx_record_type` (`record_type`),
    -- 复合索引：工单+类型
    KEY `idx_ticket_type` (`ticket_id`, `record_type`),
    -- 软删除索引
    KEY `idx_is_deleted` (`is_deleted`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '工单记录表';

-- =====================================================
-- 5. 通用操作日志表 sys_operation_log
-- =====================================================
CREATE TABLE IF NOT EXISTS `sys_operation_log` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `module` VARCHAR(32) NOT NULL COMMENT '业务模块:ticket-工单,feedback-反馈,ticket_record-工单记录,user-用户等',
    `action` TINYINT NOT NULL COMMENT '操作类型:1-新增,2-修改,3-删除',
    `biz_id` VARCHAR(64) NOT NULL COMMENT '业务主键ID，如工单ID、反馈ID等',
    `biz_no` VARCHAR(64) DEFAULT NULL COMMENT '业务编号，如工单编号（便于查询展示）',
    `operator_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '操作人ID',
    `operator_name` VARCHAR(64) DEFAULT NULL COMMENT '操作人姓名',
    `before_data` JSON DEFAULT NULL COMMENT '操作前数据（修改/删除时记录）',
    `after_data` JSON DEFAULT NULL COMMENT '操作后数据（新增/修改时记录）',
    `diff_data` JSON DEFAULT NULL COMMENT '变更内容差异（仅修改时记录，记录变更的字段）',
    `ip_address` VARCHAR(64) DEFAULT NULL COMMENT '操作IP地址',
    `user_agent` VARCHAR(512) DEFAULT NULL COMMENT '浏览器UA',
    `request_url` VARCHAR(255) DEFAULT NULL COMMENT '请求URL',
    `request_method` VARCHAR(10) DEFAULT NULL COMMENT '请求方法:GET/POST/PUT/DELETE',
    `execute_time` INT DEFAULT NULL COMMENT '执行时长(毫秒)',
    `status` TINYINT DEFAULT 1 COMMENT '操作状态:0-失败,1-成功',
    `error_msg` VARCHAR(500) DEFAULT NULL COMMENT '错误信息',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '操作时间',
    PRIMARY KEY (`id`),
    -- 核心索引：按模块查询
    KEY `idx_module` (`module`),
    -- 核心索引：按业务ID查询（查询某个业务的所有操作记录）
    KEY `idx_biz_id` (`biz_id`),
    -- 复合索引：模块+业务ID（最常用的查询）
    KEY `idx_module_biz` (`module`, `biz_id`),
    -- 复合索引：操作人+时间（查询某人的操作记录）
    KEY `idx_operator_created` (`operator_id`, `created_at` DESC),
    -- 复合索引：模块+时间（按模块统计）
    KEY `idx_module_created` (`module`, `created_at` DESC),
    -- 索引：操作类型（统计增删改数量）
    KEY `idx_action` (`action`),
    -- 索引：业务编号（用于展示查询）
    KEY `idx_biz_no` (`biz_no`),
    -- 索引：操作时间（倒序，用于时间范围查询）
    KEY `idx_created_at` (`created_at` DESC)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '通用操作日志表';


-- =====================================================
-- 6 工单关联投保人表 t_ticket_policyholder_link
-- =====================================================
CREATE TABLE IF NOT EXISTS `t_ticket_policyholder_link` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `ticket_id` BIGINT UNSIGNED NOT NULL COMMENT '关联工单ID',
    `policyholder_phone` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '关联解析-投保人手机号(调保单/客户接口)',
    `policyholder_name` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '关联解析-投保人姓名(列表展示)',
    `created_by` BIGINT UNSIGNED DEFAULT 0 COMMENT '创建人ID',
    `updated_by` BIGINT UNSIGNED DEFAULT 0 COMMENT '更新人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `is_deleted` TINYINT NOT NULL DEFAULT '0' COMMENT '是否删除：0=否 1=是',
    `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    KEY `idx_ticket_active` (`ticket_id`, `is_deleted`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '工单关联投保人';

-- 存量库升级：删除 link_type、link_value 字段
-- ALTER TABLE `t_ticket_policyholder_link`
--     DROP COLUMN `link_type`,
--     DROP COLUMN `link_value`;

-- =====================================================
-- 索引设计说明
-- =====================================================
/*
【t_ticket 工单主表 - 预估50万/年】
1. uk_ticket_no (唯一索引) - 工单编号唯一性约束，同时支持按编号精确查询
2. idx_status - 按状态筛选工单（待分配、处理中等）
3. idx_assignee - 按处理人查询工单
4. idx_complaint_phone - 按投诉电话查询
5. idx_policyholder_phone - 按投保人手机号查询
6. idx_status_created (复合) - 列表查询：状态+创建时间倒序（最常用的查询）
7. idx_assignee_status (复合) - 我的工单：处理人+状态
8. idx_business_created (复合) - 业务维度查询：业务类型+时间
9. idx_category (复合) - 分类统计：一级+二级分类

【t_ticket_feedback_firstline 一线反馈表 - 预估100万/年】
1. idx_ticket_id - 查询工单的所有反馈
2. idx_ticket_created (复合) - 工单反馈历史：工单ID+时间倒序
3. idx_call_phone - 按进线号码查询
4. idx_seat_id - 按坐席查询
5. idx_call_time - 按进线时间范围查询

【t_ticket_feedback_text 文本反馈表 - 预估50万/年】
1. idx_ticket_id - 查询工单的所有反馈
2. idx_ticket_created (复合) - 工单反馈历史：工单ID+时间倒序

【t_ticket_record 工单记录表 - 预估150万/年】
1. uk_record_no (唯一索引) - 工单记录编号唯一性
2. idx_ticket_id - 查询工单的所有工单记录
3. idx_ticket_created (复合) - 工单记录：工单ID+时间倒序
4. idx_call_id - 外呼记录关联查询
5. idx_record_type - 按记录类型筛选
6. idx_ticket_type (复合) - 工单+类型筛选

【sys_operation_log 操作日志表 - 预估300万+/年】
1. idx_module - 按业务模块查询
2. idx_biz_id - 按业务主键查询
3. idx_module_biz (复合) - 模块+业务ID（最常用的查询：查某个工单的所有操作）
4. idx_operator_created (复合) - 操作人+时间（查询某人的操作记录）
5. idx_module_created (复合) - 模块+时间（按模块统计）
6. idx_action - 按操作类型统计
7. idx_biz_no - 按业务编号查询
8. idx_created_at - 按操作时间倒序
*/
-- =====================================================
-- 字典表初始化数据
-- 表结构说明：
-- sys_dict: id, name, dict_key, data_type, status, operator
-- sys_dict_items: id, dict_key, label, value, `group`, sorts, operator, enable
-- =====================================================
-- 1. 工单状态
INSERT INTO
    `sys_dict` (
        `name`,
        `dict_key`,
        `data_type`,
        `status`,
        `operator`
    )
VALUES
    ('工单状态', 'ticket_status', 'string', 1, 0);

INSERT INTO
    `sys_dict_items` (
        `dict_key`,
        `label`,
        `value`,
        `group`,
        `sorts`,
        `operator`,
        `enable`
    )
VALUES
    ('ticket_status', '待分配', '1', '', 1, 0, 1),
    ('ticket_status', '待处理', '2', '', 2, 0, 1),
    ('ticket_status', '处理中', '3', '', 3, 0, 1),
    ('ticket_status', '挂起中', '4', '', 4, 0, 1),
    ('ticket_status', '已关闭', '5', '', 5, 0, 1);

-- 2. 工单来源
INSERT INTO
    `sys_dict` (
        `name`,
        `dict_key`,
        `data_type`,
        `status`,
        `operator`
    )
VALUES
    ('工单来源', 'ticket_source', 'string', 1, 0);

INSERT INTO
    `sys_dict_items` (
        `dict_key`,
        `label`,
        `value`,
        `group`,
        `sorts`,
        `operator`,
        `enable`
    )
VALUES
    ('ticket_source', '一线升级', '1', '', 1, 0, 1),
    ('ticket_source', '系统自动创建', '2', '', 2, 0, 1),
    ('ticket_source', '手动创建', '3', '', 3, 0, 1);

-- 3. 工单创建方式
INSERT INTO
    `sys_dict` (
        `name`,
        `dict_key`,
        `data_type`,
        `status`,
        `operator`
    )
VALUES
    ('工单创建方式', 'ticket_create_type', 'string', 1, 0);

INSERT INTO
    `sys_dict_items` (
        `dict_key`,
        `label`,
        `value`,
        `group`,
        `sorts`,
        `operator`,
        `enable`
    )
VALUES
    ('ticket_create_type', '自动创建', '1', '', 1, 0, 1),
    ('ticket_create_type', '手动创建', '2', '', 2, 0, 1);

-- 4. 挂起类型
INSERT INTO
    `sys_dict` (
        `name`,
        `dict_key`,
        `data_type`,
        `status`,
        `operator`
    )
VALUES
    ('挂起类型', 'suspend_type', 'string', 1, 0);

INSERT INTO
    `sys_dict_items` (
        `dict_key`,
        `label`,
        `value`,
        `group`,
        `sorts`,
        `operator`,
        `enable`
    )
VALUES
    ('suspend_type', '常规挂起', '1', '', 1, 0, 1),
    ('suspend_type', '保司/系统异常挂起', '2', '', 2, 0, 1);

-- 5. 工单记录类型
INSERT INTO
    `sys_dict` (
        `name`,
        `dict_key`,
        `data_type`,
        `status`,
        `operator`
    )
VALUES
    ('工单记录类型', 'ticket_record_type', 'string', 1, 0);

INSERT INTO
    `sys_dict_items` (
        `dict_key`,
        `label`,
        `value`,
        `group`,
        `sorts`,
        `operator`,
        `enable`
    )
VALUES
    ('ticket_record_type', '手动记录', '1', '', 1, 0, 1),
    ('ticket_record_type', '上传录音', '2', '', 2, 0, 1),
    ('ticket_record_type', '外呼记录', '3', '', 3, 0, 1);

-- 6. 满意度评分
INSERT INTO
    `sys_dict` (
        `name`,
        `dict_key`,
        `data_type`,
        `status`,
        `operator`
    )
VALUES
    ('满意度评分', 'satisfaction_level', 'string', 1, 0);

INSERT INTO
    `sys_dict_items` (
        `dict_key`,
        `label`,
        `value`,
        `group`,
        `sorts`,
        `operator`,
        `enable`
    )
VALUES
    ('satisfaction_level', '1星', '1', '', 1, 0, 1),
    ('satisfaction_level', '2星', '2', '', 2, 0, 1),
    ('satisfaction_level', '3星', '3', '', 3, 0, 1),
    ('satisfaction_level', '4星', '4', '', 4, 0, 1),
    ('satisfaction_level', '5星', '5', '', 5, 0, 1);

-- 7. 业务主体类型
INSERT INTO
    `sys_dict` (
        `name`,
        `dict_key`,
        `data_type`,
        `status`,
        `operator`
    )
VALUES
    ('业务主体', 'business_type', 'string', 1, 0);

INSERT INTO
    `sys_dict_items` (
        `dict_key`,
        `label`,
        `value`,
        `group`,
        `sorts`,
        `operator`,
        `enable`
    )
VALUES
    (
        'business_type',
        '车险业务',
        'auto_insurance',
        '',
        1,
        0,
        1
    ),
    (
        'business_type',
        '健康险业务',
        'health_insurance',
        '',
        2,
        0,
        1
    ),
    (
        'business_type',
        '寿险业务',
        'life_insurance',
        '',
        3,
        0,
        1
    ),
    (
        'business_type',
        '意外险业务',
        'accident_insurance',
        '',
        4,
        0,
        1
    );

-- 8. 操作日志模块类型
INSERT INTO
    `sys_dict` (
        `name`,
        `dict_key`,
        `data_type`,
        `status`,
        `operator`
    )
VALUES
    ('操作日志模块', 'log_module', 'string', 1, 0);

INSERT INTO
    `sys_dict_items` (
        `dict_key`,
        `label`,
        `value`,
        `group`,
        `sorts`,
        `operator`,
        `enable`
    )
VALUES
    ('log_module', '工单管理', 'ticket', '', 1, 0, 1),
    (
        'log_module',
        '工单反馈',
        'ticket_feedback',
        '',
        2,
        0,
        1
    ),
    (
        'log_module',
        '工单记录',
        'ticket_record',
        '',
        3,
        0,
        1
    ),
    ('log_module', '用户管理', 'user', '', 4, 0, 1),
    ('log_module', '角色管理', 'role', '', 5, 0, 1),
    ('log_module', '字典管理', 'dict', '', 6, 0, 1);

-- 9. 操作类型
INSERT INTO
    `sys_dict` (
        `name`,
        `dict_key`,
        `data_type`,
        `status`,
        `operator`
    )
VALUES
    ('操作类型', 'log_action', 'string', 1, 0);

INSERT INTO
    `sys_dict_items` (
        `dict_key`,
        `label`,
        `value`,
        `group`,
        `sorts`,
        `operator`,
        `enable`
    )
VALUES
    ('log_action', '新增', '1', '', 1, 0, 1),
    ('log_action', '修改', '2', '', 2, 0, 1),
    ('log_action', '删除', '3', '', 3, 0, 1);

-- 10. 服务分类（一级分类）
INSERT INTO
    `sys_dict` (
        `name`,
        `dict_key`,
        `data_type`,
        `status`,
        `operator`
    )
VALUES
    ('服务分类一级', 'serviceCategoryL1', 'string', 1, 0);

INSERT INTO
    `sys_dict_items` (
        `dict_key`,
        `label`,
        `value`,
        `group`,
        `sorts`,
        `operator`,
        `enable`
    )
VALUES
    (
        'serviceCategoryL1',
        '保司反馈',
        'insurance_feedback',
        '',
        1,
        0,
        1
    ),
    (
        'serviceCategoryL1',
        '广告反馈',
        'advertisement_feedback',
        '',
        2,
        0,
        1
    ),
    (
        'serviceCategoryL1',
        '支付反馈',
        'payment_feedback',
        '',
        3,
        0,
        1
    ),
    (
        'serviceCategoryL1',
        '监管反馈',
        'regulatory_feedback',
        '',
        4,
        0,
        1
    ),
    (
        'serviceCategoryL1',
        '工商反馈',
        'industry_feedback',
        '',
        5,
        0,
        1
    ),
    (
        'serviceCategoryL1',
        '自动调单',
        'auto_dispatch',
        '',
        6,
        0,
        1
    ),
    (
        'serviceCategoryL1',
        '非投诉问题',
        'non_complaint',
        '',
        7,
        0,
        1
    ),
    (
        'serviceCategoryL1',
        '投诉问题',
        'complaint_issue',
        '',
        8,
        0,
        1
    ),
    (
        'serviceCategoryL1',
        '官方来电',
        'official_call',
        '',
        9,
        0,
        1
    ),
    (
        'serviceCategoryL1',
        '媒体来电',
        'media_call',
        '',
        10,
        0,
        1
    ),
    ('serviceCategoryL1', '理赔', 'claim', '', 11, 0, 1),
    (
        'serviceCategoryL1',
        '合作咨询',
        'cooperation',
        '',
        12,
        0,
        1
    ),
    (
        'serviceCategoryL1',
        '退款异常',
        'refund_err',
        '',
        13,
        0,
        1
    ),
    (
        'serviceCategoryL1',
        'AI问题回访',
        'ai_question_callback',
        '',
        14,
        0,
        1
    );

-- 11. 服务分类（二级分类）
INSERT INTO
    `sys_dict` (
        `name`,
        `dict_key`,
        `data_type`,
        `status`,
        `operator`
    )
VALUES
    ('服务分类二级', 'serviceCategoryL2', 'string', 1, 0);

INSERT INTO
    `sys_dict_items` (
        `dict_key`,
        `label`,
        `value`,
        `group`,
        `sorts`,
        `operator`,
        `enable`
    )
VALUES
    -- 保司反馈 (parent: insurance_feedback)
    (
        'serviceCategoryL2',
        '国任',
        'guoren',
        'insurance_feedback',
        101,
        0,
        1
    ),
    (
        'serviceCategoryL2',
        '平安',
        'pingan',
        'insurance_feedback',
        102,
        0,
        1
    ),
    (
        'serviceCategoryL2',
        '镁信',
        'meixin',
        'insurance_feedback',
        103,
        0,
        1
    ),
    (
        'serviceCategoryL2',
        '利宝',
        'libao',
        'insurance_feedback',
        104,
        0,
        1
    ),
    (
        'serviceCategoryL2',
        '水滴',
        'shuidi',
        'insurance_feedback',
        105,
        0,
        1
    ),
    (
        'serviceCategoryL2',
        '永诚',
        'yongcheng',
        'insurance_feedback',
        106,
        0,
        1
    ),
    -- 广告反馈 (parent: advertisement_feedback)
    (
        'serviceCategoryL2',
        '默认分类',
        'default_ad',
        'advertisement_feedback',
        201,
        0,
        1
    ),
    -- 支付反馈 (parent: payment_feedback)
    (
        'serviceCategoryL2',
        '翼支付',
        'yizhifu',
        'payment_feedback',
        301,
        0,
        1
    ),
    (
        'serviceCategoryL2',
        '苏宁',
        'suning',
        'payment_feedback',
        302,
        0,
        1
    ),
    (
        'serviceCategoryL2',
        '建行',
        'jianhang',
        'payment_feedback',
        303,
        0,
        1
    ),
    (
        'serviceCategoryL2',
        '汇付',
        'huifu',
        'payment_feedback',
        304,
        0,
        1
    ),
    (
        'serviceCategoryL2',
        '中金',
        'zhongjin',
        'payment_feedback',
        305,
        0,
        1
    ),
    (
        'serviceCategoryL2',
        '宝付',
        'baofu',
        'payment_feedback',
        306,
        0,
        1
    ),
    (
        'serviceCategoryL2',
        '易宝支付',
        'yeebao',
        'payment_feedback',
        307,
        0,
        1
    ),
    -- 监管反馈 (parent: regulatory_feedback)
    (
        'serviceCategoryL2',
        '信访件',
        'petition',
        'regulatory_feedback',
        401,
        0,
        1
    ),
    (
        'serviceCategoryL2',
        '消保件',
        'consumer_protection',
        'regulatory_feedback',
        402,
        0,
        1
    ),
    (
        'serviceCategoryL2',
        '市长信箱',
        'mayor_mailbox',
        'regulatory_feedback',
        403,
        0,
        1
    ),
    -- 工商反馈 (parent: industry_feedback)
    (
        'serviceCategoryL2',
        '默认分类',
        'default_industry',
        'industry_feedback',
        501,
        0,
        1
    ),
    -- 自动调单 (parent: auto_dispatch)
    (
        'serviceCategoryL2',
        '默认分类',
        'default_dispatch',
        'auto_dispatch',
        601,
        0,
        1
    ),
    -- 非投诉问题 (parent: non_complaint)
    (
        'serviceCategoryL2',
        '退保未到账',
        'refund_not_arrived',
        'non_complaint',
        701,
        0,
        1
    ),
    (
        'serviceCategoryL2',
        '未查到保单/非我司',
        'policy_not_found',
        'non_complaint',
        702,
        0,
        1
    ),
    -- 投诉问题 (parent: complaint_issue)
    (
        'serviceCategoryL2',
        '投诉客服',
        'complaint_service',
        'complaint_issue',
        801,
        0,
        1
    ),
    (
        'serviceCategoryL2',
        '不认可投诉',
        'not_recognize',
        'complaint_issue',
        802,
        0,
        1
    ),
    -- 官方来电 (parent: official_call)
    (
        'serviceCategoryL2',
        '默认分类',
        'default_official',
        'official_call',
        901,
        0,
        1
    ),
    -- 媒体来电 (parent: media_call)
    (
        'serviceCategoryL2',
        '媒体采访',
        'media_interview',
        'media_call',
        1001,
        0,
        1
    ),
    (
        'serviceCategoryL2',
        '非采访/非媒体',
        'non_media',
        'media_call',
        1002,
        0,
        1
    ),
    -- 理赔 (parent: claim)
    (
        'serviceCategoryL2',
        '理赔咨询',
        'claim_consult',
        'claim',
        1101,
        0,
        1
    ),
    (
        'serviceCategoryL2',
        '理赔不认可',
        'claim_disagree',
        'claim',
        1102,
        0,
        1
    ),
    -- 理赔申请 (parent: claim)
    (
        'serviceCategoryL2',
        '理赔申请',
        'claim_apply',
        'claim',
        1103,
        0,
        1
    ),
    -- 合作咨询 (parent: cooperation)
    (
        'serviceCategoryL2',
        '默认分类',
        'default_cooperation',
        'cooperation',
        1201,
        0,
        1
    );

-- 12. 投诉来源（取值由业务在前端字典维护，此处仅初始化字典主体；label/value 请按业务实际补充）
INSERT INTO
    `sys_dict` (
        `name`,
        `dict_key`,
        `data_type`,
        `status`,
        `operator`
    )
VALUES
    ('投诉来源', 'complaint_source', 'string', 1, 0);

-- 投诉来源字典项示例（请按业务实际取值调整后启用）：
-- INSERT INTO `sys_dict_items` (`dict_key`, `label`, `value`, `group`, `sorts`, `operator`, `enable`)
-- VALUES ('complaint_source', '电话', 'phone', '', 1, 0, 1);

-- =====================================================
-- 性能优化建议
-- =====================================================
/*
1. 数据量预估：
- t_ticket: 50万/年，3年150万，不需要分表
- t_ticket_feedback_firstline: 100万/年，3年300万，观察性能后决定是否归档
- t_ticket_feedback_text: 50万/年，3年150万
- t_ticket_record: 150万/年，3年450万，建议2年后归档
- sys_operation_log: 300万+/年，建议按年归档或分区

2. 分区建议（数据量大时）：
- sys_operation_log 建议按 created_at 按月分区
- 分区语句示例：
CREATE TABLE sys_operation_log (...) 
PARTITION BY RANGE (YEAR(created_at)*100 + MONTH(created_at)) (
PARTITION p202401 VALUES LESS THAN (202402),
PARTITION p202402 VALUES LESS THAN (202403),
...
);

3. 归档建议：
- 已关闭超过1年的工单，可归档到历史表（t_ticket_history）
- 操作日志超过1年的，可归档或删除
- 归档脚本建议每月执行一次

4. 定期维护：
- 每月执行 ANALYZE TABLE 更新统计信息
- 监控慢查询日志，及时调整索引
- 定期检查表碎片，必要时 OPTIMIZE TABLE

5. 查询优化：
- 列表查询必须带时间范围限制（created_at > '2024-01-01'）
- 避免 SELECT *，只查询需要的字段
- 大文本字段（remark, content）不要参与排序
- JSON字段（before_data, after_data）不要作为查询条件
*/
-- =====================================================
-- 常用查询示例
-- =====================================================
/*
-- 1. 查询工单列表（使用 idx_status_created）
SELECT id, ticket_no, status, complaint_phone, created_at 
FROM t_ticket 
WHERE status = 1 AND created_at > '2024-01-01'
ORDER BY created_at DESC LIMIT 20;

-- 2. 查询我的工单（使用 idx_assignee_status）
SELECT * FROM t_ticket 
WHERE assignee_id = 1001 AND status IN (2, 3)
ORDER BY created_at DESC;

-- 3. 查询工单的操作日志（使用 idx_module_biz）
SELECT * FROM sys_operation_log 
WHERE module = 'ticket' AND biz_id = '10001'
ORDER BY created_at DESC;

-- 4. 查询某人的操作记录（使用 idx_operator_created）
SELECT * FROM sys_operation_log 
WHERE operator_id = 1001 AND created_at > '2024-01-01'
ORDER BY created_at DESC;

-- 5. 统计某模块的操作数量（使用 idx_module_created）
SELECT action, COUNT(*) as count 
FROM sys_operation_log 
WHERE module = 'ticket' AND created_at > '2024-01-01'
GROUP BY action;
*/