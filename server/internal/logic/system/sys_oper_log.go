// package system
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package system

import (
	"context"
	"fmt"
	"strings"

	"xiuadmin/internal/consts"
	"xiuadmin/internal/dao"
	"xiuadmin/internal/library/contexts"
	"xiuadmin/internal/library/errorx"
	"xiuadmin/internal/library/mcache"
	"xiuadmin/internal/model"
	"xiuadmin/internal/model/entity"
	"xiuadmin/internal/model/request"
	"xiuadmin/internal/service"
	"xiuadmin/utility"
	"xiuadmin/utility/convert"
	"xiuadmin/utility/excel"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sSysOperLog struct {
}

func NewSysOperLog() *sSysOperLog {
	return &sSysOperLog{}
}

func init() {
	service.RegisterSysOperLog(NewSysOperLog())
}

func (s *sSysOperLog) GetOperLogList(ctx context.Context, query *model.SysOperLogListParam, page *request.PageInfo) (items []*model.SysOperLogListModel, total int, err error) {
	// 获取当前用户租户编码
	tenantId := contexts.GetTenantId(ctx)

	db := dao.SysOperLog.Ctx(ctx).Where(dao.SysOperLog.Columns().TenantId, tenantId)

	if query.Title != "" {
		db = db.WhereLike(dao.SysOperLog.Columns().Title, "%"+query.Title+"%")
	}

	if query.BusinessType != "" {
		db = db.Where(dao.SysOperLog.Columns().BusinessType, query.BusinessType)
	}

	if query.Method != "" {
		db = db.WhereLike(dao.SysOperLog.Columns().Method, "%"+query.Method+"%")
	}

	if query.OperName != "" {
		db = db.WhereLike(dao.SysOperLog.Columns().OperName, "%"+strings.Trim(query.OperName, " ")+"%")
	}

	if query.OperIp != "" {
		db = db.WhereLike(dao.SysOperLog.Columns().OperIp, "%"+strings.Trim(query.OperIp, " ")+"%")
	}

	if query.Status != "" {
		db = db.Where(dao.SysOperLog.Columns().Status, query.Status)
	}

	db = applyDateRange(db, dao.SysOperLog.Columns().OperTime, query.Start, query.End)

	total, err = db.Count()
	if err != nil {
		return nil, 0, err
	}

	err = db.Page(page.Page, page.PageSize).OrderDesc(dao.SysOperLog.Columns().OperId).Scan(&items)
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// AnalysisLog 组装操作日志采集数据：模块标题、业务类型、操作类别、参数脱敏与超长截断
func (s *sSysOperLog) AnalysisLog(ctx context.Context) (data *model.SysOperLogAddParam, err error) {
	ctxData := contexts.Get(ctx)
	request := ghttp.RequestFromCtx(ctx)
	handlerResponse := request.GetHandlerResponse() // 响应结果
	param := request.GetMap()                       // 请求参数
	path := request.URL.Path

	res := gconv.Map(handlerResponse)
	deptName := ""
	operName := ""
	businessType := consts.OperLogBusinessOther
	operatorType := consts.OperLogOperatorOther
	status := 0
	costTime := gtime.Now().Sub(gtime.New(request.EnterTime)).Milliseconds()
	message := ""
	if ctxData != nil && ctxData.User != nil {
		deptName, _ = mcache.GetDeptName(ctx, ctxData.User.DeptId)
		operName = ctxData.User.Username
		// 已登录的操作请求标记为后台用户
		operatorType = consts.OperLogOperatorAdmin
	}
	jsonResult := ""
	var code gcode.Code = gcode.CodeOK
	if erro := request.GetError(); erro != nil {
		status = 1
		code = gerror.Code(erro)
		message = gjson.New(g.Map{
			"code":    code,
			"message": errorx.SafeMessage(erro),
		}).String()
		message = truncateOperLogText(message)
	} else {
		status = 0
		if b, err := gjson.Encode(maskSensitiveResult(res)); err == nil {
			jsonResult = truncateOperLogText(string(b))
		}
	}
	// 业务类型按路径后缀精确匹配，避免 /edit-status 等被误判
	businessType = consts.GetOperLogBusinessType(path)
	// 模块标题按路径前缀推导，兜底取模块段，保证不为空
	title := consts.GetOperLogTitle(path)
	url := request.URL.String()
	if len(url) > 100 {
		url = url[:100] + "..."
	}
	operParam := maskSensitiveParams(param)
	operParam = truncateOperLogText(operParam)
	data = &model.SysOperLogAddParam{
		TenantId:      contexts.GetTenantId(ctx),
		Title:         title,
		BusinessType:  businessType,
		Method:        request.URL.Path,
		RequestMethod: request.Method,
		OperatorType:  operatorType,
		OperName:      operName,
		DeptName:      deptName,
		OperUrl:       url,
		OperIp:        utility.GetClientIp(ctx),
		OperLocation:  utility.GetCityByIp(utility.GetClientIp(ctx)),
		OperParam:     operParam,
		JsonResult:    jsonResult,
		Status:        status,
		ErrorMsg:      message,
		OperTime:      gtime.Now(),
		CostTime:      costTime,
	}
	return data, nil
}

// maskSensitiveParams 参数脱敏：命中敏感字段（password/token 等）的值替换为 ******
func maskSensitiveParams(param map[string]interface{}) string {
	if len(param) > 0 {
		masked := make(map[string]interface{}, len(param))
		for k, v := range param {
			if consts.IsSensitiveKey(k) {
				masked[k] = "******"
			} else {
				masked[k] = v
			}
		}
		return gconv.String(masked)
	}
	return ""
}

// maskSensitiveResult 响应结果脱敏：登录/刷新接口会把 accessToken 放在响应体里，
// 不能原样写进操作日志。
func maskSensitiveResult(value any) any {
	switch data := value.(type) {
	case map[string]any:
		for key, item := range data {
			if consts.IsSensitiveKey(key) {
				data[key] = "******"
			} else {
				data[key] = maskSensitiveResult(item)
			}
		}
		return data
	case []any:
		for i, item := range data {
			data[i] = maskSensitiveResult(item)
		}
		return data
	default:
		return value
	}
}

// truncateOperLogText 超长内容截断保留前缀，而非整体丢弃
func truncateOperLogText(text string) string {
	if len(text) <= consts.OperLogTruncateLen {
		return text
	}
	return text[:consts.OperLogTruncateLen] + consts.OperLogTruncateSuffix
}

func (s *sSysOperLog) Delete(ctx context.Context, param *model.SysOperLogDeleteParam) (output *model.SysOperLogDeleteModel, err error) {
	tenantId := contexts.GetTenantId(ctx)
	_, err = dao.SysOperLog.Ctx(ctx).
		Where(dao.SysOperLog.Columns().TenantId, tenantId).
		WhereIn(dao.SysOperLog.Columns().OperId, param.OperIds).
		Delete()
	if err != nil {
		return nil, err
	}
	return &model.SysOperLogDeleteModel{OperIds: param.OperIds}, nil
}

func (s *sSysOperLog) Clean(ctx context.Context) error {
	tenantId := contexts.GetTenantId(ctx)
	_, err := dao.SysOperLog.Ctx(ctx).Where(dao.SysOperLog.Columns().TenantId, tenantId).Delete()
	return err
}

func (s *sSysOperLog) Export(ctx context.Context, param *model.SysOperLogExportParam) (output *model.SysOperLogExportModel, err error) {
	if param.Page == 0 {
		param.Page = 1
	}
	if param.PageSize == 0 || param.PageSize > consts.OperLogExportMaxRows {
		param.PageSize = consts.OperLogExportMaxRows
	}
	items, total, err := s.GetOperLogList(ctx, param.SysOperLogListParam, &request.PageInfo{Page: param.Page, PageSize: param.PageSize})
	if err != nil {
		return
	}

	// 字段的排序是依据tags的字段顺序
	tags, err := convert.GetEntityDescTags(model.SysOperLogExportModel{})
	if err != nil {
		return
	}

	var (
		fileName  = "操作日志列表-" + gctx.CtxId(ctx)
		sheetName = fmt.Sprintf("索引条件共%v行,当前导出第%v页,本页共%v行", total, param.Page, len(items))
		exports   []model.SysOperLogExportModel
	)
	if err = gconv.Scan(items, &exports); err != nil {
		return
	}
	err = excel.ExportByStructs(ctx, tags, exports, fileName, sheetName)
	output = &model.SysOperLogExportModel{}
	return
}

func (s *sSysOperLog) ClearOperationLogByDays(ctx context.Context, days int) error {
	if days <= 0 {
		return gerror.New("日志保留天数必须大于0")
	}
	// 保留最近 days 天（按操作时间精确到时分秒），删除更早的记录。
	cutoff := gtime.Now().AddDate(0, 0, -days)
	_, err := dao.SysOperLog.Ctx(ctx).
		WhereLT(dao.SysOperLog.Columns().OperTime, cutoff).
		Delete()
	return err
}

func (s *sSysOperLog) RealWrite(ctx context.Context, data entity.SysOperLog) (err error) {
	_, err = dao.SysOperLog.Ctx(ctx).Data(data).Insert()
	if err != nil {
		g.Log().Error(ctx, "sSysOperLog.RealWrite error:%v,data:%+v", err, data)
	}
	return
}
