// package system
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package system

import (
	"context"
	"strings"

	"xiuadmin/internal/dao"
	"xiuadmin/internal/library/contexts"
	"xiuadmin/internal/model"
	"xiuadmin/internal/model/entity"
	"xiuadmin/internal/model/request"
	"xiuadmin/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type sSysJobLog struct {
}

func NewSysJobLog() *sSysJobLog {
	return &sSysJobLog{}
}

func init() {
	service.RegisterSysJobLog(NewSysJobLog())
}

// Model 任务执行日志表无 deleted_at，删除为物理删除
func (s *sSysJobLog) List(ctx context.Context, query *model.SysJobLogListParam, pageInfo *request.PageInfo) (items []*model.SysJobLogListModel, total int, err error) {
	// 获取当前用户租户编码
	tenantId := contexts.GetTenantId(ctx)

	db := dao.SysJobLog.Ctx(ctx).Where(dao.SysJobLog.Columns().TenantId, tenantId)

	if query.JobId > 0 {
		db = db.Where(dao.SysJobLog.Columns().JobId, query.JobId)
	}

	if query.JobName != "" {
		db = db.WhereLike(dao.SysJobLog.Columns().JobName, "%"+strings.Trim(query.JobName, " ")+"%")
	}

	if query.Status != "" {
		db = db.Where(dao.SysJobLog.Columns().Status, query.Status)
	}

	db = applyDateRange(db, dao.SysJobLog.Columns().StartTime, query.Start, query.End)

	total, err = db.Count()
	if err != nil {
		return nil, 0, err
	}

	err = db.Page(pageInfo.Page, pageInfo.PageSize).OrderDesc(dao.SysJobLog.Columns().JobLogId).Scan(&items)
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (s *sSysJobLog) Delete(ctx context.Context, param *model.SysJobLogDeleteParam) (output *model.SysJobLogDeleteModel, err error) {
	tenantId := contexts.GetTenantId(ctx)
	_, err = dao.SysJobLog.Ctx(ctx).
		Where(dao.SysJobLog.Columns().TenantId, tenantId).
		WhereIn(dao.SysJobLog.Columns().JobLogId, param.JobLogIds).
		Delete()
	if err != nil {
		return nil, err
	}
	return &model.SysJobLogDeleteModel{JobLogIds: param.JobLogIds}, nil
}

func (s *sSysJobLog) Clean(ctx context.Context) error {
	tenantId := contexts.GetTenantId(ctx)
	_, err := dao.SysJobLog.Ctx(ctx).Where(dao.SysJobLog.Columns().TenantId, tenantId).Delete()
	return err
}

// ClearJobLogByDays 清理超过 days 天的任务执行日志，供内置定时任务 clear_job_log_by_days 调用
func (s *sSysJobLog) ClearJobLogByDays(ctx context.Context, days int) error {
	if days <= 0 {
		return gerror.New("日志保留天数必须大于0")
	}
	// 保留最近 days 天（按开始时间精确到时分秒），删除更早的记录。
	cutoff := gtime.Now().AddDate(0, 0, -days)
	_, err := dao.SysJobLog.Ctx(ctx).
		WhereLT(dao.SysJobLog.Columns().StartTime, cutoff).
		Delete()
	if err != nil {
		g.Log().Error(ctx, "sSysJobLog.ClearJobLogByDays error:%v", err)
	}
	return err
}

// RealWrite 任务执行日志落库，供任务调度埋点调用；写失败仅记文件日志
func (s *sSysJobLog) RealWrite(ctx context.Context, data entity.SysJobLog) (err error) {
	_, err = dao.SysJobLog.Ctx(ctx).Data(data).Insert()
	if err != nil {
		g.Log().Error(ctx, "sSysJobLog.RealWrite error:%v,data:%+v", err, data)
	}
	return
}
