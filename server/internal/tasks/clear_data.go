package tasks

import (
	"context"
	"xiuadmin/internal/service"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

func init() {
	RegisterInnerTask("clear_operation_log_by_days", "ClearOperationLogByDays")
	RegisterInnerTask("clear_job_log_by_days", "ClearJobLogByDays")
	RegisterInnerTask("test", "Test")
}

// ClearOperationLogByDays 清理超过 days 天的操作日志，返回 error 供执行日志记录失败状态
func (t Task) ClearOperationLogByDays(days string) error {
	ctx := context.Background()
	g.Log().Debugf(ctx, "执行任务：清理超过%v天的操作日志", days)
	return service.SysOperLog().ClearOperationLogByDays(ctx, gconv.Int(days))
}

// ClearJobLogByDays 清理超过 days 天的定时任务执行日志，返回 error 供执行日志记录失败状态
func (t Task) ClearJobLogByDays(days string) error {
	ctx := context.Background()
	g.Log().Debugf(ctx, "执行任务：清理超过%v天的定时任务执行日志", days)
	return service.SysJobLog().ClearJobLogByDays(ctx, gconv.Int(days))
}

func (t Task) Test() {
	ctx := context.Background()
	// 测试代码
	g.Log().Debugf(ctx, "执行任务：测试")
}
