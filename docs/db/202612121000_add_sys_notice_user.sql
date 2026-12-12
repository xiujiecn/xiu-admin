-- 变动日期时间：2026-12-12 10:00
-- 变动原因：公告收件箱依赖 sys_notice_user 表，但新装基线 deploy/mysql/init/01-xiu_admin.sql
--   与存量升级脚本均未创建该表，空库发布公告后收件记录写入失败（结合事务错误未回传，
--   发布人还可能看到成功响应）。本次补齐表结构。
-- 变动内容：新建 sys_notice_user 表，保存公告收件人快照与已读状态；
--   status 沿用当前开关语义（1正常 0关闭），is_read 0未读 1已读。
--   已有实例若缺少该表必须执行本脚本；已有数据卷不会自动重跑初始化 SQL。

CREATE TABLE IF NOT EXISTS `sys_notice_user` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `notice_id` bigint(20) NOT NULL DEFAULT 0 COMMENT '公告ID',
  `tenant_id` varchar(20) DEFAULT '000000' COMMENT '租户编号',
  `notice_title` varchar(50) NOT NULL COMMENT '公告标题',
  `notice_type` char(1) NOT NULL COMMENT '公告类型（1通知 2公告）',
  `notice_content` longblob DEFAULT NULL COMMENT '公告内容',
  `status` char(1) DEFAULT '1' COMMENT '公告状态（1正常 0关闭）',
  `user_id` bigint(20) NOT NULL DEFAULT 0 COMMENT '用户ID',
  `is_read` tinyint(1) DEFAULT 0 COMMENT '是否已读（0未读 1已读）',
  `created_dept` bigint(20) DEFAULT NULL COMMENT '创建部门',
  `created_by` bigint(20) DEFAULT NULL COMMENT '创建者',
  `created_at` datetime DEFAULT NULL COMMENT '创建时间',
  `updated_by` bigint(20) DEFAULT NULL COMMENT '更新者',
  `updated_at` datetime DEFAULT NULL COMMENT '更新时间',
  `remark` varchar(255) DEFAULT NULL COMMENT '备注',
  PRIMARY KEY (`id`),
  KEY `idx_sys_notice_user_notice` (`notice_id`),
  KEY `idx_sys_notice_user_inbox` (`tenant_id`,`user_id`,`status`,`is_read`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='用户通知公告表';
