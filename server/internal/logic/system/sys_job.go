// package system
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package system

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"

	"xiuadmin/internal/consts"
	"xiuadmin/internal/dao"
	"xiuadmin/internal/library/contexts"
	"xiuadmin/internal/library/xgorm/handler"
	"xiuadmin/internal/model"
	"xiuadmin/internal/model/do"
	"xiuadmin/internal/model/entity"
	"xiuadmin/internal/model/request"
	"xiuadmin/internal/service"
	"xiuadmin/internal/tasks"
)

func init() {
	service.RegisterSysJob(NewSysJob())
}

type sSysJob struct{}

func NewSysJob() *sSysJob {
	return &sSysJob{}
}

func (s *sSysJob) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	if len(option) == 0 {
		option = append(option, &handler.Option{
			FilterTenant: true,
			FilterAuth:   true,
		})
	}
	return handler.Model(dao.SysJob.Ctx(ctx), option...)
}

func (c *sSysJob) List(ctx context.Context, query *model.SysJobListParam, pageInfo *request.PageInfo) (Data []*model.SysJobListModel, total int, err error) {
	m := c.Model(ctx)
	if query.JobName != "" {
		m = m.WhereLike(dao.SysJob.Columns().JobName, "%"+strings.Trim(query.JobName, " ")+"%")
	}
	if query.JobGroup != "" {
		m = m.Where(dao.SysJob.Columns().JobGroup, query.JobGroup)
	}
	if query.Status != "" {
		m = m.Where(dao.SysJob.Columns().Status, query.Status)
	}
	t, err := m.Count()
	if err != nil {
		return nil, 0, err
	}
	Data = make([]*model.SysJobListModel, 0)
	if err := m.Page(pageInfo.Page, pageInfo.PageSize).Order(dao.SysJob.Columns().JobId, "DESC").Scan(&Data); err != nil {
		return nil, 0, err
	}
	return Data, t, nil
}

func (c *sSysJob) View(ctx context.Context, jobId int64) (Data *model.SysJobViewModel, err error) {
	m := c.Model(ctx)
	Data = &model.SysJobViewModel{}
	if err := m.Where(dao.SysJob.Columns().JobId, jobId).Scan(&Data); err != nil {
		return nil, err
	}

	return Data, nil
}

func (c *sSysJob) Add(ctx context.Context, jobAdd *model.SysJobAddModel) (LastInsertId int64, err error) {
	claims := contexts.GetUser(ctx)
	if claims == nil {
		return 0, gerror.NewCode(gcode.CodeMissingParameter, "用户信息不存在")
	}

	//获取task目录下是否绑定对应的方法
	_, exist := tasks.TasksInstance(ctx).CheckFuncName(jobAdd.InvokeTarget)
	if !exist {
		errInfo := fmt.Sprintf("没有绑定对应的方法:%s", jobAdd.InvokeTarget)
		return 0, gerror.New(errInfo)
	}

	jobAdd.CreatedDept = claims.BaseClaims.DeptId
	jobAdd.TenantId = claims.BaseClaims.TenantId
	jobAdd.CreatedAt = gtime.Now()
	jobAdd.CreatedBy = claims.BaseClaims.ID
	jobAdd.UpdatedAt = gtime.Now()
	jobAdd.UpdatedBy = claims.BaseClaims.ID

	result, err := c.Model(ctx).Data(jobAdd).Insert()
	if err != nil {
		return 0, err
	}
	lastInsertId, _ := result.LastInsertId()
	if lastInsertId > 0 && jobAdd.Status == consts.SysJobStatusNormal {
		job := &model.SysJobViewModel{}
		if err := c.Model(ctx).Where(dao.SysJob.Columns().JobId, lastInsertId).Scan(&job); err != nil {
			return lastInsertId, err
		}
		//任务启动
		if err = c.taskRun(ctx, &job.SysJob); err != nil {
			// 写入已成功但调度未注册：同步置为停用，避免列表显示正常却不会执行。
			_ = c.disableJob(ctx, lastInsertId, jobAdd.TenantId)
			return lastInsertId, gerror.Wrapf(err, "任务已保存，但调度注册失败，已置为停用")
		}
	}

	return result.LastInsertId()
}

func (c *sSysJob) Update(ctx context.Context, jobUpdate *model.SysJobUpdateModel) (RowsAffected int64, err error) {
	claims := contexts.GetUser(ctx)
	if claims == nil {
		return 0, gerror.NewCode(gcode.CodeMissingParameter, "用户信息不存在")
	}
	//获取task目录下是否绑定对应的方法
	_, exist := tasks.TasksInstance(ctx).CheckFuncName(jobUpdate.InvokeTarget)
	if !exist {
		errInfo := fmt.Sprintf("没有绑定对应的方法:%s", jobUpdate.InvokeTarget)
		return 0, gerror.New(errInfo)
	}

	// 先取旧快照：停用或更换调用目标时，必须按旧键移除原有调度。
	oldJob := &model.SysJobViewModel{}
	if err := c.Model(ctx).Where(dao.SysJob.Columns().JobId, jobUpdate.JobId).Scan(oldJob); err != nil {
		return 0, err
	}
	if oldJob.JobId == 0 {
		return 0, gerror.NewCode(consts.CodeNoPermission, "任务不存在或无权操作")
	}

	data := do.SysJob{
		JobName:        jobUpdate.JobName,
		JobParams:      jobUpdate.JobParams,
		JobGroup:       jobUpdate.JobGroup,
		InvokeTarget:   jobUpdate.InvokeTarget,
		CronExpression: jobUpdate.CronExpression,
		MisfirePolicy:  jobUpdate.MisfirePolicy,
		Concurrent:     jobUpdate.Concurrent,
		Status:         jobUpdate.Status,
		Remark:         jobUpdate.Remark,
		UpdatedBy:      claims.BaseClaims.ID,
		UpdatedAt:      gtime.Now(),
	}
	result, err := c.Model(ctx).Where(dao.SysJob.Columns().JobId, jobUpdate.JobId).Data(data).Update()
	if err != nil {
		return 0, err
	}
	row, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	// 无条件按旧键移除：Remove 幂等，同时可清理历史上“库里已停用但调度仍在”的脏状态。
	if err = c.taskStop(ctx, &oldJob.SysJob); err != nil {
		return row, gerror.Wrapf(err, "任务配置已保存，但移除旧调度失败")
	}
	// 新状态为正常时按最新配置重新注册。
	if jobUpdate.Status == consts.SysJobStatusNormal {
		job := &model.SysJobViewModel{}
		if err = c.Model(ctx).Where(dao.SysJob.Columns().JobId, jobUpdate.JobId).Scan(&job); err != nil {
			return row, err
		}
		if err = c.taskRun(ctx, &job.SysJob); err != nil {
			_ = c.disableJob(ctx, jobUpdate.JobId, oldJob.TenantId)
			return row, gerror.Wrapf(err, "任务配置已保存，但调度注册失败，任务已停用")
		}
	}
	return row, nil
}

func (c *sSysJob) UpdateStatus(ctx context.Context, jobUpdate *model.SysJobUpdateStatusModel) (RowsAffected int64, err error) {
	claims := contexts.GetUser(ctx)
	if claims == nil {
		return 0, gerror.NewCode(gcode.CodeMissingParameter, "用户信息不存在")
	}

	exists := &model.SysJobViewModel{}
	if err := c.Model(ctx).Where(dao.SysJob.Columns().JobId, jobUpdate.JobId).Scan(&exists); err != nil {
		return 0, err
	}
	if exists.JobId == 0 {
		return 0, gerror.NewCode(consts.CodeNoPermission, "任务不存在或无权操作")
	}

	updateStatus := func() (int64, error) {
		data := do.SysJob{
			Status:    jobUpdate.Status,
			UpdatedBy: claims.BaseClaims.ID,
			UpdatedAt: gtime.Now(),
		}
		result, updateErr := c.Model(ctx).Where(dao.SysJob.Columns().JobId, jobUpdate.JobId).Data(data).Update()
		if updateErr != nil {
			return 0, updateErr
		}
		return result.RowsAffected()
	}

	// 一次性任务先落库再触发：执行完成后会自动置为停用，
	// 若先执行后写库，快速任务可能被随后的状态更新覆盖回正常。
	if jobUpdate.Status == consts.SysJobStatusNormal && exists.MisfirePolicy == consts.SysJobMisfirePolicyOnce {
		row, updateErr := updateStatus()
		if updateErr != nil {
			return 0, updateErr
		}
		if err = c.taskRun(ctx, &exists.SysJob); err != nil {
			_ = c.disableJob(ctx, exists.JobId, exists.TenantId)
			return row, gerror.Wrapf(err, "调度注册失败，任务已置为停用")
		}
		return row, nil
	}

	if jobUpdate.Status == consts.SysJobStatusNormal {
		//任务启动
		if err = c.taskRun(ctx, &exists.SysJob); err != nil {
			return 0, gerror.Wrapf(err, "调度注册失败，任务保持原状态")
		}
	}
	if jobUpdate.Status == consts.SysJobStatusDisable {
		//任务停止
		if err = c.taskStop(ctx, &exists.SysJob); err != nil {
			return 0, err
		}
	}

	row, err := updateStatus()
	if err != nil {
		// 数据库状态写入失败时补偿调度器，避免数据库状态与实际调度分离。
		if jobUpdate.Status == consts.SysJobStatusNormal {
			_ = c.taskStop(ctx, &exists.SysJob)
		} else {
			_ = c.taskRun(ctx, &exists.SysJob)
		}
		return 0, err
	}
	return row, nil
}

// DisableAfterOnceExecution 一次性任务执行完成后自动停用，避免进程重启再次触发。
func (c *sSysJob) DisableAfterOnceExecution(ctx context.Context, jobId int64, tenantId string) error {
	if jobId <= 0 {
		return nil
	}
	return c.disableJob(ctx, jobId, tenantId)
}

// disableJob 将指定任务置为停用；调度失败补偿与一次性任务完成时使用。
func (c *sSysJob) disableJob(ctx context.Context, jobId int64, tenantId string) error {
	m := c.Model(ctx, &handler.Option{FilterTenant: false, FilterAuth: false}).
		Where(dao.SysJob.Columns().JobId, jobId)
	if tenantId != "" {
		m = m.Where(dao.SysJob.Columns().TenantId, tenantId)
	}
	_, err := m.Data(do.SysJob{
		Status:    consts.SysJobStatusDisable,
		UpdatedAt: gtime.Now(),
	}).Update()
	return err
}

// 任务启动
func (c *sSysJob) taskRun(ctx context.Context, job *entity.SysJob) error {
	//获取task目录下是否绑定对应的方法
	actualName, exist := tasks.TasksInstance(ctx).CheckFuncName(job.InvokeTarget)
	if !exist {
		errInfo := fmt.Sprintf("没有绑定对应的方法:%s", job.InvokeTarget)
		return gerror.New(errInfo)
	}

	//传参解析
	paramArr, err := tasks.TasksInstance(ctx).ParseParameters(job.JobParams)
	if err != nil {
		return err
	}

	taskData := tasks.Task{
		ID:            fmt.Sprintf("%s-job-%d", job.InvokeTarget, job.JobId),
		TaskType:      "Type-" + gconv.String(job.MisfirePolicy),
		MethodName:    actualName,
		Params:        paramArr,
		Explain:       job.JobName,
		TenantId:      job.TenantId,
		JobId:         job.JobId,
		JobGroup:      job.JobGroup,
		InvokeTarget:  job.InvokeTarget,
		JobParams:     job.JobParams,
		TriggerType:   consts.SysJobLogTriggerCron,
		MisfirePolicy: job.MisfirePolicy,
	}
	runPayload, _ := json.Marshal(taskData)
	if job.MisfirePolicy == consts.SysJobMisfirePolicyMulty {
		// entryID, err := tasks.TasksInstance().Cron(
		// 	job.Concurrent,
		// 	worker.WithTaskCtx(context.Background()),
		// 	worker.WithTaskUid(taskData.ID),           // 任务ID
		// 	worker.WithTaskGroup(taskData.MethodName), // 任务组
		// 	worker.WithTaskExpr(job.CronExpression),
		// 	worker.WithTaskTimeout(10),
		// 	worker.WithTaskReplace(true),
		// 	worker.WithTaskPayload(runPayload),
		// )
		entryID, err := tasks.TasksInstance(ctx).Cron(ctx, tasks.TaskOptions{
			Uid:        taskData.ID,
			Payload:    runPayload,
			Expr:       &job.CronExpression,
			Concurrent: job.Concurrent,
		})
		if err != nil {
			g.Log().Debug(ctx, taskData.MethodName, taskData.Explain, "启动任务失败")
			return err
		}
		g.Log().Debug(ctx, taskData.MethodName, taskData.Explain, "启动任务成功",
			"entryID", entryID, "CronExpression", job.CronExpression,
			"JobId", job.JobId,
			"JobName", job.JobName)
	} else {
		now := true
		err := tasks.TasksInstance(ctx).Once(ctx, tasks.TaskOptions{
			Uid:     taskData.ID,
			Now:     &now,
			Payload: runPayload,
		})
		if err != nil {
			g.Log().Debug(ctx, taskData.MethodName, taskData.Explain, "启动任务失败")
			return err
		}
	}

	return nil
}

func (c *sSysJob) taskStop(ctx context.Context, job *entity.SysJob) error {
	// 停止按稳定键移除，不再依赖方法名仍可解析：调用目标被删除后也要能清掉旧调度。
	taskJobId := fmt.Sprintf("%s-job-%d", job.InvokeTarget, job.JobId)

	err := tasks.TasksInstance(ctx).Remove(taskJobId)
	if err != nil {
		g.Log().Errorf(ctx, "任务 %s 停止失败: %v", job.JobName, err)
		return err
	}
	return nil
}

func (c *sSysJob) Delete(ctx context.Context, jobDelete *model.SysJobDeleteModel) (RowsAffected int64, err error) {
	claims, err := service.SysAuth().GetCurrentUser(ctx)
	if err != nil {
		return 0, err
	}

	jobs := &[]*model.SysJobViewModel{}
	if err = c.Model(ctx).WhereIn(dao.SysJob.Columns().JobId, jobDelete.JobIds).Scan(jobs); err != nil {
		return 0, err
	}
	for _, job := range *jobs {
		if job.Status == consts.SysJobStatusNormal {
			return 0, gerror.New("存在正常运行的任务，请先停止后再删除")
		}
	}
	// 删除前按稳定键清理调度，兼容历史遗留的“已停用但调度仍在”的脏状态。
	for _, job := range *jobs {
		if err = c.taskStop(ctx, &job.SysJob); err != nil {
			return 0, err
		}
	}

	jobDelete.DeletedAt = gtime.Now()
	jobDelete.DeletedBy = claims.BaseClaims.ID
	result, err := c.Model(ctx).WhereIn(dao.SysJob.Columns().JobId, jobDelete.JobIds).Data(do.SysJob{
		DeletedAt: jobDelete.DeletedAt,
		DeletedBy: jobDelete.DeletedBy,
	}).Update()

	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (c *sSysJob) Exec(ctx context.Context, jobId int64) error {
	exists := &model.SysJobViewModel{}
	err := c.Model(ctx).Where(dao.SysJob.Columns().JobId, jobId).Scan(&exists)
	if err != nil {
		return err
	}

	actualName, exist := tasks.TasksInstance(ctx).CheckFuncName(exists.InvokeTarget)
	if !exist {
		errInfo := fmt.Sprintf("没有绑定对应的方法:%s", exists.InvokeTarget)
		return gerror.New(errInfo)
	}

	//传参解析
	paramArr, err := tasks.TasksInstance(ctx).ParseParameters(exists.JobParams)
	if err != nil {
		g.Log().Error(ctx, "sSysJob.JobRun worker.ParseParameters", err)
		return err
	}

	taskData := tasks.Task{
		ID:            fmt.Sprintf("%s-job-%d", exists.InvokeTarget, exists.JobId),
		TaskType:      "Type-" + gconv.String(exists.MisfirePolicy),
		MethodName:    actualName,
		Params:        paramArr,
		Explain:       exists.JobName,
		TenantId:      exists.TenantId,
		JobId:         exists.JobId,
		JobGroup:      exists.JobGroup,
		InvokeTarget:  exists.InvokeTarget,
		JobParams:     exists.JobParams,
		TriggerType:   consts.SysJobLogTriggerManual,
		MisfirePolicy: exists.MisfirePolicy,
	}
	runPayload, _ := json.Marshal(taskData)
	now := true
	err = tasks.TasksInstance(ctx).Once(ctx, tasks.TaskOptions{
		Uid:     taskData.ID,
		Payload: runPayload,
		Now:     &now,
	})
	// 	worker.WithTaskCtx(context.Background()),
	// 	worker.WithTaskUid(taskData.ID),           // 任务ID
	// 	worker.WithTaskGroup(taskData.MethodName), // 任务组
	// 	worker.WithTaskTimeout(10),
	// 	worker.WithTaskNow(true),
	// 	worker.WithTaskReplace(true),
	// 	worker.WithTaskPayload(runPayload),
	// )

	if err != nil {
		errInfo := fmt.Sprintf(exists.InvokeTarget, taskData.Explain, "启动任务失败")
		return errors.New(errInfo)
	}
	return nil
}

// 查询所有的状态正常的任务列表，并进行初始注册。
// 一次性任务在启用时已执行，启动阶段不再注册，避免进程重启重放。
func (c *sSysJob) InitRegister() error {
	ctx := context.Background()
	g.Log().Debug(ctx, "初始化任务注册")
	jobs := &[]*model.SysJobViewModel{}
	err := c.Model(ctx, &handler.Option{FilterTenant: false, FilterAuth: false}).
		Where(dao.SysJob.Columns().Status, consts.SysJobStatusNormal).Scan(jobs)
	if err != nil {
		return err
	}
	failed := make([]string, 0)
	for _, job := range *jobs {
		if job.MisfirePolicy == consts.SysJobMisfirePolicyOnce {
			g.Log().Debugf(ctx, "初始化任务注册跳过一次性任务 %s(#%d)，并置为停用", job.JobName, job.JobId)
			if disableErr := c.disableJob(ctx, job.JobId, job.TenantId); disableErr != nil {
				g.Log().Errorf(ctx, "初始化注册任务 %s 置为停用失败: %v", job.JobName, disableErr)
			}
			continue
		}
		if err = c.taskRun(ctx, &job.SysJob); err != nil {
			g.Log().Errorf(ctx, "初始化注册任务 %s 失败: %v", job.JobName, err)
			// 注册失败的任务不能继续显示为正常，否则界面与调度器状态分离。
			if disableErr := c.disableJob(ctx, job.JobId, job.TenantId); disableErr != nil {
				g.Log().Errorf(ctx, "初始化注册任务 %s 置为停用失败: %v", job.JobName, disableErr)
			}
			failed = append(failed, fmt.Sprintf("%s(#%d): %v", job.JobName, job.JobId, err))
			continue
		}
		g.Log().Debugf(ctx, "初始化注册任务 %s 成功", job.JobName)
	}
	g.Log().Debugf(ctx, "初始化任务注册完成")
	if len(failed) > 0 {
		return gerror.Newf("有 %d 个任务注册失败并已置为停用：%s", len(failed), strings.Join(failed, "; "))
	}
	return nil
}
