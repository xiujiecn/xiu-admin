-- 变动日期时间：2026-11-15 12:00
-- 变动原因：开关二元状态字段语义统一。原若依风格 0=正常/显示、1=停用/关闭/隐藏，与期望相反；
--   统一反转为 1=正常(开启)、0=停用(关闭)，同步反转 sys_menu.visible（1=显示 0=隐藏）及三个开关类字典。
-- 变动内容：
--   1. 存量数据反转：sys_user（仅 0↔1 对调，2锁定/3过期/4删除保持）、sys_dept、sys_post、sys_role、
--      sys_menu.status、sys_menu.visible、sys_notice、sys_tenant、sys_tenant_package、sys_client、sys_job、test_category；
--   2. 字段注释与默认值：正常侧默认 DEFAULT '1'；sys_job.status 原 DEFAULT '1'(暂停) 反转后改 DEFAULT '0'（保持新建任务默认停用）；
--      sys_post/sys_role 保持 NOT NULL 无默认；
--   3. 字典反转：sys_normal_disable（1正常 0停用）、sys_show_hide（1显示 0隐藏）、sys_notice_status（1正常 0关闭）。
-- 不参与反转：结果状态（sys_oper_log/sys_logininfor/sys_job_log/gen_table.status、字典 sys_common_status）、
--   "是否"型字段（is_frame/is_cache/is_sys/oss_config.status/job.concurrent）、Y/N 型字段。
-- 注意：菜单与用户数据有内存缓存，执行后需重启后端服务生效。

-- ==================== 1. 存量数据反转 ====================

UPDATE `sys_user` SET `status` = CASE WHEN `status` = '0' THEN '1' WHEN `status` = '1' THEN '0' ELSE `status` END;
UPDATE `sys_dept` SET `status` = CASE WHEN `status` = '0' THEN '1' WHEN `status` = '1' THEN '0' ELSE `status` END;
UPDATE `sys_post` SET `status` = CASE WHEN `status` = '0' THEN '1' WHEN `status` = '1' THEN '0' ELSE `status` END;
UPDATE `sys_role` SET `status` = CASE WHEN `status` = '0' THEN '1' WHEN `status` = '1' THEN '0' ELSE `status` END;
UPDATE `sys_menu` SET `status` = CASE WHEN `status` = '0' THEN '1' WHEN `status` = '1' THEN '0' ELSE `status` END;
UPDATE `sys_menu` SET `visible` = CASE WHEN `visible` = '0' THEN '1' WHEN `visible` = '1' THEN '0' ELSE `visible` END;
UPDATE `sys_notice` SET `status` = CASE WHEN `status` = '0' THEN '1' WHEN `status` = '1' THEN '0' ELSE `status` END;
UPDATE `sys_tenant` SET `status` = CASE WHEN `status` = '0' THEN '1' WHEN `status` = '1' THEN '0' ELSE `status` END;
UPDATE `sys_tenant_package` SET `status` = CASE WHEN `status` = '0' THEN '1' WHEN `status` = '1' THEN '0' ELSE `status` END;
UPDATE `sys_client` SET `status` = CASE WHEN `status` = '0' THEN '1' WHEN `status` = '1' THEN '0' ELSE `status` END;
UPDATE `sys_job` SET `status` = CASE WHEN `status` = '0' THEN '1' WHEN `status` = '1' THEN '0' ELSE `status` END;
-- 注：test_category 为代码生成演示表，当前库不存在该表；如存在请单独执行：
-- UPDATE `test_category` SET `status` = CASE WHEN `status` = 0 THEN 1 WHEN `status` = 1 THEN 0 ELSE `status` END;

-- ==================== 2. 字段注释与默认值 ====================

ALTER TABLE `sys_user` MODIFY COLUMN `status` char(1) DEFAULT '1' COMMENT '帐号状态（1正常 0停用）';
ALTER TABLE `sys_dept` MODIFY COLUMN `status` char(1) DEFAULT '1' COMMENT '部门状态（1正常 0停用）';
ALTER TABLE `sys_post` MODIFY COLUMN `status` char(1) NOT NULL COMMENT '状态（1正常 0停用）';
ALTER TABLE `sys_role` MODIFY COLUMN `status` char(1) NOT NULL COMMENT '角色状态（1正常 0停用）';
ALTER TABLE `sys_menu` MODIFY COLUMN `status` char(1) COLLATE utf8mb4_general_ci DEFAULT '1' COMMENT '菜单状态（1正常 0停用）';
ALTER TABLE `sys_menu` MODIFY COLUMN `visible` char(1) COLLATE utf8mb4_general_ci DEFAULT '1' COMMENT '显示状态（1显示 0隐藏）';
ALTER TABLE `sys_notice` MODIFY COLUMN `status` char(1) DEFAULT '1' COMMENT '公告状态（1正常 0关闭）';
ALTER TABLE `sys_tenant` MODIFY COLUMN `status` char(1) DEFAULT '1' COMMENT '租户状态（1正常 0停用）';
ALTER TABLE `sys_tenant_package` MODIFY COLUMN `status` char(1) DEFAULT '1' COMMENT '状态（1正常 0停用）';
ALTER TABLE `sys_client` MODIFY COLUMN `status` char(1) DEFAULT '1' COMMENT '状态（1正常 0停用）';
ALTER TABLE `sys_job` MODIFY COLUMN `status` char(1) DEFAULT '0' COMMENT '状态（1正常 0停用）';

-- ==================== 3. 开关类字典反转 ====================

-- sys_normal_disable: 原 0=正常(primary)/1=停用(danger) → 1=正常(primary)/0=停用(danger)
UPDATE `sys_dict_data` SET `dict_value` = '9_tmp' WHERE `dict_type` = 'sys_normal_disable' AND `dict_value` = '0';
UPDATE `sys_dict_data` SET `dict_value` = '0', `dict_label` = '停用', `list_class` = 'danger', `is_default` = 'N', `remark` = '停用状态' WHERE `dict_type` = 'sys_normal_disable' AND `dict_value` = '1';
UPDATE `sys_dict_data` SET `dict_value` = '1', `dict_label` = '正常', `list_class` = 'primary', `is_default` = 'Y', `remark` = '正常状态' WHERE `dict_type` = 'sys_normal_disable' AND `dict_value` = '9_tmp';
-- sys_show_hide: 原 0=显示/1=隐藏 → 1=显示(primary)/0=隐藏(danger)
UPDATE `sys_dict_data` SET `dict_value` = '9_tmp' WHERE `dict_type` = 'sys_show_hide' AND `dict_value` = '0';
UPDATE `sys_dict_data` SET `dict_value` = '0', `dict_label` = '隐藏', `list_class` = 'danger', `is_default` = 'N', `remark` = '隐藏菜单' WHERE `dict_type` = 'sys_show_hide' AND `dict_value` = '1';
UPDATE `sys_dict_data` SET `dict_value` = '1', `dict_label` = '显示', `list_class` = 'primary', `is_default` = 'Y', `remark` = '显示菜单' WHERE `dict_type` = 'sys_show_hide' AND `dict_value` = '9_tmp';
-- sys_notice_status: 原 0=正常/1=关闭 → 1=正常(primary)/0=关闭(danger)
UPDATE `sys_dict_data` SET `dict_value` = '9_tmp' WHERE `dict_type` = 'sys_notice_status' AND `dict_value` = '0';
UPDATE `sys_dict_data` SET `dict_value` = '0', `dict_label` = '关闭', `list_class` = 'danger', `is_default` = 'N' WHERE `dict_type` = 'sys_notice_status' AND `dict_value` = '1';
UPDATE `sys_dict_data` SET `dict_value` = '1', `dict_label` = '正常', `list_class` = 'primary', `is_default` = 'Y' WHERE `dict_type` = 'sys_notice_status' AND `dict_value` = '9_tmp';
