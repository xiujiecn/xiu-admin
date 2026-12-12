// package system
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package system

import (
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"
)

// applyDateRange 对 datetime 列应用日期区间查询。
// 起日含零点；结束日为纯日期时按“次日零点不含”处理，避免漏掉结束日白天数据；
// 结束时间带时分秒时按 <= 原值处理。
func applyDateRange(m *gdb.Model, column, start, end string) *gdb.Model {
	if start != "" {
		m = m.WhereGTE(column, start)
	}
	if end == "" {
		return m
	}
	if len(end) == len("2006-01-02") {
		if endTime := gtime.NewFromStr(end); endTime != nil {
			return m.WhereLT(column, endTime.AddDate(0, 0, 1))
		}
	}
	return m.WhereLTE(column, end)
}
