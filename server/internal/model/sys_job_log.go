// package model
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package model

import "xiuadmin/internal/model/entity"

// SysJobLogListParam 任务执行日志列表查询参数
type SysJobLogListParam struct {
	JobId    int64  `json:"jobId"`    // 任务ID
	JobName  string `json:"jobName"`  // 任务名称
	Status   string `json:"status"`   // 执行状态（0成功 1失败）
	Start    string `json:"start"`    // 开始时间范围
	End      string `json:"end"`      // 结束时间范围
}

// SysJobLogListModel 任务执行日志列表项
type SysJobLogListModel struct {
	entity.SysJobLog
}

// SysJobLogDeleteParam 任务执行日志删除参数
type SysJobLogDeleteParam struct {
	JobLogIds []int64 `json:"jobLogIds"` // 日志主键
}

// SysJobLogDeleteModel 任务执行日志删除返回
type SysJobLogDeleteModel struct {
	JobLogIds []int64 `json:"jobLogIds"`
}
