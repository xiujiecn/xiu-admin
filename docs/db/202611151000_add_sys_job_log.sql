-- 变动日期时间：2026-11-15 10:00
-- 变动原因：定时任务此前无执行日志，任务成功/失败/耗时无法在管理端追溯；新增定时任务执行日志表。
-- 变动内容：新建 sys_job_log 表，快照式记录每次任务触发的执行结果；无 deleted_at，删除/清空为物理删除。

CREATE TABLE `sys_job_log` (
  `job_log_id`    bigint(20)    NOT NULL AUTO_INCREMENT COMMENT '日志主键',
  `tenant_id`     varchar(20)   NOT NULL DEFAULT '000000' COMMENT '租户编号',
  `job_id`        bigint(20)    NOT NULL DEFAULT 0 COMMENT '任务ID',
  `job_name`      varchar(64)   DEFAULT '' COMMENT '任务名称',
  `job_group`     varchar(64)   DEFAULT '' COMMENT '任务组名',
  `invoke_target` varchar(255)  DEFAULT '' COMMENT '调用目标字符串',
  `job_params`    varchar(200)  DEFAULT '' COMMENT '任务参数',
  `trigger_type`  int(1)        DEFAULT 1 COMMENT '触发方式（1调度触发 2手动执行）',
  `status`        int(1)        DEFAULT 0 COMMENT '执行状态（0成功 1失败）',
  `exception`     varchar(2000) DEFAULT '' COMMENT '异常信息',
  `start_time`    datetime      DEFAULT NULL COMMENT '开始时间',
  `stop_time`     datetime      DEFAULT NULL COMMENT '结束时间',
  `cost_time`     bigint(20)    DEFAULT 0 COMMENT '耗时(毫秒)',
  PRIMARY KEY (`job_log_id`),
  KEY `idx_sys_job_log_job` (`job_id`),
  KEY `idx_sys_job_log_st` (`start_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='定时任务执行日志';
