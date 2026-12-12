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
	"xiuadmin/internal/consts"
	"xiuadmin/internal/dao"
	"xiuadmin/internal/library/contexts"
	"xiuadmin/internal/library/xgorm/handler"
	"xiuadmin/internal/model"
	"xiuadmin/internal/model/do"
	"xiuadmin/internal/model/entity"
	"xiuadmin/internal/service"

	"github.com/gogf/gf/v2/container/gset"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

const noticeUserInsertBatchSize = 200

type sSysNotice struct {
}

func NewSysNotice() *sSysNotice {
	return &sSysNotice{}
}

func init() {
	service.RegisterSysNotice(NewSysNotice())
}

func (l *sSysNotice) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	if len(option) == 0 {
		option = append(option, &handler.Option{
			FilterTenant: true,
			FilterAuth:   true,
		})
	}
	return handler.Model(dao.SysNotice.Ctx(ctx), option...)
}

// noticeModel 返回绑定事务的公告模型，并沿用租户与数据权限过滤。
func (s *sSysNotice) noticeModel(ctx context.Context, tx gdb.TX) *gdb.Model {
	return handler.Model(tx.Model(dao.SysNotice.Table()), &handler.Option{
		FilterTenant: true,
		FilterAuth:   true,
	})
}

func (s *sSysNotice) List(ctx context.Context, param *model.SysNoticeListParam) (items []*model.SysNoticeListModel, total int, err error) {
	db := s.Model(ctx)

	if param.NoticeTitle != "" {
		db = db.WhereLike(dao.SysNotice.Columns().NoticeTitle, "%"+param.NoticeTitle+"%")
	}

	if param.NoticeType != "" {
		db = db.Where(dao.SysNotice.Columns().NoticeType, param.NoticeType)
	}

	if param.CreatedBy != "" {
		db = db.Where(dao.SysNotice.Columns().CreatedBy, param.CreatedBy)
	}

	if len(param.CreatedAt) == 2 {
		createdAt1 := gtime.NewFromStr(param.CreatedAt[0])
		createdAt2 := gtime.NewFromStr(param.CreatedAt[1])

		db = db.WhereBetween(dao.SysNotice.Columns().CreatedAt, createdAt1, createdAt2.EndOfDay())
	}

	db = db.OrderDesc(dao.SysNotice.Columns().NoticeId)

	total, err = db.Count()
	if err != nil {
		return nil, 0, err
	}

	err = db.Page(param.Page, param.PageSize).WithAll().Scan(&items)
	if err != nil {
		return nil, 0, err
	}

	return
}

// resolveNoticeUserIds 解析公告投递目标用户。部门/全员按主键游标分批读取，
// 不再依赖固定单页上限，避免大租户投递漏人。
func (s *sSysNotice) resolveNoticeUserIds(ctx context.Context, noticeRange int, deptIdList, userIdList []int64) (*gset.IntSet, error) {
	userIds := gset.NewIntSet()
	switch noticeRange {
	case consts.NoticeRangeUser:
		userIds.Add(gconv.Ints(userIdList)...)
	case consts.NoticeRangeDept:
		ids, err := service.SysUser().ListIdsForNotice(ctx, deptIdList)
		if err != nil {
			return nil, err
		}
		userIds.Add(gconv.Ints(ids)...)
	case consts.NoticeRangeAll:
		ids, err := service.SysUser().ListIdsForNotice(ctx, nil)
		if err != nil {
			return nil, err
		}
		userIds.Add(gconv.Ints(ids)...)
	}
	return userIds, nil
}

// insertNoticeUserList 分批写入收件记录，避免单条 SQL 过大。
func (s *sSysNotice) insertNoticeUserList(ctx context.Context, tx gdb.TX, userIds []int, param *entity.SysNotice) error {
	if len(userIds) == 0 {
		return nil
	}

	rows := make([]*model.SysNoticeUserEditParam, 0, len(userIds))
	for _, userId := range userIds {
		rows = append(rows, &model.SysNoticeUserEditParam{
			NoticeId:      param.NoticeId,
			NoticeTitle:   param.NoticeTitle,
			NoticeType:    param.NoticeType,
			NoticeContent: string(param.NoticeContent),
			Status:        param.Status,
			UserId:        int64(userId),
			IsRead:        0,
			Remark:        param.Remark,
			TenantId:      contexts.GetTenantId(ctx),
			CreatedDept:   contexts.GetDeptId(ctx),
			CreatedBy:     contexts.GetUserId(ctx),
			CreatedAt:     gtime.Now(),
			UpdatedBy:     contexts.GetUserId(ctx),
			UpdatedAt:     gtime.Now(),
		})
	}

	for start := 0; start < len(rows); start += noticeUserInsertBatchSize {
		end := start + noticeUserInsertBatchSize
		if end > len(rows) {
			end = len(rows)
		}
		if _, err := tx.Model(dao.SysNoticeUser.Table()).Data(rows[start:end]).OmitNil().Insert(); err != nil {
			return err
		}
	}
	return nil
}

// syncNoticeUserList 按目标收件人集合增删收件记录。普通编辑只增删差异并保留已读状态，
// reNotify 为真时才把保留收件人的已读状态重置为未读。
func (s *sSysNotice) syncNoticeUserList(ctx context.Context, tx gdb.TX, notice *entity.SysNotice, desired *gset.IntSet, reNotify bool) error {
	tenantId := contexts.GetTenantId(ctx)

	recipients := make([]struct {
		Id     int64 `orm:"id"`
		UserId int64 `orm:"user_id"`
	}, 0)
	if err := tx.Model(dao.SysNoticeUser.Table()).
		Where(dao.SysNoticeUser.Columns().NoticeId, notice.NoticeId).
		Where(dao.SysNoticeUser.Columns().TenantId, tenantId).
		Fields(dao.SysNoticeUser.Columns().Id, dao.SysNoticeUser.Columns().UserId).
		Scan(&recipients); err != nil {
		return err
	}

	existing := gset.NewIntSet()
	removeIds := make([]int64, 0)
	keepUserIds := make([]int, 0)
	for _, recipient := range recipients {
		if desired.Contains(int(recipient.UserId)) {
			existing.Add(int(recipient.UserId))
			keepUserIds = append(keepUserIds, int(recipient.UserId))
		} else {
			removeIds = append(removeIds, recipient.Id)
		}
	}

	if len(removeIds) > 0 {
		if _, err := tx.Model(dao.SysNoticeUser.Table()).
			WhereIn(dao.SysNoticeUser.Columns().Id, removeIds).
			Where(dao.SysNoticeUser.Columns().TenantId, tenantId).
			Delete(); err != nil {
			return err
		}
	}

	if len(keepUserIds) > 0 {
		snapshot := do.SysNoticeUser{
			NoticeTitle:   notice.NoticeTitle,
			NoticeType:    notice.NoticeType,
			NoticeContent: notice.NoticeContent,
			Status:        notice.Status,
			Remark:        notice.Remark,
			UpdatedBy:     contexts.GetUserId(ctx),
			UpdatedAt:     gtime.Now(),
		}
		if reNotify {
			snapshot.IsRead = 0
		}
		if _, err := tx.Model(dao.SysNoticeUser.Table()).
			Where(dao.SysNoticeUser.Columns().NoticeId, notice.NoticeId).
			Where(dao.SysNoticeUser.Columns().TenantId, tenantId).
			WhereIn(dao.SysNoticeUser.Columns().UserId, keepUserIds).
			Data(snapshot).Update(); err != nil {
			return err
		}
	}

	addUserIds := make([]int, 0)
	for _, userId := range desired.Slice() {
		if !existing.Contains(userId) {
			addUserIds = append(addUserIds, userId)
		}
	}
	return s.insertNoticeUserList(ctx, tx, addUserIds, notice)
}

func (s *sSysNotice) Add(ctx context.Context, param *model.SysNoticeAddParam) (err error) {
	if param == nil || param.NoticeTitle == "" {
		return errors.New("公告标题不能为空")
	}
	if param.NoticeType == "" {
		return errors.New("公告类型不能为空")
	}
	if param.NoticeContent == "" {
		return errors.New("公告内容不能为空")
	}
	if param.NoticeRange == 0 {
		return errors.New("公告范围不能为空")
	}
	if param.NoticeRange != consts.NoticeRangeAll &&
		param.NoticeRange != consts.NoticeRangeDept &&
		param.NoticeRange != consts.NoticeRangeUser {
		return errors.New("公告范围不合法")
	}
	// 收件记录按公告状态过滤，状态缺省时与表默认值保持一致，避免收件箱看不到新公告。
	if param.Status == "" {
		param.Status = consts.SysStatusNormal
	}

	data := do.SysNotice{}
	gconv.Struct(param, &data)
	if param.NoticeRange == consts.NoticeRangeDept {
		if len(param.DeptIdList) == 0 {
			return errors.New("通知组织ID列表不能为空")
		}
		deptIds, err := json.Marshal(param.DeptIdList)
		if err != nil {
			return err
		}
		data.DeptIds = string(deptIds)
	}

	if param.NoticeRange == consts.NoticeRangeUser {
		if len(param.UserIdList) == 0 {
			return errors.New("通知用户ID列表不能为空")
		}
		userIds, err := json.Marshal(param.UserIdList)
		if err != nil {
			return err
		}
		data.UserIds = string(userIds)
	}

	data.TenantId = contexts.GetTenantId(ctx)
	data.CreatedDept = contexts.GetDeptId(ctx)
	data.CreatedBy = contexts.GetUserId(ctx)
	data.CreatedAt = gtime.Now()
	data.UpdatedBy = contexts.GetUserId(ctx)
	data.UpdatedAt = gtime.Now()

	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		id, err := s.noticeModel(ctx, tx).Data(data).OmitEmptyData().InsertAndGetId()
		if err != nil {
			return err
		}
		if id <= 0 {
			return errors.New("新增公告失败")
		}
		data.NoticeId = id

		userIds, err := s.resolveNoticeUserIds(ctx, param.NoticeRange, param.DeptIdList, param.UserIdList)
		if err != nil {
			return err
		}
		if userIds.Size() == 0 {
			return nil
		}

		notice := &entity.SysNotice{}
		gconv.Struct(data, notice)
		return s.insertNoticeUserList(ctx, tx, userIds.Slice(), notice)
	})
}

func (s *sSysNotice) Edit(ctx context.Context, param *model.SysNoticeEditParam) (err error) {
	if param == nil || param.NoticeId == 0 {
		return errors.New("公告ID不能为空")
	}
	if param.NoticeTitle == nil || *param.NoticeTitle == "" {
		return errors.New("公告标题不能为空")
	}
	if param.NoticeType == nil || *param.NoticeType == "" {
		return errors.New("公告类型不能为空")
	}
	if param.NoticeContent == nil || len(*param.NoticeContent) == 0 {
		return errors.New("公告内容不能为空")
	}
	if param.NoticeRange != consts.NoticeRangeAll &&
		param.NoticeRange != consts.NoticeRangeDept &&
		param.NoticeRange != consts.NoticeRangeUser {
		return errors.New("公告范围不合法")
	}

	data := do.SysNotice{}
	gconv.Struct(param, &data)
	if param.NoticeRange == consts.NoticeRangeDept {
		if len(param.DeptIdList) == 0 {
			return errors.New("通知组织ID列表不能为空")
		}
		deptIds, err := json.Marshal(param.DeptIdList)
		if err != nil {
			return err
		}
		data.DeptIds = string(deptIds)
	}

	if param.NoticeRange == consts.NoticeRangeUser {
		if len(param.UserIdList) == 0 {
			return errors.New("通知用户ID列表不能为空")
		}
		userIds, err := json.Marshal(param.UserIdList)
		if err != nil {
			return err
		}
		data.UserIds = string(userIds)
	}
	data.TenantId = contexts.GetTenantId(ctx)
	data.NoticeContent = []byte(*param.NoticeContent)
	data.UpdatedBy = contexts.GetUserId(ctx)
	data.UpdatedAt = gtime.Now()

	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		m := s.noticeModel(ctx, tx).Where(dao.SysNotice.Columns().NoticeId, param.NoticeId)
		if _, err := m.Data(data).OmitEmptyData().Update(); err != nil {
			return err
		}

		// 以事务内重新读取的公告快照同步收件记录；同时确认公告属于当前租户/数据范围。
		notice := &entity.SysNotice{}
		if err := s.noticeModel(ctx, tx).Where(dao.SysNotice.Columns().NoticeId, param.NoticeId).Scan(notice); err != nil {
			return err
		}
		if notice.NoticeId == 0 {
			return gerror.NewCode(consts.CodeNoPermission, "公告不存在或无权操作")
		}

		userIds, err := s.resolveNoticeUserIds(ctx, param.NoticeRange, param.DeptIdList, param.UserIdList)
		if err != nil {
			return err
		}
		return s.syncNoticeUserList(ctx, tx, notice, userIds, param.ReNotify)
	})
}

func (s *sSysNotice) Delete(ctx context.Context, param *model.SysNoticeDeleteParam) (err error) {
	if param == nil || len(param.NoticeIds) == 0 {
		return errors.New("公告ID不能为空")
	}

	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 先按当前租户/数据范围解析可删除的公告，避免跨租户删除收件记录。
		rows := make([]struct {
			NoticeId int64 `orm:"notice_id"`
		}, 0)
		if err := s.noticeModel(ctx, tx).
			Fields(dao.SysNotice.Columns().NoticeId).
			WhereIn(dao.SysNotice.Columns().NoticeId, param.NoticeIds).
			Scan(&rows); err != nil {
			return err
		}
		noticeIds := make([]int64, 0, len(rows))
		for _, row := range rows {
			noticeIds = append(noticeIds, row.NoticeId)
		}
		if len(noticeIds) == 0 {
			return nil
		}

		if _, err := s.noticeModel(ctx, tx).
			WhereIn(dao.SysNotice.Columns().NoticeId, noticeIds).
			Delete(); err != nil {
			return err
		}

		_, err := tx.Model(dao.SysNoticeUser.Table()).
			WhereIn(dao.SysNoticeUser.Columns().NoticeId, noticeIds).
			Where(dao.SysNoticeUser.Columns().TenantId, contexts.GetTenantId(ctx)).
			Delete()
		return err
	})
}

func (s *sSysNotice) View(ctx context.Context, param *model.SysNoticeViewParam) (data *model.SysNoticeViewModel, err error) {
	if param == nil || param.NoticeId == 0 {
		return nil, errors.New("公告ID不能为空")
	}
	data = &model.SysNoticeViewModel{}
	err = s.Model(ctx).Where(dao.SysNotice.Columns().NoticeId, param.NoticeId).Scan(&data)
	g.Log().Debugf(ctx, "data: %+v", string(data.NoticeContent))
	if err != nil {
		return nil, err
	}
	if data.UserIds != "" {
		json.Unmarshal([]byte(data.UserIds), &data.UserIdList)
	}
	if data.DeptIds != "" {
		json.Unmarshal([]byte(data.DeptIds), &data.DeptIdList)
	}
	return
}
