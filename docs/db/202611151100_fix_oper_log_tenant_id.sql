-- 变动日期时间：2026-11-15 11:55
-- 变动原因：sys_oper_log 存量记录 tenant_id 为空字符串，导致操作日志列表（按当前租户过滤）查不到、删除/清空接口（按租户过滤）删不掉，成为"幽灵数据"。
-- 变动内容：将 sys_oper_log 中 tenant_id 为空的历史记录归属默认租户 000000（与 20260708 租户字段补充脚本的数据修复惯例一致）。

UPDATE `sys_oper_log`
SET `tenant_id` = '000000'
WHERE `tenant_id` IS NULL OR `tenant_id` = '';
