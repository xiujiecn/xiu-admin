// package system
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package system

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"errors"
	"fmt"
	"net/smtp"
	"regexp"
	"slices"
	"strings"
	"time"
	"xiuadmin/internal/consts"
	"xiuadmin/internal/dao"
	"xiuadmin/internal/library/contexts"
	"xiuadmin/internal/library/event"
	"xiuadmin/internal/library/mcache"
	"xiuadmin/internal/library/xgorm/handler"
	"xiuadmin/internal/model"
	"xiuadmin/internal/model/do"
	"xiuadmin/internal/model/entity"
	"xiuadmin/internal/model/request"
	"xiuadmin/internal/service"
	"xiuadmin/utility"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/gclient"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"
	"gorm.io/gorm"
)

type sSysUser struct {
}

const (
	registerCodeDailyLimit = 5
	registerCodeTTL        = 6 * time.Hour
	registerCodeTryLimit   = 5
	registerCodeTryTTL     = 30 * time.Minute
	registerCodeIpLimit    = 10
	registerCodeIpTTL      = time.Hour
)

type registerSmsConfig struct {
	URL           string            `json:"url"`
	Method        string            `json:"method"`
	Headers       map[string]string `json:"headers"`
	BodyTemplate  string            `json:"bodyTemplate"`
	SuccessStatus int               `json:"successStatus"`
}

type registerEmailConfig struct {
	Host         string `json:"host"`
	Port         int    `json:"port"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	From         string `json:"from"`
	FromName     string `json:"fromName"`
	Subject      string `json:"subject"`
	BodyTemplate string `json:"bodyTemplate"`
	SSL          bool   `json:"ssl"`
}

func NewSysUser() *sSysUser {
	return &sSysUser{}
}

func init() {
	service.RegisterSysUser(NewSysUser())
}

func (l *sSysUser) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	if len(option) == 0 {
		option = append(option, &handler.Option{
			FilterTenant: true,
			FilterAuth:   true,
		})
	}
	return handler.Model(dao.SysUser.Ctx(ctx), option...)
}

// 根据用户名获取用户信息，不验证当前租户
func (l *sSysUser) GetUserByUsername(ctx context.Context, username string, tenantId string) (user *entity.SysUser, err error) {
	var data *entity.SysUser
	err = dao.SysUser.Ctx(ctx).
		Where(dao.SysUser.Columns().UserName, username).
		Where(dao.SysUser.Columns().TenantId, tenantId).
		WhereNull(dao.SysUser.Columns().DeletedAt).
		Scan(&data)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, gerror.NewCode(consts.CodeUserNotFound, "账号不存在")
		}
		return nil, err
	}
	if data == nil {
		return nil, gerror.NewCode(consts.CodeUserNotFound, "账号不存在")
	}
	if data.Status == consts.SysUserStatusDisable {
		return nil, gerror.NewCode(consts.CodeUserDisabled, "账号已禁用")
	}
	if data.Status == consts.SysUserStatusLocked {
		return nil, gerror.NewCode(consts.CodeUserLocked, "账号已锁定")
	}
	if data.Status == consts.SysUserStatusExpired {
		return nil, gerror.NewCode(consts.CodeUserExpired, "账号已过期")
	}
	if data.Status == consts.SysUserStatusDeleted {
		return nil, gerror.NewCode(consts.CodeUserDeleted, "账号已删除")
	}
	return data, nil
}

// 根据邮箱获取用户信息，不验证当前租户
func (l *sSysUser) GetUserByEmail(ctx context.Context, email string, tenantId string) (user *entity.SysUser, err error) {
	err = dao.SysUser.Ctx(ctx).
		Where(dao.SysUser.Columns().Email, email).
		Where(dao.SysUser.Columns().TenantId, tenantId).
		WhereNull(dao.SysUser.Columns().DeletedAt).
		Scan(&user)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, gerror.NewCode(consts.CodeUserNotFound, "账号不存在")
		}
		return nil, err
	}
	if user == nil {
		return nil, gerror.NewCode(consts.CodeUserNotFound, "账号不存在")
	}
	if user.Status == consts.SysUserStatusDisable {
		return nil, gerror.NewCode(consts.CodeUserDisabled, "账号已禁用")
	}
	if user.Status == consts.SysUserStatusLocked {
		return nil, gerror.NewCode(consts.CodeUserLocked, "账号已锁定")
	}
	if user.Status == consts.SysUserStatusExpired {
		return nil, gerror.NewCode(consts.CodeUserExpired, "账号已过期")
	}
	if user.Status == consts.SysUserStatusDeleted {
		return nil, gerror.NewCode(consts.CodeUserDeleted, "账号已删除")
	}
	return user, nil
}

// 根据手机号获取用户信息,不验证当前租户
func (l *sSysUser) GetUserByPhone(ctx context.Context, phone string, tenantId string) (user *entity.SysUser, err error) {
	err = dao.SysUser.Ctx(ctx).
		Where(dao.SysUser.Columns().Phonenumber, phone).
		Where(dao.SysUser.Columns().TenantId, tenantId).
		WhereNull(dao.SysUser.Columns().DeletedAt).
		Scan(&user)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, gerror.NewCode(consts.CodeUserNotFound, "账号不存在")
		}
		return nil, err
	}
	if user == nil {
		return nil, gerror.NewCode(consts.CodeUserNotFound, "账号不存在")
	}
	if user.Status == consts.SysUserStatusDisable {
		return nil, gerror.NewCode(consts.CodeUserDisabled, "账号已禁用")
	}
	if user.Status == consts.SysUserStatusLocked {
		return nil, gerror.NewCode(consts.CodeUserLocked, "账号已锁定")
	}
	if user.Status == consts.SysUserStatusExpired {
		return nil, gerror.NewCode(consts.CodeUserExpired, "账号已过期")
	}
	if user.Status == consts.SysUserStatusDeleted {
		return nil, gerror.NewCode(consts.CodeUserDeleted, "账号已删除")
	}

	return
}

// 根据用户名、手机号、邮箱和密码获取用户信息
func (l *sSysUser) GetUserByUsernameAndPassword(ctx context.Context, tenantId string, username string, password string) (user *entity.SysUser, err error) {
	loginName := strings.TrimSpace(username)
	if loginName == "" {
		return nil, gerror.NewCode(consts.CodeUserPasswordError, "账号或密码错误")
	}
	// 登录专用查询：账号/邮箱/手机号任一匹配，且不在查询阶段拒绝停用/锁定状态。
	// 先校验密码、后返回状态，避免未持有密码的人通过错误文案枚举账号状态。
	user, err = l.getLoginUserByLoginName(ctx, tenantId, loginName)
	if err != nil {
		return nil, err
	}
	if user == nil {
		// 与真实用户保持等代价的散列计算，降低按响应耗时枚举账号的可能。
		_ = utility.PasswordEncrypt(password, "login-dummy-salt")
		return nil, gerror.NewCode(consts.CodeUserPasswordError, "账号或密码错误")
	}
	computed := utility.PasswordEncrypt(password, user.Salt)
	if subtle.ConstantTimeCompare([]byte(computed), []byte(user.Password)) != 1 {
		g.Log().Warningf(ctx, "密码错误: loginName:%s, tenantId:%s, userId:%d", loginName, tenantId, user.UserId)
		return nil, gerror.NewCode(consts.CodeUserPasswordError, "账号或密码错误")
	}
	if err = checkLoginUserStatus(user); err != nil {
		return nil, err
	}
	return user, nil
}

// getLoginUserByLoginName 按租户 + 账号/邮箱/手机号查询用户，不校验状态。
func (l *sSysUser) getLoginUserByLoginName(ctx context.Context, tenantId string, loginName string) (user *entity.SysUser, err error) {
	mod := dao.SysUser.Ctx(ctx).
		Where(dao.SysUser.Columns().TenantId, tenantId).
		WhereNull(dao.SysUser.Columns().DeletedAt)
	if isEmailContact(loginName) {
		mod = mod.Where(dao.SysUser.Columns().Email, loginName)
	} else if isPhoneContact(loginName) {
		mod = mod.Where(dao.SysUser.Columns().Phonenumber, loginName)
	} else {
		mod = mod.Where(dao.SysUser.Columns().UserName, loginName)
	}
	if err = mod.Scan(&user); err != nil {
		return nil, err
	}
	return user, nil
}

// checkLoginUserStatus 密码校验通过后再判断账号状态。
func checkLoginUserStatus(user *entity.SysUser) error {
	if user == nil {
		return gerror.NewCode(consts.CodeUserPasswordError, "账号或密码错误")
	}
	switch user.Status {
	case consts.SysUserStatusDisable:
		return gerror.NewCode(consts.CodeUserDisabled, "账号已禁用")
	case consts.SysUserStatusLocked:
		return gerror.NewCode(consts.CodeUserLocked, "账号已锁定")
	case consts.SysUserStatusExpired:
		return gerror.NewCode(consts.CodeUserExpired, "账号已过期")
	case consts.SysUserStatusDeleted:
		return gerror.NewCode(consts.CodeUserDeleted, "账号已删除")
	}
	return nil
}

// 根据用户ID获取用户信息
func (l *sSysUser) GetUserById(ctx context.Context, id int64) (user *model.SysUserViewModel, err error) {
	if id <= 0 {
		return nil, gerror.NewCode(gcode.CodeMissingParameter, "用户ID不能为空")
	}
	err = l.Model(ctx).
		WithAll().
		Where(dao.SysUser.Columns().UserId, id).
		WhereNull(dao.SysUser.Table() + "." + dao.SysUser.Columns().DeletedAt).
		Scan(&user)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, gerror.NewCode(consts.CodeUserNotFound, "用户不存在")
	}
	// 兜底：deleted_at 未同步写入的脏数据，状态为已删除时同样拒绝。
	if user.Status == consts.SysUserStatusDeleted {
		return nil, gerror.NewCode(consts.CodeUserDeleted, "用户已删除")
	}
	// 获取用户角色
	userRoles := make([]*entity.SysUserRole, 0)
	err = dao.SysUserRole.Ctx(ctx).
		Where(dao.SysUserRole.Columns().TenantId, user.TenantId).
		Where(dao.SysUserRole.Columns().UserId, id).Scan(&userRoles)
	if err != nil {
		return nil, err
	}
	roleIds := make([]int64, 0)
	for _, userRole := range userRoles {
		roleIds = append(roleIds, userRole.RoleId)
	}
	roles := make([]*entity.SysRole, 0)
	if len(roleIds) > 0 {
		err = dao.SysRole.Ctx(ctx).
			Where(dao.SysRole.Columns().TenantId, user.TenantId).
			WhereIn(dao.SysRole.Columns().RoleId, roleIds).Scan(&roles)
		if err != nil {
			return nil, err
		}
	}
	user.Roles = make([]*model.SysRoleMiniModel, 0)
	for _, role := range roles {
		mini := &model.SysRoleMiniModel{}
		gconv.Struct(role, mini)
		user.Roles = append(user.Roles, mini)
	}
	// 获取用户岗位
	userPosts := make([]*entity.SysUserPost, 0)
	err = dao.SysUserPost.Ctx(ctx).
		Where(dao.SysUserPost.Columns().TenantId, user.TenantId).
		Where(dao.SysUserPost.Columns().UserId, id).Scan(&userPosts)
	if err != nil {
		return nil, err
	}
	postIds := make([]int64, 0)
	for _, userPost := range userPosts {
		postIds = append(postIds, userPost.PostId)
	}
	posts := make([]*entity.SysPost, 0)
	if len(postIds) > 0 {
		err = dao.SysPost.Ctx(ctx).
			Where(dao.SysPost.Columns().TenantId, user.TenantId).
			WhereIn(dao.SysPost.Columns().PostId, postIds).Scan(&posts)
		if err != nil {
			return nil, err
		}
	}
	user.Posts = make([]*model.SysPostMiniModel, 0)
	for _, post := range posts {
		mini := &model.SysPostMiniModel{}
		gconv.Struct(post, mini)
		user.Posts = append(user.Posts, mini)
	}
	return
}

// 获取用户列表
func (l *sSysUser) List(ctx context.Context, page *request.PageInfo, query *model.UserListParam) (items []*model.SysUserListModel, total int, err error) {
	deptIds := make([]int64, 0)
	if query.DeptId != 0 {
		deptIds = append(deptIds, query.DeptId)
		subDeptIds, err := service.SysDept().GetDeptIdsByParentId(ctx, query.DeptId)
		if err != nil {
			return nil, 0, err
		}
		deptIds = append(deptIds, subDeptIds...)
	}
	g.Log().Infof(ctx, "sSysUser.List 获取部门列表: deptIds:%+v", deptIds)
	// 实现分页查询逻辑
	var users []*model.SysUserListModel
	m := l.Model(ctx).WhereNull(dao.SysUser.Table() + "." + dao.SysUser.Columns().DeletedAt)
	if query.UserId != 0 {
		m = m.Where(dao.SysUser.Columns().UserId, query.UserId)
	}
	if len(deptIds) > 0 {
		m = m.WhereIn(dao.SysUser.Columns().DeptId, deptIds)
	}
	if query.UserName != "" {
		m = m.WhereLike(dao.SysUser.Columns().UserName, "%"+query.UserName+"%")
	}
	if query.NickName != "" {
		m = m.WhereLike(dao.SysUser.Columns().NickName, "%"+query.NickName+"%")
	}
	if query.Email != "" {
		m = m.WhereLike(dao.SysUser.Columns().Email, "%"+query.Email+"%")
	}
	if query.Phonenumber != "" {
		m = m.WhereLike(dao.SysUser.Columns().Phonenumber, "%"+query.Phonenumber+"%")
	}
	if query.Status != "" {
		m = m.Where(dao.SysUser.Columns().Status, query.Status)
	}
	if len(query.CreatedAt) == 2 {
		begin, end := gtime.NewFromStr(query.CreatedAt[0]), gtime.NewFromStr(query.CreatedAt[1])
		m = m.WhereBetween(dao.SysUser.Columns().CreatedAt, begin, end.EndOfDay())
	}
	if len(query.DeptIdList) > 0 {
		m = m.WhereIn(dao.SysUser.Columns().DeptId, query.DeptIdList)
	}
	total, err = m.Count()
	if err != nil {
		return nil, 0, err
	}
	err = m.WithAll().Page(page.Page, page.PageSize).Scan(&users)
	if err != nil {
		return nil, 0, err
	}
	// g.Log().Infof(ctx, "获取用户列表成功: total:%d, users:%+v", total, users)
	return users, total, nil
}

// ListIdsForNotice 获取公告投递目标用户ID，按主键游标分批读取，避免固定单页上限漏掉收件人。
// deptIds 为空表示当前租户全部用户；返回顺序按 user_id 升序。
func (l *sSysUser) ListIdsForNotice(ctx context.Context, deptIds []int64) (userIds []int64, err error) {
	const batchSize = 1000
	lastUserId := int64(0)
	for {
		rows := make([]struct {
			UserId int64 `orm:"user_id"`
		}, 0)
		m := l.Model(ctx).
			Fields(dao.SysUser.Columns().UserId).
			WhereNull(dao.SysUser.Table()+"."+dao.SysUser.Columns().DeletedAt).
			WhereGT(dao.SysUser.Columns().UserId, lastUserId).
			OrderAsc(dao.SysUser.Columns().UserId).
			Limit(batchSize)
		if len(deptIds) > 0 {
			m = m.WhereIn(dao.SysUser.Columns().DeptId, deptIds)
		}
		if err = m.Scan(&rows); err != nil {
			return nil, err
		}
		if len(rows) == 0 {
			break
		}
		for _, row := range rows {
			userIds = append(userIds, row.UserId)
			lastUserId = row.UserId
		}
		if len(rows) < batchSize {
			break
		}
	}
	return userIds, nil
}

// 新增用户
func (l *sSysUser) AddUser(ctx context.Context, req *model.SysUserAddModel) (data *model.SysUserViewModel, err error) {
	if req == nil {
		return nil, gerror.NewCode(gcode.CodeMissingParameter, "参数不能为空")
	}
	if req.DeptId <= 0 {
		return nil, gerror.NewCode(gcode.CodeMissingParameter, "所属组织不能为空")
	}
	req.UserName = strings.TrimSpace(req.UserName)
	if req.UserName == "" {
		return nil, gerror.NewCode(gcode.CodeMissingParameter, "用户账号不能为空")
	}
	if strings.TrimSpace(req.NickName) == "" {
		return nil, gerror.NewCode(gcode.CodeMissingParameter, "用户昵称不能为空")
	}
	// 获取当前登录用户的租户
	currentTenantId := contexts.GetTenantId(ctx)
	if req.TenantId == "" {
		req.TenantId = currentTenantId
	}
	if !contexts.IsSuperAdmin(ctx) && req.TenantId != currentTenantId {
		return nil, gerror.NewCode(consts.CodeNoPermission, "无权向其它租户新增用户")
	}
	// 判断部门是否存在
	dept, err := service.SysDept().GetDeptById(ctx, req.DeptId)
	if err != nil {
		return nil, err
	}
	if dept == nil || dept.TenantId != req.TenantId {
		return nil, gerror.NewCode(consts.CodeDeptNotFound, "部门不存在")
	}
	req.RoleIds, err = normalizeIdList(req.RoleIds, "角色ID")
	if err != nil {
		return nil, err
	}
	req.PostIds, err = normalizeIdList(req.PostIds, "岗位ID")
	if err != nil {
		return nil, err
	}
	// 写关联表前先校验角色/岗位归属，避免把其它租户的角色（尤其是 role 1）绑进当前租户。
	if err = l.validateRoleAssignment(ctx, req.TenantId, req.RoleIds, req.RoleIds); err != nil {
		return nil, err
	}
	if err = l.validateTenantPostIds(ctx, req.TenantId, req.PostIds); err != nil {
		return nil, err
	}

	// 判断用户名是否存在（在当前租户下）
	var user *entity.SysUser
	err = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().UserName, req.UserName).Where(dao.SysUser.Columns().TenantId, req.TenantId).Scan(&user)
	if err != nil {
		if err != gorm.ErrRecordNotFound {
			return nil, err
		}
	}
	if user != nil {
		return nil, gerror.NewCode(consts.CodeUserExists, "用户名已存在")
	}
	// // 判断邮箱是否存在
	// user, err = l.GetUserByEmail(ctx, req.Email)
	// if err != nil {
	// 	return nil, err
	// }
	// if user != nil {
	// 	return nil, gerror.NewCode(consts.CodeEmailExists, "邮箱已存在")
	// }
	// // 判断手机号是否存在
	// user, err = l.GetUserByPhone(ctx, req.Phone)
	// if err != nil {
	// 	return nil, err
	// }
	// if user != nil {
	// 	return nil, gerror.NewCode(consts.CodePhoneExists, "手机号已存在")
	// }

	// 随机生成5位字符
	salt := utility.RandomString(5)
	password := utility.PasswordEncrypt(req.Password, salt)

	dataInsert := do.SysUser{}
	gconv.Struct(req, &dataInsert)
	dataInsert.Password = password
	dataInsert.Salt = salt
	dataInsert.CreatedDept = contexts.GetDeptId(ctx)
	dataInsert.CreatedBy = contexts.GetUserId(ctx)
	dataInsert.CreatedAt = gtime.Now()
	dataInsert.UpdatedBy = contexts.GetUserId(ctx)
	dataInsert.UpdatedAt = gtime.Now()
	dataInsert.TenantId = req.TenantId
	result, err := dao.SysUser.Ctx(ctx).Data(dataInsert).Insert()
	if err != nil {
		return nil, err
	}
	userId, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	data, err = l.GetUserById(ctx, userId)
	if err != nil {
		return nil, err
	}
	// 新增用户角色
	d := make([]map[string]any, 0)
	if len(req.RoleIds) > 0 {
		for _, roleId := range req.RoleIds {
			d = append(d, map[string]any{
				dao.SysUserRole.Columns().TenantId: req.TenantId,
				dao.SysUserRole.Columns().UserId:   userId,
				dao.SysUserRole.Columns().RoleId:   roleId,
			})
		}
		_, err = dao.SysUserRole.Ctx(ctx).Data(d).Insert()
		if err != nil {
			return nil, err
		}
	}
	// 新增用户岗位
	if len(req.PostIds) > 0 {
		d = make([]map[string]any, 0)
		for _, postId := range req.PostIds {
			d = append(d, map[string]any{
				dao.SysUserPost.Columns().TenantId: req.TenantId,
				dao.SysUserPost.Columns().UserId:   userId,
				dao.SysUserPost.Columns().PostId:   postId,
			})
		}
		_, err = dao.SysUserPost.Ctx(ctx).Data(d).Insert()
		if err != nil {
			return nil, err
		}
	}
	return data, nil
}

func (l *sSysUser) Profile(ctx context.Context) (user *model.UserProfileModel, err error) {

	u, err := l.GetUserById(ctx, contexts.GetUserId(ctx))
	if err != nil {
		return nil, err
	}
	companyInfo := service.SysDept().GetParentCompanyInfo(ctx, u.DeptId)
	return &model.UserProfileModel{
		SysUserViewModel: *u,
		CompanyInfo: &model.SysDeptMiniModel{
			DeptId:   companyInfo.DeptId,
			DeptName: companyInfo.DeptName,
			ParentId: companyInfo.ParentId,
		},
	}, nil
}

func (l *sSysUser) UpdateCurrentUser(ctx context.Context, req *model.UpdateCurrentUserModel) (user *model.SysUserViewModel, err error) {
	if req == nil {
		return nil, gerror.NewCode(gcode.CodeMissingParameter, "参数不能为空")
	}
	userId := contexts.GetUserId(ctx)
	if userId <= 0 {
		return nil, gerror.NewCode(consts.CodeLoginExpired, "登录已过期")
	}
	_, err = l.Model(ctx).Where(dao.SysUser.Columns().UserId, userId).Data(req).OmitEmptyData().Update()
	if err != nil {
		return nil, err
	}
	user, err = l.GetUserById(ctx, userId)
	if err != nil {
		return nil, err
	}
	event.EventsInstance().Emit(ctx, consts.EventKeyUserUpdate, userId)
	return user, nil
}

func (l *sSysUser) UpdateCurrentUserPassword(ctx context.Context, req *model.UpdateCurrentUserPasswordModel) (err error) {
	if req == nil || req.OldPassword == "" || req.NewPassword == "" {
		return gerror.NewCode(gcode.CodeMissingParameter, "密码不能为空")
	}
	userId := contexts.GetUserId(ctx)
	if userId <= 0 {
		return gerror.NewCode(consts.CodeLoginExpired, "登录已过期")
	}
	var user *entity.SysUser
	err = l.Model(ctx).
		Where(dao.SysUser.Columns().UserId, userId).
		WhereNull(dao.SysUser.Columns().DeletedAt).
		Scan(&user)
	if err != nil {
		return err
	}
	if user == nil {
		return gerror.NewCode(consts.CodeUserNotFound, "用户不存在")
	}

	oldPassword := utility.PasswordEncrypt(req.OldPassword, user.Salt)
	if oldPassword != user.Password {
		return gerror.NewCode(consts.CodeUserPasswordError, "旧密码错误")
	}
	salt := utility.RandomString(5)
	password := utility.PasswordEncrypt(req.NewPassword, salt)
	_, err = l.Model(ctx).Where(dao.SysUser.Columns().UserId, userId).Data(map[string]any{
		dao.SysUser.Columns().Password:  password,
		dao.SysUser.Columns().Salt:      salt,
		dao.SysUser.Columns().UpdatedBy: userId,
		dao.SysUser.Columns().UpdatedAt: gtime.Now(),
	}).OmitEmptyData().Update()
	if err != nil {
		return err
	}
	// 修改密码后让所有旧会话立即失效，要求重新登录。
	if revokeErr := service.SysAuth().RevokeUserTokens(ctx, userId); revokeErr != nil {
		g.Log().Warningf(ctx, "sSysUser.UpdateCurrentUserPassword RevokeUserTokens failed, userId: %d, err: %v", userId, revokeErr)
	}
	return nil
}

func (l *sSysUser) validateCurrentUserContact(ctx context.Context, userId int64, tenantId string, contact string) error {
	if isPhoneContact(contact) {
		existsUser, err := l.GetUserByPhone(ctx, contact, tenantId)
		if err != nil {
			return err
		}
		if existsUser != nil && existsUser.UserId != userId {
			return gerror.NewCode(consts.CodePhoneExists, "手机号已存在")
		}
		return nil
	}
	if isEmailContact(contact) {
		existsUser, err := l.GetUserByEmail(ctx, contact, tenantId)
		if err != nil {
			return err
		}
		if existsUser != nil && existsUser.UserId != userId {
			return gerror.NewCode(consts.CodeEmailExists, "邮箱已存在")
		}
		return nil
	}
	return gerror.New("请输入正确的手机号或邮箱")
}

func (l *sSysUser) SendCurrentUserContactCode(ctx context.Context, req *model.UpdateCurrentUserContactCodeModel) (err error) {
	userId := contexts.GetUserId(ctx)
	user := contexts.GetUser(ctx)
	if user == nil || userId == 0 {
		return gerror.NewCode(consts.CodeLoginExpired, "登录已过期")
	}
	req.Contact = strings.TrimSpace(req.Contact)
	if err = l.validateCurrentUserContact(ctx, userId, user.TenantId, req.Contact); err != nil {
		return err
	}
	if err = service.SysCaptcha().VerifyCaptcha(ctx, req.CaptchaID, req.CaptchaValue); err != nil {
		return err
	}
	code := grand.Digits(6)
	if err = mcache.Set(ctx, userContactCodeCacheKey(userId, req.Contact), code, registerCodeTTL); err != nil {
		return err
	}
	if isPhoneContact(req.Contact) {
		err = sendRegisterSmsCode(ctx, req.Contact, code)
	} else {
		err = sendRegisterEmailCode(ctx, req.Contact, code)
	}
	if err != nil {
		_, _ = mcache.Instance().Remove(ctx, userContactCodeCacheKey(userId, req.Contact))
		return err
	}
	return nil
}

func (l *sSysUser) UpdateCurrentUserContact(ctx context.Context, req *model.UpdateCurrentUserContactModel) (err error) {
	userId := contexts.GetUserId(ctx)
	user := contexts.GetUser(ctx)
	if user == nil || userId == 0 {
		return gerror.NewCode(consts.CodeLoginExpired, "登录已过期")
	}
	req.Contact = strings.TrimSpace(req.Contact)
	if err = l.validateCurrentUserContact(ctx, userId, user.TenantId, req.Contact); err != nil {
		return err
	}
	cacheValue, err := mcache.Get(ctx, userContactCodeCacheKey(userId, req.Contact))
	cacheCode := gconv.String(cacheValue)
	if err != nil || cacheCode == "" {
		return gerror.NewCode(consts.CodeCaptchaError, "验证码已失效")
	}
	if cacheCode != req.Code {
		return gerror.NewCode(consts.CodeCaptchaError, "验证码错误")
	}
	data := map[string]any{
		dao.SysUser.Columns().UpdatedBy: userId,
		dao.SysUser.Columns().UpdatedAt: gtime.Now(),
	}
	if isPhoneContact(req.Contact) {
		data[dao.SysUser.Columns().Phonenumber] = req.Contact
	} else {
		data[dao.SysUser.Columns().Email] = req.Contact
	}
	_, err = l.Model(ctx).Where(dao.SysUser.Columns().UserId, userId).Data(data).Update()
	if err != nil {
		return err
	}
	_, _ = mcache.Instance().Remove(ctx, userContactCodeCacheKey(userId, req.Contact))
	event.EventsInstance().Emit(ctx, consts.EventKeyUserUpdate, userId)
	return nil
}

func (l *sSysUser) UpdateUser(ctx context.Context, req *model.SysUserUpdateModel) (err error) {
	if req == nil || req.UserId <= 0 {
		return gerror.NewCode(gcode.CodeMissingParameter, "用户ID不能为空")
	}
	currUserId := contexts.GetUserId(ctx)
	var existsUser *entity.SysUser
	if err = l.Model(ctx).
		Where(dao.SysUser.Columns().UserId, req.UserId).
		WhereNull(dao.SysUser.Columns().DeletedAt).
		Scan(&existsUser); err != nil {
		return err
	}
	if existsUser == nil {
		return gerror.NewCode(consts.CodeUserNotFound, "用户不存在")
	}
	if err = l.ensureCanMutateUser(ctx, existsUser); err != nil {
		return err
	}
	tenantId := existsUser.TenantId

	currentRoleIds, err := l.GetUserRoleIds(ctx, req.UserId)
	if err != nil {
		return err
	}
	currentPostIds, err := l.GetUserPostIds(ctx, req.UserId)
	if err != nil {
		return err
	}
	// 未传关联字段（nil）表示保持原值；显式传空数组才表示清空。
	if req.RoleIds == nil {
		req.RoleIds = append([]int64{}, currentRoleIds...)
	}
	if req.PostIds == nil {
		req.PostIds = append([]int64{}, currentPostIds...)
	}
	req.RoleIds, err = normalizeIdList(req.RoleIds, "角色ID")
	if err != nil {
		return err
	}
	req.PostIds, err = normalizeIdList(req.PostIds, "岗位ID")
	if err != nil {
		return err
	}

	roleChanged := !sameInt64Set(currentRoleIds, req.RoleIds)
	if roleChanged && req.UserId == currUserId && !contexts.IsSuperAdmin(ctx) {
		return gerror.NewCode(consts.CodeNoPermission, "不能修改自己的角色")
	}
	addedRoleIds := diffInt64Ids(req.RoleIds, currentRoleIds)
	if err = l.validateRoleAssignment(ctx, tenantId, req.RoleIds, addedRoleIds); err != nil {
		return err
	}
	if err = l.validateTenantPostIds(ctx, tenantId, req.PostIds); err != nil {
		return err
	}
	postChanged := !sameInt64Set(currentPostIds, req.PostIds)

	req.UpdatedAt = gtime.Now()
	req.UpdatedBy = &currUserId
	if _, err = l.Model(ctx).
		Where(dao.SysUser.Columns().UserId, req.UserId).
		Data(req).OmitNil().Update(); err != nil {
		return err
	}

	// 用户角色：只处理当前租户下有效的角色关系。
	delRoleIds := diffInt64Ids(currentRoleIds, req.RoleIds)
	addRoleIds := addedRoleIds
	if len(delRoleIds) > 0 {
		if _, err = dao.SysUserRole.Ctx(ctx).
			Where(dao.SysUserRole.Columns().TenantId, tenantId).
			Where(dao.SysUserRole.Columns().UserId, req.UserId).
			WhereIn(dao.SysUserRole.Columns().RoleId, delRoleIds).
			Delete(); err != nil {
			return err
		}
	}
	if len(addRoleIds) > 0 {
		roleRelations := make([]map[string]any, 0, len(addRoleIds))
		for _, roleId := range addRoleIds {
			roleRelations = append(roleRelations, map[string]any{
				dao.SysUserRole.Columns().TenantId: tenantId,
				dao.SysUserRole.Columns().UserId:   req.UserId,
				dao.SysUserRole.Columns().RoleId:   roleId,
			})
		}
		if _, err = dao.SysUserRole.Ctx(ctx).Data(roleRelations).Insert(); err != nil {
			return err
		}
	}

	// 用户岗位
	delPostIds := diffInt64Ids(currentPostIds, req.PostIds)
	addPostIds := diffInt64Ids(req.PostIds, currentPostIds)
	if len(delPostIds) > 0 {
		if _, err = dao.SysUserPost.Ctx(ctx).
			Where(dao.SysUserPost.Columns().TenantId, tenantId).
			Where(dao.SysUserPost.Columns().UserId, req.UserId).
			WhereIn(dao.SysUserPost.Columns().PostId, delPostIds).
			Delete(); err != nil {
			return err
		}
	}
	if len(addPostIds) > 0 {
		postRelations := make([]map[string]any, 0, len(addPostIds))
		for _, postId := range addPostIds {
			postRelations = append(postRelations, map[string]any{
				dao.SysUserPost.Columns().TenantId: tenantId,
				dao.SysUserPost.Columns().UserId:   req.UserId,
				dao.SysUserPost.Columns().PostId:   postId,
			})
		}
		if _, err = dao.SysUserPost.Ctx(ctx).Data(postRelations).Insert(); err != nil {
			return err
		}
	}

	if roleChanged || postChanged {
		l.clearUserPermissionCache(ctx, req.UserId)
	}
	if roleChanged {
		if revokeErr := service.SysAuth().RevokeUserTokens(ctx, req.UserId); revokeErr != nil {
			g.Log().Warningf(ctx, "sSysUser.UpdateUser RevokeUserTokens failed, userId: %d, err: %v", req.UserId, revokeErr)
		}
	}
	// 通过编辑用户停用/锁定账号时，同样立即失效。
	if req.Status != nil && *req.Status != consts.SysUserStatusNormal {
		l.clearUserPermissionCache(ctx, req.UserId)
		if revokeErr := service.SysAuth().RevokeUserTokens(ctx, req.UserId); revokeErr != nil {
			g.Log().Warningf(ctx, "sSysUser.UpdateUser RevokeUserTokens failed, userId: %d, err: %v", req.UserId, revokeErr)
		}
	}

	event.EventsInstance().Emit(ctx, consts.EventKeyUserUpdate, req.UserId)
	return nil
}

func (l *sSysUser) DeleteUser(ctx context.Context, userIds []int64) (err error) {
	if len(userIds) == 0 {
		g.Log().Warningf(ctx, "sSysUser.DeleteUser 用户ID列表不能为空. userIds: %v", userIds)
		return gerror.NewCode(gcode.CodeMissingParameter, "用户ID列表不能为空")
	}
	for _, userId := range userIds {
		if userId <= 0 {
			g.Log().Warningf(ctx, "sSysUser.DeleteUser 用户ID不能为空. userIds: %v", userIds)
			return gerror.NewCode(gcode.CodeMissingParameter, "用户ID不能为空")
		}
	}
	currUserId := contexts.GetUserId(ctx)
	if slices.Contains(userIds, 1) {
		g.Log().Warningf(ctx, "sSysUser.DeleteUser 不能删除超级管理员. userIds: %v", userIds)
		return errors.New("不能删除超级管理员")
	}
	if slices.Contains(userIds, currUserId) {
		g.Log().Warningf(ctx, "sSysUser.DeleteUser 不能删除当前用户. userIds: %v, currUserId: %d", userIds, currUserId)
		return errors.New("不能删除当前用户")
	}
	if !contexts.IsSuperAdmin(ctx) {
		for _, userId := range userIds {
			hasSuperAdminRole, roleErr := l.userHasSuperAdminRole(ctx, userId)
			if roleErr != nil {
				return roleErr
			}
			if hasSuperAdminRole {
				g.Log().Warningf(ctx, "sSysUser.DeleteUser 不能删除超级管理员角色用户. userIds: %v", userIds)
				return errors.New("不能删除超级管理员角色用户")
			}
		}
	}
	isAdminUserIds, err := service.SysTenant().IsTenantAdmin(ctx, userIds)
	if err != nil {
		g.Log().Errorf(ctx, "sSysUser.DeleteUser IsTenantAdmin err: %v, userIds: %v", err, userIds)
		return err
	}
	if len(isAdminUserIds) > 0 {
		g.Log().Warningf(ctx, "sSysUser.DeleteUser 不能删除租户管理员. isAdminUserIds: %v, userIds: %v", isAdminUserIds, userIds)
		return errors.New(fmt.Sprintf("不能删除租户管理员ID: %v", isAdminUserIds))
	}

	_, err = l.Model(ctx).WhereIn(dao.SysUser.Columns().UserId, userIds).Data(map[string]any{
		dao.SysUser.Columns().DeletedAt: gtime.Now(),
		dao.SysUser.Columns().DeletedBy: currUserId,
		// 删除必须同时置为删除状态，否则仅写 deleted_at 的账号仍能通过登录/旧 token 使用。
		dao.SysUser.Columns().Status: consts.SysUserStatusDeleted,
	}).OmitEmptyData().Update()
	if err != nil {
		g.Log().Errorf(ctx, "sSysUser.DeleteUser Update err: %v, userIds: %v", err, userIds)
		return err
	}

	// 删除用户绑定关系
	_, err = dao.SysSocial.Ctx(ctx).WhereIn(dao.SysSocial.Columns().UserId, userIds).Delete()
	if err != nil {
		g.Log().Errorf(ctx, "sSysUser.DeleteUser SysSocial.Ctx(ctx).Delete err: %v, userIds: %v", err, userIds)
		return err
	}

	for _, userId := range userIds {
		l.clearUserPermissionCache(ctx, userId)
		if cacheErr := mcache.RemoveUserInfo(ctx, userId); cacheErr != nil {
			g.Log().Warningf(ctx, "sSysUser.DeleteUser RemoveUserInfo failed, userId: %d, err: %v", userId, cacheErr)
		}
		if revokeErr := service.SysAuth().RevokeUserTokens(ctx, userId); revokeErr != nil {
			g.Log().Warningf(ctx, "sSysUser.DeleteUser RevokeUserTokens failed, userId: %d, err: %v", userId, revokeErr)
		}
	}

	event.EventsInstance().Emit(ctx, consts.EventKeyUserDelete, userIds)
	return nil
}

func (l *sSysUser) ResetPassword(ctx context.Context, userId int64, password string) (err error) {
	if userId <= 0 {
		return gerror.NewCode(gcode.CodeMissingParameter, "用户ID不能为空")
	}
	if password == "" {
		return gerror.NewCode(gcode.CodeMissingParameter, "密码不能为空")
	}
	target, err := l.loadUserForMutation(ctx, userId)
	if err != nil {
		return err
	}
	if err = l.ensureCanMutateUser(ctx, target); err != nil {
		return err
	}
	currUserId := contexts.GetUserId(ctx)
	salt := utility.RandomString(5)
	password = utility.PasswordEncrypt(password, salt)
	result, err := l.Model(ctx).Where(dao.SysUser.Columns().UserId, userId).Data(map[string]any{
		dao.SysUser.Columns().Password:  password,
		dao.SysUser.Columns().Salt:      salt,
		dao.SysUser.Columns().UpdatedBy: currUserId,
		dao.SysUser.Columns().UpdatedAt: gtime.Now(),
	}).OmitEmptyData().Update()
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return gerror.NewCode(consts.CodeUserNotFound, "重置密码失败：目标用户不存在或无权操作")
	}
	if revokeErr := service.SysAuth().RevokeUserTokens(ctx, userId); revokeErr != nil {
		g.Log().Warningf(ctx, "sSysUser.ResetPassword RevokeUserTokens failed, userId: %d, err: %v", userId, revokeErr)
	}
	event.EventsInstance().Emit(ctx, consts.EventKeyUserUpdate, userId)
	return nil
}

func (l *sSysUser) UpdateLoginInfo(ctx context.Context, userId int64, loginIp string) (err error) {
	_, err = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().UserId, userId).Data(map[string]any{
		dao.SysUser.Columns().LoginIp:   loginIp,
		dao.SysUser.Columns().LoginDate: gtime.Now(),
	}).Update()
	if err != nil {
		g.Log().Errorf(ctx, "sSysUser.UpdateLoginInfo err: %v, userId: %d, loginIp: %s", err, userId, loginIp)
		return err
	}
	return nil
}

// 获取用户角色ID列表
// 关联表里的 role_id 只代表历史绑定，必须再按 sys_role.tenant_id 校验，
// 否则跨租户的 role_id（尤其是 role 1）会进入权限计算。
func (l *sSysUser) GetUserRoleIds(ctx context.Context, userId int64) (roleIds []int64, err error) {
	roleIds = make([]int64, 0)
	if userId <= 0 {
		return roleIds, nil
	}
	tenantId := contexts.GetTenantId(ctx)
	if tenantId == "" {
		return roleIds, nil
	}
	urList := make([]*entity.SysUserRole, 0)
	err = dao.SysUserRole.Ctx(ctx).
		Where(dao.SysUserRole.Columns().TenantId, tenantId).
		Where(dao.SysUserRole.Columns().UserId, userId).
		Scan(&urList)
	if err != nil {
		return nil, err
	}
	if len(urList) == 0 {
		return roleIds, nil
	}
	bindRoleIds := make([]int64, 0, len(urList))
	for _, ur := range urList {
		bindRoleIds = append(bindRoleIds, ur.RoleId)
	}
	validRoles := make([]*entity.SysRole, 0)
	err = dao.SysRole.Ctx(ctx).
		Where(dao.SysRole.Columns().TenantId, tenantId).
		WhereIn(dao.SysRole.Columns().RoleId, bindRoleIds).
		WhereNull(dao.SysRole.Columns().DeletedAt).
		Fields(dao.SysRole.Columns().RoleId).
		Scan(&validRoles)
	if err != nil {
		return nil, err
	}
	validRoleIds := make(map[int64]struct{}, len(validRoles))
	for _, role := range validRoles {
		validRoleIds[role.RoleId] = struct{}{}
	}
	for _, roleId := range bindRoleIds {
		if _, ok := validRoleIds[roleId]; ok {
			roleIds = append(roleIds, roleId)
		}
	}
	return roleIds, nil
}

// 获取用户岗位ID列表
func (l *sSysUser) GetUserPostIds(ctx context.Context, userId int64) (postIds []int64, err error) {
	postIds = make([]int64, 0)
	if userId <= 0 {
		return postIds, nil
	}
	tenantId := contexts.GetTenantId(ctx)
	if tenantId == "" {
		return postIds, nil
	}
	upList := make([]*entity.SysUserPost, 0)
	err = dao.SysUserPost.Ctx(ctx).
		Where(dao.SysUserPost.Columns().TenantId, tenantId).
		Where(dao.SysUserPost.Columns().UserId, userId).
		Scan(&upList)
	if err != nil {
		return nil, err
	}
	if len(upList) == 0 {
		return postIds, nil
	}
	bindPostIds := make([]int64, 0, len(upList))
	for _, up := range upList {
		bindPostIds = append(bindPostIds, up.PostId)
	}
	validPosts := make([]*entity.SysPost, 0)
	err = dao.SysPost.Ctx(ctx).
		Where(dao.SysPost.Columns().TenantId, tenantId).
		WhereIn(dao.SysPost.Columns().PostId, bindPostIds).
		WhereNull(dao.SysPost.Columns().DeletedAt).
		Fields(dao.SysPost.Columns().PostId).
		Scan(&validPosts)
	if err != nil {
		return nil, err
	}
	validPostIds := make(map[int64]struct{}, len(validPosts))
	for _, post := range validPosts {
		validPostIds[post.PostId] = struct{}{}
	}
	for _, postId := range bindPostIds {
		if _, ok := validPostIds[postId]; ok {
			postIds = append(postIds, postId)
		}
	}
	return postIds, nil
}

// normalizeIdList 去重并拒绝非法ID，避免把 0、负数或重复关系写入关联表。
func normalizeIdList(ids []int64, fieldName string) ([]int64, error) {
	if len(ids) == 0 {
		return make([]int64, 0), nil
	}
	result := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, gerror.NewCode(gcode.CodeInvalidParameter, fieldName+"无效")
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result, nil
}

// sameInt64Set 判断两个ID集合是否完全一致（不关心顺序）。
func sameInt64Set(left, right []int64) bool {
	if len(left) != len(right) {
		return false
	}
	counts := make(map[int64]int, len(left))
	for _, id := range left {
		counts[id]++
	}
	for _, id := range right {
		counts[id]--
		if counts[id] < 0 {
			return false
		}
	}
	return true
}

// diffInt64Ids 返回 left 中存在、right 中不存在的ID。
func diffInt64Ids(left, right []int64) []int64 {
	rightSet := make(map[int64]struct{}, len(right))
	for _, id := range right {
		rightSet[id] = struct{}{}
	}
	result := make([]int64, 0, len(left))
	for _, id := range left {
		if _, ok := rightSet[id]; !ok {
			result = append(result, id)
		}
	}
	return result
}

// validateTenantRoleIds 校验角色全部属于指定租户且未被删除。
func (l *sSysUser) validateTenantRoleIds(ctx context.Context, tenantId string, roleIds []int64) error {
	if len(roleIds) == 0 {
		return nil
	}
	if tenantId == "" {
		return gerror.NewCode(gcode.CodeInvalidParameter, "租户不能为空")
	}
	total, err := dao.SysRole.Ctx(ctx).
		Where(dao.SysRole.Columns().TenantId, tenantId).
		WhereIn(dao.SysRole.Columns().RoleId, roleIds).
		WhereNull(dao.SysRole.Columns().DeletedAt).
		Count()
	if err != nil {
		return err
	}
	if total != len(roleIds) {
		return gerror.NewCode(gcode.CodeInvalidParameter, "角色不存在或不属于当前租户")
	}
	return nil
}

// validateTenantPostIds 校验岗位全部属于指定租户且未被删除。
func (l *sSysUser) validateTenantPostIds(ctx context.Context, tenantId string, postIds []int64) error {
	if len(postIds) == 0 {
		return nil
	}
	if tenantId == "" {
		return gerror.NewCode(gcode.CodeInvalidParameter, "租户不能为空")
	}
	total, err := dao.SysPost.Ctx(ctx).
		Where(dao.SysPost.Columns().TenantId, tenantId).
		WhereIn(dao.SysPost.Columns().PostId, postIds).
		WhereNull(dao.SysPost.Columns().DeletedAt).
		Count()
	if err != nil {
		return err
	}
	if total != len(postIds) {
		return gerror.NewCode(gcode.CodeInvalidParameter, "岗位不存在或不属于当前租户")
	}
	return nil
}

// validateRoleAssignment 校验本次要分配给用户的角色：
//  1. 角色必须属于目标租户；
//  2. role 1（平台超管）只允许超管在 000000 分配；
//  3. 非超管/非租户管理员只能分配自己已经拥有的角色。
//
// addedRoleIds 是本次新增的角色集合，已有角色不参与层级校验，避免编辑用户时
// 因历史高权角色导致普通操作被误拦截。
func (l *sSysUser) validateRoleAssignment(ctx context.Context, tenantId string, requestedRoleIds, addedRoleIds []int64) error {
	if err := l.validateTenantRoleIds(ctx, tenantId, requestedRoleIds); err != nil {
		return err
	}
	if len(addedRoleIds) == 0 {
		return nil
	}
	if slices.Contains(addedRoleIds, consts.SuperAdminRoleId) {
		if !contexts.IsSuperAdmin(ctx) || tenantId != consts.DefaultSystemTenantCode {
			return gerror.NewCode(consts.CodeNoPermission, "无权分配超级管理员角色")
		}
	}
	if contexts.IsSuperAdmin(ctx) {
		return nil
	}
	// 租户管理员可以在本租户内分配任意角色（role 1 已在上面拦截）。
	adminUserIds, err := service.SysTenant().IsTenantAdmin(ctx, []int64{contexts.GetUserId(ctx)})
	if err != nil {
		return err
	}
	if len(adminUserIds) > 0 {
		return nil
	}
	callerRoleIds, err := l.GetUserRoleIds(ctx, contexts.GetUserId(ctx))
	if err != nil {
		return err
	}
	callerRoleSet := make(map[int64]struct{}, len(callerRoleIds))
	for _, roleId := range callerRoleIds {
		callerRoleSet[roleId] = struct{}{}
	}
	for _, roleId := range addedRoleIds {
		if _, ok := callerRoleSet[roleId]; !ok {
			return gerror.NewCode(consts.CodeNoPermission, "不能分配超出自身权限的角色")
		}
	}
	return nil
}

// userHasSuperAdminRole 判断目标用户是否绑定了平台超管角色。
func (l *sSysUser) userHasSuperAdminRole(ctx context.Context, userId int64) (bool, error) {
	if userId <= 0 {
		return false, nil
	}
	total, err := dao.SysUserRole.Ctx(ctx).
		Where(dao.SysUserRole.Columns().UserId, userId).
		Where(dao.SysUserRole.Columns().RoleId, consts.SuperAdminRoleId).
		Count()
	if err != nil {
		return false, err
	}
	return total > 0, nil
}

// loadUserForMutation 按当前数据权限加载待操作用户，并排除已删除用户。
func (l *sSysUser) loadUserForMutation(ctx context.Context, userId int64) (*entity.SysUser, error) {
	if userId <= 0 {
		return nil, gerror.NewCode(gcode.CodeMissingParameter, "用户ID不能为空")
	}
	var target *entity.SysUser
	err := l.Model(ctx).
		Where(dao.SysUser.Columns().UserId, userId).
		WhereNull(dao.SysUser.Columns().DeletedAt).
		Scan(&target)
	if err != nil {
		return nil, err
	}
	if target == nil {
		return nil, gerror.NewCode(consts.CodeUserNotFound, "用户不存在")
	}
	return target, nil
}

// ensureCanMutateUser 阻止非超管操作平台超管、他人租户管理员账号。
func (l *sSysUser) ensureCanMutateUser(ctx context.Context, target *entity.SysUser) error {
	if target == nil {
		return gerror.NewCode(consts.CodeUserNotFound, "用户不存在")
	}
	if contexts.IsSuperAdmin(ctx) {
		return nil
	}
	if target.UserId == 1 {
		return gerror.NewCode(consts.CodeNoPermission, "无权操作平台超级管理员")
	}
	hasSuperAdminRole, err := l.userHasSuperAdminRole(ctx, target.UserId)
	if err != nil {
		return err
	}
	if hasSuperAdminRole {
		return gerror.NewCode(consts.CodeNoPermission, "无权操作平台超级管理员")
	}
	// 允许用户管理自己的资料/密码，但不能借此修改角色（角色变更在 UpdateUser 单独拦截）。
	if target.UserId == contexts.GetUserId(ctx) {
		return nil
	}
	tenantAdminIds, err := service.SysTenant().IsTenantAdmin(ctx, []int64{target.UserId})
	if err != nil {
		return err
	}
	if len(tenantAdminIds) > 0 {
		return gerror.NewCode(consts.CodeNoPermission, "无权操作租户管理员")
	}
	return nil
}

// clearUserPermissionCache 角色/岗位/状态变化后立即清掉权限码缓存，
// 避免旧权限在 24 小时缓存内继续生效。
func (l *sSysUser) clearUserPermissionCache(ctx context.Context, userId int64) {
	if userId <= 0 {
		return
	}
	if err := mcache.RemoveUserAccessCodeList(ctx, userId); err != nil {
		g.Log().Warningf(ctx, "clearUserPermissionCache RemoveUserAccessCodeList failed, userId: %d, err: %v", userId, err)
	}
	if err := mcache.RemoveUserRoleDataAccessCodeList(ctx, userId); err != nil {
		g.Log().Warningf(ctx, "clearUserPermissionCache RemoveUserRoleDataAccessCodeList failed, userId: %d, err: %v", userId, err)
	}
}

func normalizeRegisterTenantId(tenantId string) string {
	tenantId = strings.TrimSpace(tenantId)
	if tenantId == "" {
		return consts.DefaultSystemTenantCode
	}
	return tenantId
}

// isRegisterTenantAllowed 限制公开注册的租户范围。
// 默认只允许系统租户；其他租户如确需开放自助注册，在配置 register.allowedTenantIds 中显式加入。
func isRegisterTenantAllowed(ctx context.Context, tenantId string) bool {
	allowedTenants := g.Cfg().
		MustGet(ctx, "register.allowedTenantIds", []string{consts.DefaultSystemTenantCode}).
		Strings()
	if len(allowedTenants) == 0 {
		allowedTenants = []string{consts.DefaultSystemTenantCode}
	}
	return slices.Contains(allowedTenants, tenantId)
}

func isPhoneContact(contact string) bool {
	return regexp.MustCompile(`^1[3-9]\d{9}$`).MatchString(contact)
}

func isEmailContact(contact string) bool {
	return regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`).MatchString(contact)
}

func registerCodeCacheKey(tenantId string, contact string) string {
	return fmt.Sprintf("system:register:code:%s:%s", tenantId, strings.ToLower(strings.TrimSpace(contact)))
}

func registerCodeTryCacheKey(tenantId string, contact string) string {
	return fmt.Sprintf(consts.KeyRegisterCodeTry, tenantId, utility.Md5(strings.ToLower(strings.TrimSpace(contact))))
}

// verifyRegisterCode 校验短信/邮箱验证码：一次性消费，失败最多 5 次后作废。
func (l *sSysUser) verifyRegisterCode(ctx context.Context, tenantId, contact, code string) error {
	codeKey := registerCodeCacheKey(tenantId, contact)
	cacheValue, err := mcache.Get(ctx, codeKey)
	cacheCode := gconv.String(cacheValue)
	if err != nil || cacheCode == "" {
		return gerror.NewCode(consts.CodeCaptchaError, "验证码已失效")
	}
	if subtle.ConstantTimeCompare([]byte(cacheCode), []byte(strings.TrimSpace(code))) != 1 {
		tryKey := registerCodeTryCacheKey(tenantId, contact)
		tryValue, _ := mcache.Get(ctx, tryKey)
		tries := gconv.Int(tryValue) + 1
		if tries >= registerCodeTryLimit {
			_ = mcache.Remove(ctx, codeKey)
			_ = mcache.Remove(ctx, tryKey)
			return gerror.NewCode(consts.CodeCaptchaError, "验证码已失效，请重新获取")
		}
		_ = mcache.Set(ctx, tryKey, tries, registerCodeTryTTL)
		return gerror.NewCode(consts.CodeCaptchaError, "验证码错误")
	}
	_ = mcache.Remove(ctx, codeKey)
	_ = mcache.Remove(ctx, registerCodeTryCacheKey(tenantId, contact))
	return nil
}

func userContactCodeCacheKey(userId int64, contact string) string {
	return fmt.Sprintf("system:user:contact:code:%d:%s", userId, strings.ToLower(strings.TrimSpace(contact)))
}

func registerCodeDailyCountKey(tenantId string, contact string) string {
	return fmt.Sprintf("system:register:code:daily:%s:%s:%s", tenantId, strings.ToLower(strings.TrimSpace(contact)), time.Now().Format("20060102"))
}

func registerCodeIpCountKey(ip string) string {
	return fmt.Sprintf("system:register:code:ip:%s:%s", ip, time.Now().Format("2006010215"))
}

func registerCodeDailyLimitTTL() time.Duration {
	now := time.Now()
	tomorrow := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	return time.Until(tomorrow)
}

func maskRegisterContact(contact string) string {
	if isPhoneContact(contact) && len(contact) == 11 {
		return contact[:3] + "****" + contact[7:]
	}
	if at := strings.Index(contact, "@"); at > 1 {
		return contact[:1] + "****" + contact[at:]
	}
	return contact
}

func renderRegisterTemplate(template string, contact string, code string) string {
	replacer := strings.NewReplacer(
		"{contact}", contact,
		"{code}", code,
		"${contact}", contact,
		"${code}", code,
	)
	return replacer.Replace(template)
}

func getRegisterConfig(ctx context.Context, key string, defaultValue string) string {
	value, err := mcache.GetSystemConfig(ctx, key, defaultValue)
	if err != nil || strings.TrimSpace(value) == "" {
		return g.Cfg().MustGet(ctx, key, defaultValue).String()
	}
	return value
}

func parseRegisterSmsConfig(ctx context.Context) (cfg registerSmsConfig, err error) {
	cfg.URL = g.Cfg().MustGet(ctx, "register.sms.url", "").String()
	cfg.Method = g.Cfg().MustGet(ctx, "register.sms.method", "POST").String()
	cfg.Headers = g.Cfg().MustGet(ctx, "register.sms.headers", map[string]string{}).MapStrStr()
	cfg.BodyTemplate = g.Cfg().MustGet(ctx, "register.sms.bodyTemplate", `{"phone":"{contact}","code":"{code}"}`).String()
	cfg.SuccessStatus = g.Cfg().MustGet(ctx, "register.sms.successStatus", 200).Int()
	return cfg, nil
}

func parseRegisterEmailConfig(ctx context.Context) (cfg registerEmailConfig, err error) {
	cfg.Host = g.Cfg().MustGet(ctx, "register.email.host", "").String()
	cfg.Port = g.Cfg().MustGet(ctx, "register.email.port", 465).Int()
	cfg.Username = g.Cfg().MustGet(ctx, "register.email.username", "").String()
	cfg.Password = g.Cfg().MustGet(ctx, "register.email.password", "").String()
	cfg.From = g.Cfg().MustGet(ctx, "register.email.from", "").String()
	cfg.FromName = g.Cfg().MustGet(ctx, "register.email.fromName", "DTU管理平台").String()
	cfg.Subject = g.Cfg().MustGet(ctx, "register.email.subject", "注册验证码").String()
	cfg.BodyTemplate = g.Cfg().MustGet(ctx, "register.email.bodyTemplate", "您的注册验证码是：{code}，6小时内有效。").String()
	cfg.SSL = g.Cfg().MustGet(ctx, "register.email.ssl", true).Bool()
	return cfg, nil
}

func sendRegisterSmsCode(ctx context.Context, contact string, code string) error {
	cfg, err := parseRegisterSmsConfig(ctx)
	if err != nil {
		return gerror.Wrap(err, "短信验证码配置错误")
	}
	if strings.TrimSpace(cfg.URL) == "" {
		g.Log().Infof(ctx, "注册短信验证码发送接口未配置，跳过真实发送 contact=%s", maskRegisterContact(contact))
		return nil
	}
	method := strings.ToUpper(strings.TrimSpace(cfg.Method))
	if method == "" {
		method = "POST"
	}
	if cfg.SuccessStatus == 0 {
		cfg.SuccessStatus = 200
	}
	body := renderRegisterTemplate(cfg.BodyTemplate, contact, code)
	client := g.Client()
	client.SetHeader("Content-Type", "application/json")
	for k, v := range cfg.Headers {
		client.SetHeader(k, renderRegisterTemplate(v, contact, code))
	}
	var response *gclient.Response
	switch method {
	case "GET":
		response, err = client.Get(ctx, renderRegisterTemplate(cfg.URL, contact, code))
	default:
		response, err = client.Post(ctx, cfg.URL, body)
	}
	if err != nil {
		return gerror.Wrap(err, "调用短信验证码接口失败")
	}
	defer response.Close()
	if response.StatusCode != cfg.SuccessStatus {
		return gerror.Newf("调用短信验证码接口失败，状态码：%d，响应：%s", response.StatusCode, response.ReadAllString())
	}
	return nil
}

func sendRegisterEmailCode(ctx context.Context, contact string, code string) error {
	cfg, err := parseRegisterEmailConfig(ctx)
	if err != nil {
		return gerror.Wrap(err, "邮件验证码配置错误")
	}
	if strings.TrimSpace(cfg.Host) == "" || strings.TrimSpace(cfg.Username) == "" {
		g.Log().Infof(ctx, "注册邮件SMTP未配置，跳过真实发送 contact=%s", maskRegisterContact(contact))
		return nil
	}
	if cfg.Port == 0 {
		cfg.Port = 25
	}
	if cfg.Subject == "" {
		cfg.Subject = "注册验证码"
	}
	if cfg.BodyTemplate == "" {
		cfg.BodyTemplate = "您的注册验证码是：{code}，6小时内有效。"
	}
	from := cfg.From
	if from == "" {
		from = cfg.Username
	}
	body := renderRegisterTemplate(cfg.BodyTemplate, contact, code)
	fromHeader := from
	if cfg.FromName != "" {
		fromHeader = fmt.Sprintf("%s <%s>", cfg.FromName, from)
	}
	message := strings.Join([]string{
		"From: " + fromHeader,
		"To: " + contact,
		"Subject: " + cfg.Subject,
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=UTF-8",
		"",
		body,
	}, "\r\n")
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	auth := smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)
	if cfg.SSL {
		conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: cfg.Host, MinVersion: tls.VersionTLS12})
		if err != nil {
			return gerror.Wrap(err, "连接SMTP服务器失败")
		}
		defer conn.Close()
		client, err := smtp.NewClient(conn, cfg.Host)
		if err != nil {
			return gerror.Wrap(err, "创建SMTP客户端失败")
		}
		defer client.Close()
		if err = client.Auth(auth); err != nil {
			return gerror.Wrap(err, "SMTP认证失败")
		}
		if err = client.Mail(from); err != nil {
			return err
		}
		if err = client.Rcpt(contact); err != nil {
			return err
		}
		writer, err := client.Data()
		if err != nil {
			return err
		}
		if _, err = writer.Write([]byte(message)); err != nil {
			_ = writer.Close()
			return err
		}
		return writer.Close()
	}
	return smtp.SendMail(addr, auth, from, []string{contact}, []byte(message))
}

func (l *sSysUser) SendRegisterCode(ctx context.Context, param *model.SysUserRegisterCodeModel) (err error) {
	param.TenantId = normalizeRegisterTenantId(param.TenantId)
	if !isRegisterTenantAllowed(ctx, param.TenantId) {
		return gerror.New("该租户未开放注册")
	}
	param.Contact = strings.TrimSpace(param.Contact)
	if !isPhoneContact(param.Contact) && !isEmailContact(param.Contact) {
		return gerror.New("请输入正确的手机号或邮箱")
	}
	if err = service.SysCaptcha().VerifyCaptcha(ctx, param.CaptchaID, param.CaptchaValue); err != nil {
		return err
	}
	ip := utility.GetClientIp(ctx)
	if ip == "" {
		ip = "unknown"
	}
	ipCountKey := registerCodeIpCountKey(ip)
	ipCountValue, _ := mcache.Get(ctx, ipCountKey)
	if gconv.Int(ipCountValue) >= registerCodeIpLimit {
		return gerror.New("验证码发送过于频繁，请稍后再试")
	}
	dailyCountKey := registerCodeDailyCountKey(param.TenantId, param.Contact)
	dailyCountValue, err := mcache.Get(ctx, dailyCountKey)
	if err == nil && gconv.Int(dailyCountValue) >= registerCodeDailyLimit {
		return gerror.Newf("当天验证码发送次数已达上限，每个手机号或邮箱每天最多发送%d条", registerCodeDailyLimit)
	}
	code := grand.Digits(6)
	if err = mcache.Set(ctx, registerCodeCacheKey(param.TenantId, param.Contact), code, registerCodeTTL); err != nil {
		return err
	}
	if isPhoneContact(param.Contact) {
		err = sendRegisterSmsCode(ctx, param.Contact, code)
	} else {
		err = sendRegisterEmailCode(ctx, param.Contact, code)
	}
	if err != nil {
		_, _ = mcache.Instance().Remove(ctx, registerCodeCacheKey(param.TenantId, param.Contact))
		return err
	}
	if err = mcache.Set(ctx, dailyCountKey, gconv.Int(dailyCountValue)+1, registerCodeDailyLimitTTL()); err != nil {
		return err
	}
	if err = mcache.Set(ctx, ipCountKey, gconv.Int(ipCountValue)+1, registerCodeIpTTL); err != nil {
		return err
	}
	return nil
}

func (l *sSysUser) Register(ctx context.Context, param *model.SysUserRegisterModel) (err error) {
	if param == nil {
		return gerror.NewCode(gcode.CodeMissingParameter, "参数不能为空")
	}
	param.TenantId = normalizeRegisterTenantId(param.TenantId)
	if !isRegisterTenantAllowed(ctx, param.TenantId) {
		return gerror.New("该租户未开放注册")
	}
	param.Contact = strings.TrimSpace(param.Contact)
	if param.Contact == "" {
		param.Contact = strings.TrimSpace(param.UserName)
	}
	if param.UserName == "" {
		param.UserName = param.Contact
	}
	param.UserName = strings.TrimSpace(param.UserName)
	if param.UserName == "" {
		return gerror.NewCode(gcode.CodeMissingParameter, "用户账号不能为空")
	}
	if param.Password == "" {
		return gerror.NewCode(gcode.CodeMissingParameter, "密码不能为空")
	}
	if param.ConfirmPassword == "" {
		param.ConfirmPassword = param.Password
	}
	if param.CompanyName == "" {
		param.CompanyName = param.UserName
	}
	if param.Password != param.ConfirmPassword {
		return gerror.New("两次输入的密码不一致")
	}
	// 注册必须提供短信/邮箱验证码；图形验证码只用于“发送验证码”前置校验，
	// 不能单独作为建号凭据（否则匿名请求可绕过手机号/邮箱归属校验）。
	if strings.TrimSpace(param.Code) == "" {
		return gerror.NewCode(consts.CodeCaptchaError, "请输入短信或邮箱验证码")
	}
	if !isPhoneContact(param.Contact) && !isEmailContact(param.Contact) {
		return gerror.New("请输入正确的手机号或邮箱")
	}
	if err = l.verifyRegisterCode(ctx, param.TenantId, param.Contact, param.Code); err != nil {
		return err
	}

	// 检查是否开启用户注册功能
	registerConfig := &model.SysConfigViewModel{}
	mod := g.DB().Model(dao.SysConfig.Table())
	mod = mod.Where(dao.SysConfig.Columns().ConfigKey, "sys.account.registerUser")
	mod = mod.Where(dao.SysConfig.Columns().TenantId, param.TenantId)
	err = mod.Scan(&registerConfig)
	if err != nil {
		return gerror.New("请联系管理员开启用户注册功能")
	}
	if registerConfig == nil || registerConfig.ConfigValue != "true" {
		return gerror.New("请联系管理员开启用户注册功能")
	}

	// 获取租户信息
	tenant, err := service.SysTenant().View(ctx, &model.SysTenantViewParam{
		TenantId: param.TenantId,
	})
	if err != nil {
		return err
	}
	if tenant == nil {
		return gerror.New("租户无效")
	}

	// 获取租户的默认注册组织ID
	config := &model.SysConfigViewModel{}
	mod = g.DB().Model(dao.SysConfig.Table())
	mod = mod.Where(dao.SysConfig.Columns().ConfigKey, consts.ConfigKeyTenantDefaultRegisterDeptId)
	mod = mod.Where(dao.SysConfig.Columns().TenantId, param.TenantId)
	err = mod.Scan(&config)
	if err != nil {
		return gerror.New("该租户不允许自主注册")
	}
	if config == nil || config.ConfigValue == "" {
		return gerror.New("该租户不允许自主注册")
	}
	registerDeptId := gconv.Int64(config.ConfigValue)
	deptTotal, err := dao.SysDept.Ctx(ctx).
		Where(dao.SysDept.Columns().TenantId, param.TenantId).
		Where(dao.SysDept.Columns().DeptId, registerDeptId).
		WhereNull(dao.SysDept.Columns().DeletedAt).
		Count()
	if err != nil {
		return err
	}
	if deptTotal == 0 {
		return gerror.New("注册部门配置无效")
	}

	// 默认注册角色必须在目标租户内且不能是平台超管角色，避免公开注册直接提权。
	var registerRoleId int64
	roleConfig := &model.SysConfigViewModel{}
	roleMod := g.DB().Model(dao.SysConfig.Table())
	roleMod = roleMod.Where(dao.SysConfig.Columns().ConfigKey, consts.ConfigKeyTenantDefaultRegisterRoleId)
	roleMod = roleMod.Where(dao.SysConfig.Columns().TenantId, param.TenantId)
	if err = roleMod.Scan(&roleConfig); err != nil {
		return gerror.New("注册角色配置无效")
	}
	if roleConfig != nil && roleConfig.ConfigValue != "" {
		registerRoleId = gconv.Int64(roleConfig.ConfigValue)
		if registerRoleId == consts.SuperAdminRoleId {
			return gerror.New("注册角色配置无效")
		}
		roleTotal, roleErr := dao.SysRole.Ctx(ctx).
			Where(dao.SysRole.Columns().TenantId, param.TenantId).
			Where(dao.SysRole.Columns().RoleId, registerRoleId).
			WhereNull(dao.SysRole.Columns().DeletedAt).
			Count()
		if roleErr != nil {
			return roleErr
		}
		if roleTotal == 0 {
			return gerror.New("注册角色配置无效")
		}
	}

	// 验证用户名是否存在
	mod1 := g.DB().Model(dao.SysUser.Table())
	mod1 = mod1.Where(dao.SysUser.Columns().UserName, param.UserName)
	mod1 = mod1.Where(dao.SysUser.Columns().TenantId, param.TenantId)
	total, err := mod1.Count()
	if err != nil {
		return err
	}
	if total > 0 {
		return gerror.New("用户名已存在")
	}
	if isPhoneContact(param.Contact) {
		total, err = g.DB().Model(dao.SysUser.Table()).
			Where(dao.SysUser.Columns().Phonenumber, param.Contact).
			Where(dao.SysUser.Columns().TenantId, param.TenantId).
			Count()
		if err != nil {
			return err
		}
		if total > 0 {
			return gerror.NewCode(consts.CodePhoneExists, "手机号已存在")
		}
	} else {
		total, err = g.DB().Model(dao.SysUser.Table()).
			Where(dao.SysUser.Columns().Email, param.Contact).
			Where(dao.SysUser.Columns().TenantId, param.TenantId).
			Count()
		if err != nil {
			return err
		}
		if total > 0 {
			return gerror.NewCode(consts.CodeEmailExists, "邮箱已存在")
		}
	}
	// 随机生成5位字符
	salt := utility.RandomString(5)
	password := utility.PasswordEncrypt(param.Password, salt)

	newUser := &entity.SysUser{
		UserName: param.UserName,
		NickName: param.CompanyName,
		Password: password,
		Salt:     salt,
		TenantId: param.TenantId,
		DeptId:   registerDeptId,
		Status:   consts.SysDeptStatusNormal,
		Remark:   "注册公司：" + param.CompanyName,
	}
	if isPhoneContact(param.Contact) {
		newUser.Phonenumber = param.Contact
	} else if isEmailContact(param.Contact) {
		newUser.Email = param.Contact
	}
	newUser.CreatedBy = 0
	newUser.CreatedAt = gtime.Now()
	newUser.UpdatedBy = 0
	newUser.UpdatedAt = gtime.Now()

	userId, err := dao.SysUser.Ctx(ctx).Data(newUser).InsertAndGetId()
	if err != nil {
		return err
	}

	// 配置已在插入前校验：只写目标租户内、非超管的默认角色。
	if registerRoleId > 0 {
		d := map[string]any{
			dao.SysUserRole.Columns().TenantId: param.TenantId,
			dao.SysUserRole.Columns().UserId:   userId,
			dao.SysUserRole.Columns().RoleId:   registerRoleId,
		}
		_, err = dao.SysUserRole.Ctx(ctx).Data(d).Insert()
		if err != nil {
			g.Log().Error(ctx, "新增注册用户默认角色失败", err)
		}
	}
	// 验证码在 verifyRegisterCode 中已一次性消费，这里不再重复处理。
	return nil
}

// Status 更新用户状态
func (l *sSysUser) Status(ctx context.Context, param *model.SysUserStatusParam) (err error) {
	if param == nil || param.UserId <= 0 {
		return gerror.NewCode(gcode.CodeMissingParameter, "用户ID不能为空")
	}
	if param.Status == "" {
		return gerror.NewCode(gcode.CodeMissingParameter, "状态不能为空")
	}
	target, err := l.loadUserForMutation(ctx, param.UserId)
	if err != nil {
		return err
	}
	if err = l.ensureCanMutateUser(ctx, target); err != nil {
		return err
	}
	result, err := l.Model(ctx).Where(dao.SysUser.Columns().UserId, param.UserId).Data(map[string]any{
		dao.SysUser.Columns().Status: param.Status,
	}).OmitEmptyData().Update()
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		// MySQL 对“值未变化”的 UPDATE 可能返回 0 行；目标已加载并校验过，直接视为成功。
		if affected == 0 && target.Status == param.Status {
			return nil
		}
		return gerror.NewCode(consts.CodeUserNotFound, "更新状态失败：目标用户不存在或无权操作")
	}
	if param.Status != consts.SysUserStatusNormal {
		l.clearUserPermissionCache(ctx, param.UserId)
		if revokeErr := service.SysAuth().RevokeUserTokens(ctx, param.UserId); revokeErr != nil {
			g.Log().Warningf(ctx, "sSysUser.Status RevokeUserTokens failed, userId: %d, err: %v", param.UserId, revokeErr)
		}
	}
	event.EventsInstance().Emit(ctx, consts.EventKeyUserUpdate, param.UserId)
	return nil
}

// 批量查询用户迷你信息
func (l *sSysUser) BatchGetUserMiniInfo(ctx context.Context, userIds []int64) (users []*model.SysUserMiniModel, err error) {
	err = dao.SysUser.Ctx(ctx).
		WhereIn(dao.SysUser.Columns().UserId, userIds).
		WhereNull(dao.SysUser.Columns().DeletedAt).
		Scan(&users)
	if err != nil {
		return nil, err
	}
	return users, nil
}
