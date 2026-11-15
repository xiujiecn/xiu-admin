// package consts
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package consts

import "strings"

// 操作日志业务类型枚举（与若依对齐）
var (
	OperLogBusinessOther  = 0 // 其它
	OperLogBusinessInsert = 1 // 新增
	OperLogBusinessUpdate = 2 // 修改
	OperLogBusinessDelete = 3 // 删除
	OperLogBusinessExport = 5 // 导出
	OperLogBusinessImport = 6 // 导入
	OperLogBusinessExec   = 9 // 其它操作（执行一次等）
)

// OperLogOperatorType 操作类别
var (
	OperLogOperatorOther  = 0 // 其它（含未登录接口）
	OperLogOperatorAdmin  = 1 // 后台用户
	OperLogOperatorMobile = 2 // 手机端用户
)

// operLogTitleMap 请求路径前缀 -> 模块标题，用于操作日志 title 字段
// 匹配规则：取 path 前两段（如 /system/user）作 key 匹配，未命中时兜底取模块段
var operLogTitleMap = map[string]string{
	"/system/user":       "用户管理",
	"/system/role":       "角色管理",
	"/system/menu":       "菜单管理",
	"/system/dept":       "部门管理",
	"/system/post":       "岗位管理",
	"/system/dict":       "字典管理",
	"/system/config":     "参数设置",
	"/system/notice":     "通知公告",
	"/system/tenant":     "租户管理",
	"/system/client":     "客户端管理",
	"/system/oss":        "对象存储",
	"/system/job":        "定时任务",
	"/system/oper-log":   "操作日志",
	"/system/logininfor": "登录日志",
	"/monitor/server":    "服务监控",
	"/monitor/cache":     "缓存监控",
	"/monitor/online":    "在线用户",
	"/gen":               "代码生成",
}

// operLogBusinessTypeSuffixMap 请求路径后缀 -> 业务类型，精确匹配避免 /edit-status 误判
var operLogBusinessTypeSuffixMap = []struct {
	suffix  string
	bizType int
}{
	{"/add", OperLogBusinessInsert},
	{"/edit", OperLogBusinessUpdate},
	{"/status", OperLogBusinessUpdate},
	{"/delete", OperLogBusinessDelete},
	{"/export", OperLogBusinessExport},
	{"/import", OperLogBusinessImport},
	{"/clean", OperLogBusinessDelete},
	{"/exec", OperLogBusinessExec},
}

// operLogSensitiveKeys 操作日志参数脱敏字段（不区分大小写）
var operLogSensitiveKeys = []string{
	"password", "pwd", "repassword", "oldpassword", "newpassword",
	"secret", "token", "accesstoken", "refreshtoken", "authcode",
}

// 操作日志参数/结果/错误信息入库截断上限（表字段 varchar(4000)，留余量按字符计）
const (
	OperLogTruncateLen    = 2000
	OperLogTruncateSuffix = "…(截断)"
	OperLogExportMaxRows  = 10000 // 单次导出上限，避免大结果集拖垮内存
)

// GetOperLogTitle 根据请求路径推导模块标题，保证 title 不为空
func GetOperLogTitle(path string) string {
	trimmed := TrimApiPrefix(path)
	segments := strings.Split(strings.Trim(trimmed, "/"), "/")
	if len(segments) == 0 || segments[0] == "" {
		return "其它"
	}
	if len(segments) >= 2 {
		if title, ok := operLogTitleMap["/"+segments[0]+"/"+segments[1]]; ok {
			return title
		}
	}
	// 未命中映射表时兜底取模块段，避免 title 为空
	return segments[0]
}

// GetOperLogBusinessType 根据请求路径后缀精确推导业务类型，未命中返回 OperLogBusinessOther
func GetOperLogBusinessType(path string) int {
	trimmed := TrimApiPrefix(path)
	for _, item := range operLogBusinessTypeSuffixMap {
		if strings.HasSuffix(trimmed, item.suffix) {
			return item.bizType
		}
	}
	return OperLogBusinessOther
}

// IsSensitiveKey 判断参数字段名是否需要脱敏（不区分大小写）
func IsSensitiveKey(key string) bool {
	for _, sk := range operLogSensitiveKeys {
		if strings.EqualFold(key, sk) {
			return true
		}
	}
	return false
}

// TrimApiPrefix 去掉请求路径的 /api/v1 前缀
func TrimApiPrefix(path string) string {
	for _, prefix := range []string{"/api/v1", "/api"} {
		if strings.HasPrefix(path, prefix) {
			return strings.TrimPrefix(path, prefix)
		}
	}
	return path
}
