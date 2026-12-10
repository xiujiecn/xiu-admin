// Package errorx
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package errorx

import (
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

// DefaultSystemMessage 对外统一错误文案。数据库/内部错误的原文只允许进服务端日志。
const DefaultSystemMessage = "系统繁忙，请稍后重试"

// sensitiveMarkers 数据库错误、SQL 原文与口令散列的识别标记。
// GoFrame 的 gdb 会把 FormatSqlWithArgs（完整 SQL + 绑定参数）包进错误链，
// 错误码不一定是 CodeDbOperationError（业务层可能再 Wrap），因此需要文本兜底。
var sensitiveMarkers = []string{
	"sql:",
	"INSERT INTO",
	"UPDATE `",
	"DELETE FROM",
	"SELECT ",
	"Duplicate entry",
	"Unknown column",
	"Data too long",
	"Data truncated",
	"foreign key constraint",
	"FormatSqlWithArgs",
	"$2a$",
	"$2b$",
}

// SafeMessage 返回可安全下发给客户端的错误文案。
// 业务错误（中文提示、参数校验提示）原样返回；数据库/内部错误与疑似含 SQL、
// 散列的错误统一替换为通用文案。完整错误请由调用方写入服务端日志。
func SafeMessage(err error) string {
	if err == nil {
		return ""
	}
	switch gerror.Code(err) {
	case gcode.CodeDbOperationError, gcode.CodeInternalError, gcode.CodeInternalPanic:
		return DefaultSystemMessage
	}
	msg := err.Error()
	lower := strings.ToLower(msg)
	for _, marker := range sensitiveMarkers {
		if strings.Contains(lower, strings.ToLower(marker)) {
			return DefaultSystemMessage
		}
	}
	return msg
}
