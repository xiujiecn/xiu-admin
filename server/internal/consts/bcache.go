// Package consts
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package consts

const (
	KeySysAuthToken          = "login:%d:%s"          // 系统认证token缓存    login:{userId}:{uuid}
	KeySysAuthTokenReject    = "login_reject:%d:%s:"  // 系统认证token拒绝缓存 login_reject:{userId}:{uuid}
	KeySysAuthUserRevokeTime = "login:user_revoke:%d" // 用户维度token吊销时间戳，签发时间不晚于该值的 token 全部失效
	KeyLoginScanWechat       = "login:scan:wechat:%d" // 系统二维码登录缓存 hash  Key:SceneId  field:tempUserId value:QrcodeCacheModel
	KeyUserBindWechat        = "user:bind:wechat:%d"  // 系统二维码绑定缓存 hash  Key:SceneId field:userId value:QrcodeCacheModel
)
