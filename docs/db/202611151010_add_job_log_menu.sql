-- 变动日期时间：2026-11-15 10:10（2026-11-15 11:40 修订：页面菜单父级由 120 任务调度中心调整为 108 日志管理）
-- 变动原因：定时任务执行日志新页面需要挂载动态菜单与按钮权限。
--   修订原因：vben 后端动态路由下，页面级菜单必须挂在目录（M 类型）下才能正常渲染；
--   挂在 C 类型页面菜单（120 任务调度中心）下时子路由嵌套在任务列表组件内无法渲染。
-- 变动内容：sys_menu 新增"任务日志"页面菜单（父级 108 日志管理，路由 /system/log/joblog）及查询/删除/清空三个按钮权限。
-- 注意：sys_menu 有内存缓存，执行后需重启后端服务生效。

INSERT INTO `sys_menu`
(`menu_id`, `menu_name`, `parent_id`, `level`, `tree`, `order_num`, `path`, `component`, `query_param`, `is_frame`, `is_cache`, `menu_type`, `visible`, `status`, `perms`, `icon`, `created_dept`, `created_by`, `created_at`, `remark`)
VALUES
(2160, '任务日志', 108, 1, NULL, 3, 'joblog', 'system/joblog/index', '', 1, 0, 'C', '0', '0', 'system:joblog:list', 'ant-design:history-outlined', 103, 1, NOW(), '定时任务执行日志'),
(2161, '日志查询', 2160, 1, NULL, 1, '#', '', '', 1, 0, 'F', '0', '0', 'system:joblog:query', '#', 103, 1, NOW(), ''),
(2162, '日志删除', 2160, 1, NULL, 2, '#', '', '', 1, 0, 'F', '0', '0', 'system:joblog:remove', '#', 103, 1, NOW(), ''),
(2163, '日志清空', 2160, 1, NULL, 3, '#', '', '', 1, 0, 'F', '0', '0', 'system:joblog:clean', '#', 103, 1, NOW(), '');
