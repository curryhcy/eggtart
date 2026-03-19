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
    `policyholder_phone` VARCHAR(32) DEFAULT NULL COMMENT '投保人手机号',
    `policyholder_name` VARCHAR(64) DEFAULT NULL COMMENT '投保人姓名',
    `category_id1` INT DEFAULT NULL COMMENT '一级分类ID',
    `category_name1` VARCHAR(64) DEFAULT NULL COMMENT '一级分类名称',
    `category_id2` INT DEFAULT NULL COMMENT '二级分类ID',
    `category_name2` VARCHAR(64) DEFAULT NULL COMMENT '二级分类名称',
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
    KEY `idx_category` (`category_id1`, `category_id2`),
    -- 软删除索引
    KEY `idx_is_deleted` (`is_deleted`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '工单主表';

-- =====================================================
-- 2. 一线升级工单反馈内容表 t_ticket_feedback_firstline
-- =====================================================
CREATE TABLE IF NOT EXISTS `t_ticket_feedback_firstline` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `ticket_id` BIGINT UNSIGNED NOT NULL COMMENT '关联工单ID',
    `call_time` DATETIME NOT NULL COMMENT '进线时间',
    `call_phone` VARCHAR(32) NOT NULL COMMENT '进线号码',
    `upgrade_reason` VARCHAR(255) NOT NULL COMMENT '升级原因',
    `category_id1` INT DEFAULT NULL COMMENT '一级分类ID',
    `category_name1` VARCHAR(64) DEFAULT NULL COMMENT '一级分类名称',
    `category_id2` INT DEFAULT NULL COMMENT '二级分类ID',
    `category_name2` VARCHAR(64) DEFAULT NULL COMMENT '二级分类名称',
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
    `category_id1` INT DEFAULT NULL COMMENT '一级分类ID',
    `category_name1` VARCHAR(64) DEFAULT NULL COMMENT '一级分类名称',
    `category_id2` INT DEFAULT NULL COMMENT '二级分类ID',
    `category_name2` VARCHAR(64) DEFAULT NULL COMMENT '二级分类名称',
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
    `is_answered` TINYINT DEFAULT 1 COMMENT '是否接听:0-否,1-是',
    `duration` INT DEFAULT 0 COMMENT '通话时长(秒)',
    `recording_url` VARCHAR(512) DEFAULT NULL COMMENT '录音URL',
    `recording_name` VARCHAR(255) DEFAULT NULL COMMENT '录音文件名',
    `remark` TEXT COMMENT '备注',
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
-- =====================================================
-- 1. 工单状态
INSERT INTO
    `sys_dict_type` (
        `dict_type`,
        `dict_name`,
        `status`,
        `create_by`,
        `create_time`,
        `update_by`,
        `update_time`,
        `remark`
    )
VALUES
    (
        'ticket_status',
        '工单状态',
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '工单状态枚举'
    );

INSERT INTO
    `sys_dict_data` (
        `dict_type`,
        `dict_label`,
        `dict_value`,
        `sort`,
        `status`,
        `create_by`,
        `create_time`,
        `update_by`,
        `update_time`,
        `remark`
    )
VALUES
    (
        'ticket_status',
        '待分配',
        '1',
        1,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '工单待分配状态'
    ),
    (
        'ticket_status',
        '待处理',
        '2',
        2,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '工单待处理状态'
    ),
    (
        'ticket_status',
        '处理中',
        '3',
        3,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '工单处理中状态'
    ),
    (
        'ticket_status',
        '挂起中',
        '4',
        4,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '工单挂起中状态'
    ),
    (
        'ticket_status',
        '已关闭',
        '5',
        5,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '工单已关闭状态'
    );

-- 2. 工单来源
INSERT INTO
    `sys_dict_type` (
        `dict_type`,
        `dict_name`,
        `status`,
        `create_by`,
        `create_time`,
        `update_by`,
        `update_time`,
        `remark`
    )
VALUES
    (
        'ticket_source',
        '工单来源',
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '工单来源枚举'
    );

INSERT INTO
    `sys_dict_data` (
        `dict_type`,
        `dict_label`,
        `dict_value`,
        `sort`,
        `status`,
        `create_by`,
        `create_time`,
        `update_by`,
        `update_time`,
        `remark`
    )
VALUES
    (
        'ticket_source',
        '一线升级',
        '1',
        1,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '一线客服升级'
    ),
    (
        'ticket_source',
        '系统自动创建',
        '2',
        2,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '系统自动创建'
    ),
    (
        'ticket_source',
        '手动创建',
        '3',
        3,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '手动创建'
    );

-- 3. 工单创建方式
INSERT INTO
    `sys_dict_type` (
        `dict_type`,
        `dict_name`,
        `status`,
        `create_by`,
        `create_time`,
        `update_by`,
        `update_time`,
        `remark`
    )
VALUES
    (
        'ticket_create_type',
        '工单创建方式',
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '工单创建方式枚举'
    );

INSERT INTO
    `sys_dict_data` (
        `dict_type`,
        `dict_label`,
        `dict_value`,
        `sort`,
        `status`,
        `create_by`,
        `create_time`,
        `update_by`,
        `update_time`,
        `remark`
    )
VALUES
    (
        'ticket_create_type',
        '自动创建',
        '1',
        1,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '系统自动创建'
    ),
    (
        'ticket_create_type',
        '手动创建',
        '2',
        2,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '手动创建'
    );

-- 4. 挂起类型
INSERT INTO
    `sys_dict_type` (
        `dict_type`,
        `dict_name`,
        `status`,
        `create_by`,
        `create_time`,
        `update_by`,
        `update_time`,
        `remark`
    )
VALUES
    (
        'suspend_type',
        '挂起类型',
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '工单挂起类型枚举'
    );

INSERT INTO
    `sys_dict_data` (
        `dict_type`,
        `dict_label`,
        `dict_value`,
        `sort`,
        `status`,
        `create_by`,
        `create_time`,
        `update_by`,
        `update_time`,
        `remark`
    )
VALUES
    (
        'suspend_type',
        '常规挂起',
        '1',
        1,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '常规挂起'
    ),
    (
        'suspend_type',
        '保司/系统异常挂起',
        '2',
        2,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '保司或系统异常挂起'
    );

-- 5. 工单记录类型
INSERT INTO
    `sys_dict_type` (
        `dict_type`,
        `dict_name`,
        `status`,
        `create_by`,
        `create_time`,
        `update_by`,
        `update_time`,
        `remark`
    )
VALUES
    (
        'ticket_record_type',
        '工单记录类型',
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '工单记录类型枚举'
    );

INSERT INTO
    `sys_dict_data` (
        `dict_type`,
        `dict_label`,
        `dict_value`,
        `sort`,
        `status`,
        `create_by`,
        `create_time`,
        `update_by`,
        `update_time`,
        `remark`
    )
VALUES
    (
        'ticket_record_type',
        '手动记录',
        '1',
        1,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '手动记录'
    ),
    (
        'ticket_record_type',
        '上传录音',
        '2',
        2,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '上传录音文件'
    ),
    (
        'ticket_record_type',
        '外呼记录',
        '3',
        3,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '外呼通话记录'
    );

-- 6. 满意度评分
INSERT INTO
    `sys_dict_type` (
        `dict_type`,
        `dict_name`,
        `status`,
        `create_by`,
        `create_time`,
        `update_by`,
        `update_time`,
        `remark`
    )
VALUES
    (
        'satisfaction_level',
        '满意度评分',
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '工单满意度评分'
    );

INSERT INTO
    `sys_dict_data` (
        `dict_type`,
        `dict_label`,
        `dict_value`,
        `sort`,
        `status`,
        `create_by`,
        `create_time`,
        `update_by`,
        `update_time`,
        `remark`
    )
VALUES
    (
        'satisfaction_level',
        '1星',
        '1',
        1,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '非常不满意'
    ),
    (
        'satisfaction_level',
        '2星',
        '2',
        2,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '不满意'
    ),
    (
        'satisfaction_level',
        '3星',
        '3',
        3,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '一般'
    ),
    (
        'satisfaction_level',
        '4星',
        '4',
        4,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '满意'
    ),
    (
        'satisfaction_level',
        '5星',
        '5',
        5,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '非常满意'
    );

-- 7. 业务主体类型（示例，可根据实际业务调整）
INSERT INTO
    `sys_dict_type` (
        `dict_type`,
        `dict_name`,
        `status`,
        `create_by`,
        `create_time`,
        `update_by`,
        `update_time`,
        `remark`
    )
VALUES
    (
        'business_type',
        '业务主体',
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '工单业务主体类型'
    );

INSERT INTO
    `sys_dict_data` (
        `dict_type`,
        `dict_label`,
        `dict_value`,
        `sort`,
        `status`,
        `create_by`,
        `create_time`,
        `update_by`,
        `update_time`,
        `remark`
    )
VALUES
    (
        'business_type',
        '车险业务',
        'auto_insurance',
        1,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '汽车保险业务'
    ),
    (
        'business_type',
        '健康险业务',
        'health_insurance',
        2,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '健康保险业务'
    ),
    (
        'business_type',
        '寿险业务',
        'life_insurance',
        3,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '人寿保险业务'
    ),
    (
        'business_type',
        '意外险业务',
        'accident_insurance',
        4,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '意外保险业务'
    );

-- 8. 操作日志模块类型（用于操作日志表）
INSERT INTO
    `sys_dict_type` (
        `dict_type`,
        `dict_name`,
        `status`,
        `create_by`,
        `create_time`,
        `update_by`,
        `update_time`,
        `remark`
    )
VALUES
    (
        'log_module',
        '操作日志模块',
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '操作日志业务模块类型'
    );

INSERT INTO
    `sys_dict_data` (
        `dict_type`,
        `dict_label`,
        `dict_value`,
        `sort`,
        `status`,
        `create_by`,
        `create_time`,
        `update_by`,
        `update_time`,
        `remark`
    )
VALUES
    (
        'log_module',
        '工单管理',
        'ticket',
        1,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '工单相关操作'
    ),
    (
        'log_module',
        '工单反馈',
        'ticket_feedback',
        2,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '工单反馈相关操作'
    ),
    (
        'log_module',
        '工单记录',
        'ticket_record',
        3,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '工单记录相关操作'
    ),
    (
        'log_module',
        '用户管理',
        'user',
        4,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '用户相关操作'
    ),
    (
        'log_module',
        '角色管理',
        'role',
        5,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '角色相关操作'
    ),
    (
        'log_module',
        '字典管理',
        'dict',
        6,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '字典相关操作'
    );

-- 9. 操作类型（用于操作日志表）
INSERT INTO
    `sys_dict_type` (
        `dict_type`,
        `dict_name`,
        `status`,
        `create_by`,
        `create_time`,
        `update_by`,
        `update_time`,
        `remark`
    )
VALUES
    (
        'log_action',
        '操作类型',
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '操作日志操作类型'
    );

INSERT INTO
    `sys_dict_data` (
        `dict_type`,
        `dict_label`,
        `dict_value`,
        `sort`,
        `status`,
        `create_by`,
        `create_time`,
        `update_by`,
        `update_time`,
        `remark`
    )
VALUES
    (
        'log_action',
        '新增',
        '1',
        1,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '新增数据'
    ),
    (
        'log_action',
        '修改',
        '2',
        2,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '修改数据'
    ),
    (
        'log_action',
        '删除',
        '3',
        3,
        0,
        'system',
        NOW (),
        'system',
        NOW (),
        '删除数据'
    );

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