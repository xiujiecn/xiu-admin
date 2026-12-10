// Package bcache
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package bcache

import (
	"context"
	"fmt"
	"time"
	"xiuadmin/internal/consts"
	"xiuadmin/internal/library/cache"

	"github.com/gogf/gf/v2/frame/g"
)

// 设置系统认证token缓存
func SetSysAuthToken(ctx context.Context, userId int64, uuid string, token string, timeout time.Duration) (err error) {
	key := fmt.Sprintf(consts.KeySysAuthToken, userId, uuid)
	err = cache.Instance().Set(ctx, key, token, timeout)
	if err != nil {
		return err
	}
	return nil
}

// 获取系统认证token缓存
func GetSysAuthToken(ctx context.Context, userId int64, uuid string) (token string, err error) {
	key := fmt.Sprintf(consts.KeySysAuthToken, userId, uuid)
	t, err := cache.Instance().Get(ctx, key)
	if err != nil {
		g.Log().Errorf(ctx, "bcache.GetSysAuthToken Get failed,error: %v, userId: %d, uuid: %s, key: %s", err, userId, uuid, key)
		return "", err
	}
	return t.String(), nil
}

// 删除系统认证token缓存
func DelSysAuthToken(ctx context.Context, userId int64, uuid string) (err error) {
	key := fmt.Sprintf(consts.KeySysAuthToken, userId, uuid)
	_, err = cache.Instance().Remove(ctx, key)
	if err != nil {
		return err
	}
	return nil
}

// 设置系统认证token拒绝缓存
func SetSysAuthTokenReject(ctx context.Context, userId int64, uuid string, token string, timeout time.Duration) (err error) {
	key := fmt.Sprintf(consts.KeySysAuthTokenReject, userId, uuid)
	err = cache.Instance().Set(ctx, key, token, timeout)
	if err != nil {
		return err
	}
	return nil
}

// 获取系统认证token拒绝缓存
func GetSysAuthTokenReject(ctx context.Context, userId int64, uuid string) (token string, err error) {
	key := fmt.Sprintf(consts.KeySysAuthTokenReject, userId, uuid)
	t, err := cache.Instance().Get(ctx, key)
	if err != nil {
		return "", err
	}
	return t.String(), nil
}

// 删除系统认证token拒绝缓存
func DelSysAuthTokenReject(ctx context.Context, userId int64, uuid string) (err error) {
	key := fmt.Sprintf(consts.KeySysAuthTokenReject, userId, uuid)
	_, err = cache.Instance().Remove(ctx, key)
	if err != nil {
		return err
	}
	return nil
}

// SetSysAuthUserRevokeTime 设置用户维度token吊销时间戳。
func SetSysAuthUserRevokeTime(ctx context.Context, userId int64, revokedAt int64, timeout time.Duration) (err error) {
	key := fmt.Sprintf(consts.KeySysAuthUserRevokeTime, userId)
	return cache.Instance().Set(ctx, key, revokedAt, timeout)
}

// GetSysAuthUserRevokeTime 获取用户维度token吊销时间戳，未吊销时返回 0。
func GetSysAuthUserRevokeTime(ctx context.Context, userId int64) (revokedAt int64, err error) {
	key := fmt.Sprintf(consts.KeySysAuthUserRevokeTime, userId)
	value, err := cache.Instance().Get(ctx, key)
	if err != nil {
		return 0, err
	}
	if value == nil {
		return 0, nil
	}
	return value.Int64(), nil
}

// SetSysAuthUserState 设置用户状态缓存（登录态二次校验）。
func SetSysAuthUserState(ctx context.Context, userId int64, status string, timeout time.Duration) (err error) {
	key := fmt.Sprintf(consts.KeySysAuthUserState, userId)
	return cache.Instance().Set(ctx, key, status, timeout)
}

// GetSysAuthUserState 获取用户状态缓存，未缓存时返回空字符串。
func GetSysAuthUserState(ctx context.Context, userId int64) (status string, err error) {
	key := fmt.Sprintf(consts.KeySysAuthUserState, userId)
	value, err := cache.Instance().Get(ctx, key)
	if err != nil {
		return "", err
	}
	return value.String(), nil
}

// DelSysAuthUserState 删除用户状态缓存，状态变更/删除后调用。
func DelSysAuthUserState(ctx context.Context, userId int64) (err error) {
	key := fmt.Sprintf(consts.KeySysAuthUserState, userId)
	_, err = cache.Instance().Remove(ctx, key)
	return err
}
