// package system
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package system

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"xiuadmin/internal/consts"
	"xiuadmin/internal/dao"
	"xiuadmin/internal/library/bcache"
	"xiuadmin/internal/library/contexts"
	"xiuadmin/internal/library/errorx"
	"xiuadmin/internal/library/event"
	"xiuadmin/internal/model"
	"xiuadmin/internal/model/entity"
	"xiuadmin/internal/model/request"
	"xiuadmin/internal/service"
	"xiuadmin/utility"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
)

type sSysAuth struct {
}

func NewSysAuth() *sSysAuth {
	return &sSysAuth{}
}

func init() {
	service.RegisterSysAuth(NewSysAuth())
}

func (s *sSysAuth) Login(ctx context.Context, param *model.LoginParams) (res *model.LoginUserOut, token string, err error) {
	ip := utility.GetClientIp(ctx)
	logininfor := &model.SysLogininforAddModel{
		TenantId:   param.TenantId,
		UserName:   strings.TrimSpace(param.Username),
		ClientKey:  "web",
		DeviceType: "web",
		Ipaddr:     ip,
		Browser:    utility.GetBrowser(ctx),
		Os:         utility.GetOs(ctx),
		Status:     "0",
		Msg:        "登录成功",
		LoginTime:  gtime.Now(),
	}
	// 登录限速先于验证码校验：已经触发阈值的来源不再消耗验证码/口令校验资源。
	if err = s.checkLoginRate(ctx, param.TenantId, param.Username, ip); err != nil {
		g.Log().Warningf(ctx, "sSysAuth.Login blocked by rate limit, tenantId: %s, username: %s, ip: %s", param.TenantId, param.Username, ip)
		return nil, "", err
	}
	// 验证验证码
	err = service.SysCaptcha().VerifyCaptcha(ctx, param.CaptchaID, param.CaptchaValue)
	if err != nil {
		logininfor.Status = "1"
		logininfor.Msg = errorx.SafeMessage(err)
		addLogininforAsync(ctx, logininfor)
		// 验证码失败只累加来源 IP，避免第三方用错误验证码锁死他人账号。
		return nil, "", s.recordLoginFailure(ctx, param.TenantId, ip, param.Username, false, err)
	}
	// 获取用户信息
	user, err := service.SysUser().GetUserByUsernameAndPassword(ctx, param.TenantId, param.Username, param.Password)
	if err != nil {
		logininfor.Status = "1"
		logininfor.Msg = errorx.SafeMessage(err)
		addLogininforAsync(ctx, logininfor)
		return nil, "", s.recordLoginFailure(ctx, param.TenantId, ip, param.Username, true, err)
	}
	s.clearLoginFail(ctx, param.TenantId, param.Username, ip)
	userOut := &model.LoginUserOut{
		ID:       user.UserId,
		Username: user.UserName,
		NickName: user.NickName,
		Avatar:   user.Avatar,
		TenantId: user.TenantId,
		DeptId:   user.DeptId,
	}
	// 构建临时的上下文
	identity := &model.Identity{
		BaseClaims: model.BaseClaims{
			ID:       user.UserId,
			Username: user.UserName,
			NickName: user.NickName,
			TenantId: user.TenantId,
			DeptId:   user.DeptId,
			Roles:    []model.Role{},
			LoginAt:  time.Now().Unix(),
		},
	}
	contextModel := new(model.Context)
	contextModel.User = identity

	ctx = contexts.Set(ctx, contextModel)

	// 生成token
	claims, token, err := s.GenerateToken(ctx, userOut)
	if err != nil {
		logininfor.Status = "1"
		logininfor.Msg = errorx.SafeMessage(err)
		addLogininforAsync(ctx, logininfor)
		return nil, "", err
	}

	if err = service.SysUser().UpdateLoginInfo(ctx, user.UserId, ip); err != nil {
		g.Log().Warningf(ctx, "sSysAuth.Login UpdateLoginInfo failed, userId: %d, ip: %s, error: %v", user.UserId, ip, err)
	}

	// 保存登录日志
	go func() {
		// 归属地查询是外呼，必须放到异步日志链路，不能阻塞登录。
		logininfor.LoginLocation = utility.GetCityByIp(logininfor.Ipaddr)
		id, err := service.SysLogininfor().AddLogininfor(ctx, logininfor)
		if err != nil {
			return
		}

		// 保存在线列表
		service.SysUserOnline().Add(ctx, &model.SysUserOnlineAddModel{
			OnlineId:      id,
			TenantId:      user.TenantId,
			Uuid:          claims.UUID,
			UserName:      user.UserName,
			ClientKey:     "web",
			DeviceType:    "web",
			Ipaddr:        ip,
			LoginLocation: logininfor.LoginLocation,
			Browser:       utility.GetBrowser(ctx),
			Os:            utility.GetOs(ctx),
			Token:         token,
			LoginTime:     gtime.Now(),
			ExpireTime:    gtime.NewFromTime(claims.ExpiresAt.Time),
		})
	}()
	event.EventsInstance().Emit(ctx, consts.EventKeyUserLogin, user.UserId)
	return userOut, token, nil
}

// checkLoginRate 在验证码/密码校验前检查登录失败锁定。
func (s *sSysAuth) checkLoginRate(ctx context.Context, tenantId, username, ip string) error {
	if ip == "" {
		ip = "unknown"
	}
	ipCount, err := bcache.GetLoginFail(ctx, bcache.LoginFailIpKey(ip))
	if err != nil {
		g.Log().Errorf(ctx, "sSysAuth.checkLoginRate GetLoginFail(ip) failed, ip: %s, error: %v", ip, err)
		return gerror.New("服务暂不可用，请稍后重试")
	}
	if ipCount >= bcache.LoginFailIpLimit {
		return gerror.NewCode(consts.CodeLoginTooMany, consts.CodeLoginTooMany.Message())
	}
	accountKey := bcache.LoginFailAccountKey(tenantId, username, ip)
	accountCount, err := bcache.GetLoginFail(ctx, accountKey)
	if err != nil {
		g.Log().Errorf(ctx, "sSysAuth.checkLoginRate GetLoginFail(account) failed, key: %s, error: %v", accountKey, err)
		return gerror.New("服务暂不可用，请稍后重试")
	}
	if accountCount >= bcache.LoginFailAccountLimit {
		return gerror.NewCode(consts.CodeLoginTooMany, consts.CodeLoginTooMany.Message())
	}
	return nil
}

// recordLoginFailure 记录一次失败尝试；countAccount=false 时只累加来源 IP。
// 返回的 error 供登录接口直接响应；达到阈值时统一转为 10016。
func (s *sSysAuth) recordLoginFailure(ctx context.Context, tenantId, ip, username string, countAccount bool, cause error) error {
	if ip == "" {
		ip = "unknown"
	}
	limitHit := false
	if countAccount && strings.TrimSpace(username) != "" {
		count, err := bcache.IncrLoginFail(ctx, bcache.LoginFailAccountKey(tenantId, username, ip), bcache.LoginFailAccountWindow)
		if err != nil {
			g.Log().Errorf(ctx, "sSysAuth.recordLoginFailure IncrLoginFail(account) failed, error: %v", err)
			return gerror.New("服务暂不可用，请稍后重试")
		}
		if count >= bcache.LoginFailAccountLimit {
			limitHit = true
		}
	}
	count, err := bcache.IncrLoginFail(ctx, bcache.LoginFailIpKey(ip), bcache.LoginFailIpWindow)
	if err != nil {
		g.Log().Errorf(ctx, "sSysAuth.recordLoginFailure IncrLoginFail(ip) failed, error: %v", err)
		return gerror.New("服务暂不可用，请稍后重试")
	}
	if count >= bcache.LoginFailIpLimit {
		limitHit = true
	}
	if limitHit {
		return gerror.NewCode(consts.CodeLoginTooMany, consts.CodeLoginTooMany.Message())
	}
	return cause
}

// addLogininforAsync 异步写登录日志；归属地查询放到这里，避免阻塞登录。
func addLogininforAsync(ctx context.Context, info *model.SysLogininforAddModel) {
	if info == nil {
		return
	}
	infoCopy := *info
	go func() {
		defer func() {
			if r := recover(); r != nil {
				g.Log().Errorf(ctx, "addLogininforAsync panic: %v", r)
			}
		}()
		infoCopy.LoginLocation = utility.GetCityByIp(infoCopy.Ipaddr)
		if _, err := service.SysLogininfor().AddLogininfor(context.Background(), &infoCopy); err != nil {
			g.Log().Warningf(ctx, "addLogininforAsync AddLogininfor failed, error: %v", err)
		}
	}()
}

// clearLoginFail 登录成功后清理账号+IP 计数；来源 IP 计数保留到窗口自然过期，
// 避免攻击者用一个自有账号反复重置 IP 维度的爆破痕迹。
func (s *sSysAuth) clearLoginFail(ctx context.Context, tenantId, username, ip string) {
	if ip == "" {
		ip = "unknown"
	}
	if err := bcache.ClearLoginFail(ctx, bcache.LoginFailAccountKey(tenantId, username, ip)); err != nil {
		g.Log().Warningf(ctx, "sSysAuth.clearLoginFail ClearLoginFail(account) failed, error: %v", err)
	}
}

// 生成Token
func (s *sSysAuth) GenerateToken(ctx context.Context, user *model.LoginUserOut) (claims *model.CustomClaims, token string, err error) {
	ets := g.Cfg().MustGet(ctx, "jwt.expiresTime", "7d").String()
	bts := g.Cfg().MustGet(ctx, "jwt.bufferTime", "1d").String()
	iss := g.Cfg().MustGet(ctx, "jwt.issuer", "XiuAdmin").String()
	sk := g.Cfg().MustGet(ctx, "jwt.signingKey", "your_jwt_signing_key").String()
	et, _ := utility.ParseDuration(ets)
	bt, _ := utility.ParseDuration(bts)
	g.Log().Infof(ctx, "sSysAuth.GenerateToken 生成Token: userId:%d, tenantId:%s, et:%s, bt:%s, iss:%s", user.ID, user.TenantId, et, bt, iss)
	// 角色一律从数据库按租户解析，不能信任调用方传入的 RoleIds（role 1 会直接变成平台超管）。
	authorityIds, err := service.SysUser().GetUserRoleIds(ctx, user.ID)
	if err != nil {
		return nil, "", err
	}
	roles := make([]model.Role, 0)
	// 用户没有任何角色时直接跳过查询，避免空集合退化为全部角色
	if len(authorityIds) > 0 {
		rl, _, err := service.SysRole().List(ctx, &model.SysRoleListParam{
			PageInfo: request.PageInfo{
				Page:     1,
				PageSize: 5000,
			},
			RoleIds: authorityIds,
		})
		if err != nil {
			return nil, "", err
		}
		for _, r := range rl {
			roles = append(roles, model.Role{
				RoleId:    r.RoleId,
				DataScope: r.DataScope,
			})
		}
	}
	g.Log().Debugf(ctx, "sSysAuth.GenerateToken roles: %v", roles)
	uuidStr := user.UUID
	if uuidStr == "" {
		uuidStr = strings.ReplaceAll(uuid.New().String(), "-", "")
	}
	claims = &model.CustomClaims{
		BaseClaims: model.BaseClaims{
			UUID:     uuidStr,
			ID:       user.ID,
			Username: user.Username,
			NickName: user.NickName,
			TenantId: user.TenantId,
			DeptId:   user.DeptId,
			Roles:    roles,
			LoginAt:  time.Now().Unix(),
		},
		BufferTime: int64(bt / time.Second),
		RegisteredClaims: jwt.RegisteredClaims{
			Audience:  jwt.ClaimStrings{"XiuAdmin"},              // 受众
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(et)),    // 过期时间 7天  配置文件
			NotBefore: jwt.NewNumericDate(time.Now().Add(-1000)), // 签名生效时间
			Issuer:    iss,                                       // 发行人
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err = t.SignedString([]byte(sk))
	if err != nil {
		return nil, "", err
	}
	g.Log().Debugf(ctx, "sSysAuth.GenerateToken token created, userId: %d, uuid: %s, expiresAt: %s", claims.BaseClaims.ID, claims.BaseClaims.UUID, claims.ExpiresAt)
	bcache.SetSysAuthToken(ctx, claims.BaseClaims.ID, claims.BaseClaims.UUID, token, et)
	return claims, token, nil
}

// 解析Token
func (s *sSysAuth) ParseToken(ctx context.Context, token string) (claims *model.CustomClaims, err error) {
	sk := g.Cfg().MustGet(ctx, "jwt.signingKey", "your_jwt_signing_key").String()
	t, err := jwt.ParseWithClaims(token, &model.CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(sk), nil
	})
	if err != nil {

		return nil, err
	}
	if t.Claims.(*model.CustomClaims).ExpiresAt.Unix() < time.Now().Unix() {
		return nil, errors.New("token已过期")
	}
	baseClaims := t.Claims.(*model.CustomClaims).BaseClaims
	// 显式登出/强退：拒绝缓存命中即失效。
	rejectedToken, err := bcache.GetSysAuthTokenReject(ctx, baseClaims.ID, baseClaims.UUID)
	if err != nil {
		g.Log().Errorf(ctx, "sSysAuth.ParseToken GetSysAuthTokenReject failed, userId: %d, uuid: %s, error: %v", baseClaims.ID, baseClaims.UUID, err)
		return nil, err
	}
	if rejectedToken != "" {
		return nil, errors.New("token已登出")
	}
	// 用户维度吊销：密码重置、禁用、删除、角色变更后，签发时间不晚于吊销时间戳的 token 全部失效。
	revokedAt, err := bcache.GetSysAuthUserRevokeTime(ctx, baseClaims.ID)
	if err != nil {
		g.Log().Errorf(ctx, "sSysAuth.ParseToken GetSysAuthUserRevokeTime failed, userId: %d, error: %v", baseClaims.ID, err)
		return nil, err
	}
	if revokedAt > 0 && baseClaims.LoginAt <= revokedAt {
		return nil, errors.New("登录状态已失效，请重新登录")
	}
	cacheToken, err := bcache.GetSysAuthToken(ctx, baseClaims.ID, baseClaims.UUID)
	if err != nil {
		g.Log().Errorf(ctx, "sSysAuth.ParseToken GetSysAuthToken failed, userId: %d, uuid: %s, error: %v", baseClaims.ID, baseClaims.UUID, err)
		return nil, err
	}
	// 会话不存在（登出/缓存清理/伪造 UUID）或与会话值不一致时必须拒绝。
	// 旧实现只检查缓存读取是否报错，而缓存缺失返回空值+nil，导致登出后的 token 仍然可用。
	if cacheToken == "" || cacheToken != token {
		return nil, errors.New("登录状态已失效，请重新登录")
	}
	// 登录态二次校验：账号被删除/停用而吊销缓存未覆盖（如直接改库、吊销写缓存失败）时，
	// 旧 token 仍可能在有效期内继续访问；这里按短 TTL 缓存校验账号状态，异常一律失效。
	if err = s.checkUserState(ctx, baseClaims.ID); err != nil {
		return nil, err
	}
	return t.Claims.(*model.CustomClaims), nil
}

// sysAuthUserStateCacheTTL 用户状态缓存时长：直接改库等绕过吊销流程的变更最迟在该时长内生效。
const sysAuthUserStateCacheTTL = 60 * time.Second

// checkUserState 校验用户当前是否仍可登录（未删除且状态正常）。
// 状态变更/删除会通过 RevokeUserTokens 主动清理缓存，避免等待 TTL。
func (s *sSysAuth) checkUserState(ctx context.Context, userId int64) error {
	if userId <= 0 {
		return errors.New("登录状态已失效，请重新登录")
	}
	status, err := bcache.GetSysAuthUserState(ctx, userId)
	if err != nil {
		g.Log().Errorf(ctx, "sSysAuth.checkUserState GetSysAuthUserState failed, userId: %d, error: %v", userId, err)
		return err
	}
	if status == "" {
		var user *entity.SysUser
		err = dao.SysUser.Ctx(ctx).
			Where(dao.SysUser.Columns().UserId, userId).
			WhereNull(dao.SysUser.Columns().DeletedAt).
			Fields(dao.SysUser.Columns().Status).
			Scan(&user)
		if err != nil {
			return err
		}
		if user == nil {
			status = consts.SysUserStatusDeleted
		} else if user.Status == "" {
			// 历史脏数据：登录查询未拦截空状态，这里与登录口径保持一致。
			status = consts.SysUserStatusNormal
		} else {
			status = user.Status
		}
		if cacheErr := bcache.SetSysAuthUserState(ctx, userId, status, sysAuthUserStateCacheTTL); cacheErr != nil {
			g.Log().Warningf(ctx, "sSysAuth.checkUserState SetSysAuthUserState failed, userId: %d, error: %v", userId, cacheErr)
		}
	}
	if status != consts.SysUserStatusNormal {
		return errors.New("登录状态已失效，请重新登录")
	}
	return nil
}

// 吊销用户全部已签发Token
func (s *sSysAuth) RevokeUserTokens(ctx context.Context, userId int64) (err error) {
	if userId <= 0 {
		return gerror.NewCode(gcode.CodeMissingParameter, "用户ID不能为空")
	}
	// 状态缓存与吊销时间戳一起失效，状态变更后下一次请求立即重新校验。
	if cacheErr := bcache.DelSysAuthUserState(ctx, userId); cacheErr != nil {
		g.Log().Warningf(ctx, "sSysAuth.RevokeUserTokens DelSysAuthUserState failed, userId: %d, error: %v", userId, cacheErr)
	}
	ttl := 8 * 24 * time.Hour
	if et, parseErr := utility.ParseDuration(g.Cfg().MustGet(ctx, "jwt.expiresTime", "7d").String()); parseErr == nil && et > 0 {
		ttl = et + 24*time.Hour
	}
	return bcache.SetSysAuthUserRevokeTime(ctx, userId, time.Now().Unix(), ttl)
}

// 删除Token
func (s *sSysAuth) DeleteToken(ctx context.Context, token string) (err error) {
	sk := g.Cfg().MustGet(ctx, "jwt.signingKey", "your_jwt_signing_key").String()
	t, err := jwt.ParseWithClaims(token, &model.CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(sk), nil
	})
	if err != nil {
		return err
	}
	timeout := t.Claims.(*model.CustomClaims).ExpiresAt.Unix() - time.Now().Unix()
	if timeout <= 0 {
		return nil
	}
	err = bcache.DelSysAuthToken(ctx, t.Claims.(*model.CustomClaims).BaseClaims.ID, t.Claims.(*model.CustomClaims).BaseClaims.UUID)
	if err != nil {
		return err
	}
	bcache.SetSysAuthTokenReject(ctx, t.Claims.(*model.CustomClaims).BaseClaims.ID, t.Claims.(*model.CustomClaims).BaseClaims.UUID, token, time.Duration(timeout)*time.Second)
	return nil
}

// 获取token
func (s *sSysAuth) GetAccessToken(ctx context.Context) (token string, err error) {
	authorization := g.RequestFromCtx(ctx).Header.Get("Authorization")
	authParam := g.RequestFromCtx(ctx).Get("access_token").String()
	if authorization == "" && authParam == "" {
		return "", gerror.NewCode(gcode.CodeNotImplemented)
	}
	token = strings.TrimPrefix(authorization, "Bearer ")
	if token == "" {
		token = authParam
	}
	return token, nil
}

// 根据Token获取当前登录用户信息
func (s *sSysAuth) GetCurrentUser(ctx context.Context) (claims *model.CustomClaims, err error) {
	// 获取token
	token, err := s.GetAccessToken(ctx)
	if err != nil {
		return nil, err
	}
	// 解析token
	claims, err = s.ParseToken(ctx, token)
	if err != nil {
		g.Log().Warningf(ctx, "sSysAuth.GetCurrentUser ParseToken failed, error: %v", err)
		return nil, err
	}
	return claims, nil
}

// 获取用户权限码
func (s *sSysAuth) GetUserAccessCodeList(ctx context.Context, userId int64) (accessCodeList []string, menuRoleAccessCodeList []string, err error) {
	accessCodeList = make([]string, 0)
	menuRoleAccessCodeList = make([]string, 0)
	roleDataScopeMap := make(map[int64]string)

	// 角色权限码
	roleIds, err := service.SysUser().GetUserRoleIds(ctx, userId)
	if err != nil {
		return nil, nil, err
	}
	if len(roleIds) > 0 {
		rl, _, err := service.SysRole().List(ctx, &model.SysRoleListParam{
			PageInfo: request.PageInfo{
				Page:     1,
				PageSize: 5000,
			},
			RoleIds: roleIds,
		})
		if err != nil {
			return nil, nil, err
		}
		for _, r := range rl {
			accessCodeList = append(accessCodeList, consts.SysCheckPermissionRolePrefix+r.RoleKey)
			roleDataScopeMap[r.RoleId] = r.DataScope
		}
	}
	g.Log().Infof(ctx, "sSysAuth.GetUserAccessCodeList roleIds: %v", roleIds)
	// 菜单权限码
	// 获取角色菜单列表
	rmList, err := service.SysRole().GetRoleListMenu(ctx, roleIds)
	if err != nil {
		return nil, nil, err
	}
	menuIds := make([]int64, 0)
	for _, menu := range rmList {
		menuIds = append(menuIds, menu.MenuId)
	}
	g.Log().Infof(ctx, "sSysAuth.GetUserAccessCodeList menuIds: %v", menuIds)
	if len(menuIds) > 0 {
		// 获取用户角色菜单
		menuList, _, err := service.SysMenu().List(ctx, &model.SysMenuListParam{
			MenuIds: menuIds,
		})
		if err != nil {
			return nil, nil, err
		}
		g.Log().Infof(ctx, "sSysAuth.GetUserAccessCodeList menuList: %v", menuList)
		for _, m := range menuList {
			accessCodeList = append(accessCodeList, consts.SysCheckPermissionMenuPrefix+m.Perms)
			for _, r := range rmList {
				if r.MenuId == m.MenuId {
					roleDS := roleDataScopeMap[r.RoleId]
					if r.DataScope != "" && r.DataScope != consts.SysRoleMenuDataScopeRole {
						roleDS = r.DataScope
					}
					if len(roleDS) < 1 {
						roleDS = consts.SysRoleDataScopeAll
					}
					menuRoleAccessCodeList = append(menuRoleAccessCodeList, consts.SysCheckPermissionMenuPrefix+m.Perms+"|"+gconv.String(r.RoleId)+"|"+roleDS)
				}
			}
		}
	}
	g.Log().Infof(ctx, "sSysAuth.GetUserAccessCodeList accessCodeList: %v", accessCodeList)
	// 获取用户岗位信息
	postIds, err := service.SysUser().GetUserPostIds(ctx, userId)
	if err != nil {
		return nil, nil, err
	}
	if len(postIds) > 0 {
		pl, _, err := service.SysPost().List(ctx, &model.SysPostListParam{
			PageInfo: request.PageInfo{
				Page:     1,
				PageSize: 5000,
			},
			PostIds: postIds,
		})
		if err != nil {
			return nil, nil, err
		}
		for _, p := range pl {
			accessCodeList = append(accessCodeList, consts.SysCheckPermissionPostPrefix+p.PostCode)
		}
	}
	// 获取用户信息
	user, err := service.SysUser().GetUserById(ctx, userId)
	if err != nil {
		return nil, nil, err
	}
	accessCodeList = append(accessCodeList, consts.SysCheckPermissionUserPrefix+user.UserName)
	accessCodeList = append(accessCodeList, consts.SysCheckPermissionCurrentUser)
	accessCodeList = slices.Compact(accessCodeList)
	return accessCodeList, menuRoleAccessCodeList, nil
}

// 根据openId登录
func (s *sSysAuth) LoginByOpenId(ctx context.Context, social *model.SysSocialListModel) (res *model.LoginUserOut, token string, err error) {
	// openId 登录必须已存在绑定关系，否则任意 openId 都能换取任意账号的 token
	if social.OpenId == "" {
		return nil, "", gerror.NewCode(consts.CodeNoPermission, "扫码登录信息无效")
	}
	user, err := service.SysUser().GetUserByUsername(ctx, social.User.UserName, social.User.TenantId)
	if err != nil {
		return nil, "用户不存在", err
	}
	if !s.hasSocialBinding(ctx, user.UserId, user.TenantId, social.OpenId, social.Source) {
		g.Log().Warningf(ctx, "sSysAuth.LoginByOpenId binding not found, userId: %d, openId: %s, source: %s", user.UserId, social.OpenId, social.Source)
		return nil, "", gerror.NewCode(consts.CodeNoPermission, "该微信未绑定此账号")
	}
	ip := utility.GetClientIp(ctx)
	logininfor := &model.SysLogininforAddModel{
		TenantId:   social.User.TenantId,
		UserName:   social.User.UserName,
		ClientKey:  "web",
		DeviceType: "web",
		Ipaddr:     ip,
		Browser:    utility.GetBrowser(ctx),
		Os:         utility.GetOs(ctx),
		Status:     "0",
		Msg:        "登录成功",
		LoginTime:  gtime.Now(),
	}
	userOut := &model.LoginUserOut{
		ID:       user.UserId,
		Username: user.UserName,
		NickName: user.NickName,
		Avatar:   user.Avatar,
		TenantId: user.TenantId,
		DeptId:   user.DeptId,
	}
	// 构建临时的上下文
	identity := &model.Identity{
		BaseClaims: model.BaseClaims{
			ID:       user.UserId,
			Username: user.UserName,
			NickName: user.NickName,
			TenantId: user.TenantId,
			DeptId:   user.DeptId,
			Roles:    []model.Role{},
			LoginAt:  time.Now().Unix(),
		},
	}
	contextModel := new(model.Context)
	contextModel.User = identity

	ctx = contexts.Set(ctx, contextModel)

	// 生成token
	claims, token, err := s.GenerateToken(ctx, userOut)
	if err != nil {
		logininfor.Status = "1"
		logininfor.Msg = errorx.SafeMessage(err)
		return nil, "", err
	}

	if err = service.SysUser().UpdateLoginInfo(ctx, user.UserId, ip); err != nil {
		g.Log().Warningf(ctx, "sSysAuth.LoginByOpenId UpdateLoginInfo failed, userId: %d, ip: %s, error: %v", user.UserId, ip, err)
	}

	// 保存登录日志
	go func() {
		logininfor.LoginLocation = utility.GetCityByIp(logininfor.Ipaddr)
		id, err := service.SysLogininfor().AddLogininfor(ctx, logininfor)
		if err != nil {
			return
		}

		// 保存在线列表
		service.SysUserOnline().Add(ctx, &model.SysUserOnlineAddModel{
			OnlineId:      id,
			TenantId:      user.TenantId,
			Uuid:          claims.UUID,
			UserName:      user.UserName,
			ClientKey:     "web",
			DeviceType:    "web",
			Ipaddr:        ip,
			LoginLocation: logininfor.LoginLocation,
			Browser:       utility.GetBrowser(ctx),
			Os:            utility.GetOs(ctx),
			Token:         token,
			LoginTime:     gtime.Now(),
			ExpireTime:    gtime.NewFromTime(claims.ExpiresAt.Time),
		})
	}()
	event.EventsInstance().Emit(ctx, consts.EventKeyUserLogin, user.UserId)
	return userOut, token, nil
}

// hasSocialBinding 校验 openId 是否已绑定到指定用户
func (s *sSysAuth) hasSocialBinding(ctx context.Context, userId int64, tenantId string, openId string, source string) bool {
	m := dao.SysSocial.Ctx(ctx).
		Where(dao.SysSocial.Columns().UserId, userId).
		Where(dao.SysSocial.Columns().TenantId, tenantId).
		Where(dao.SysSocial.Columns().OpenId, openId)
	if source != "" {
		m = m.Where(dao.SysSocial.Columns().Source, source)
	}
	count, err := m.Count()
	if err != nil {
		g.Log().Errorf(ctx, "sSysAuth.hasSocialBinding query failed, userId: %d, openId: %s, error: %v", userId, openId, err)
		return false
	}
	return count > 0
}
