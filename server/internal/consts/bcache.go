// Package consts
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package consts

const (
	KeySysAuthToken          = "login:%d:%s"              // 系统认证token缓存    login:{userId}:{uuid}
	KeySysAuthTokenReject    = "login_reject:%d:%s:"      // 系统认证token拒绝缓存 login_reject:{userId}:{uuid}
	KeySysAuthUserRevokeTime = "login:user_revoke:%d"     // 用户维度token吊销时间戳，签发时间不晚于该值的 token 全部失效
	KeySysAuthUserState      = "login:user_state:%d"      // 用户状态缓存（登录态二次校验），变更/删除时清理
	KeyLoginFailAccount      = "login:fail:acct:%s:%s:%s" // 登录失败计数：租户+账号MD5+来源IP
	KeyLoginFailIp           = "login:fail:ip:%s"         // 登录失败计数：来源IP
	KeyRegisterCodeTry       = "register:code:try:%s:%s"  // 注册验证码尝试次数：租户+联系方式MD5
	KeyLoginScanWechat       = "login:scan:wechat:%d"     // 系统二维码登录缓存 hash  Key:SceneId  field:tempUserId value:QrcodeCacheModel
	KeyUserBindWechat        = "user:bind:wechat:%d"      // 系统二维码绑定缓存 hash  Key:SceneId field:userId value:QrcodeCacheModel
)
