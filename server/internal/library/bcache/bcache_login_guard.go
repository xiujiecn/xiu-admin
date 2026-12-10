// Package bcache
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package bcache

import (
	"context"
	"fmt"
	"strings"
	"time"
	"xiuadmin/internal/consts"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/frame/g"
)

// 登录失败锁定阈值。账号维度按「租户+账号+来源IP」计数，避免第三方仅凭用户名锁死受害者。
const (
	LoginFailAccountLimit  = 5
	LoginFailAccountWindow = 15 * time.Minute
	LoginFailIpLimit       = 30
	LoginFailIpWindow      = 10 * time.Minute
)

// LoginFailAccountKey 账号+来源 IP 维度的失败计数键。
// 用户名先做 MD5，避免把账号明文写进 Redis key；同时统一大小写与空白。
func LoginFailAccountKey(tenantId, username, ip string) string {
	normalized := strings.ToLower(strings.TrimSpace(username))
	return fmt.Sprintf(consts.KeyLoginFailAccount, tenantId, gmd5.MustEncryptString(normalized), ip)
}

// LoginFailIpKey 来源 IP 维度的失败计数键。
func LoginFailIpKey(ip string) string {
	return fmt.Sprintf(consts.KeyLoginFailIp, ip)
}

// IncrLoginFail 递增失败计数并设置过期时间，返回递增后的值。
func IncrLoginFail(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	redis := g.Redis()
	count, err := redis.Incr(ctx, key)
	if err != nil {
		return 0, err
	}
	if count == 1 {
		if _, err = redis.Expire(ctx, key, int64(ttl.Seconds())); err != nil {
			return count, err
		}
	}
	return count, nil
}

// GetLoginFail 读取失败计数，未命中返回 0。
func GetLoginFail(ctx context.Context, key string) (int64, error) {
	value, err := g.Redis().Get(ctx, key)
	if err != nil {
		return 0, err
	}
	if value == nil {
		return 0, nil
	}
	return value.Int64(), nil
}

// ClearLoginFail 清除失败计数（登录成功后调用）。
func ClearLoginFail(ctx context.Context, key string) error {
	_, err := g.Redis().Del(ctx, key)
	return err
}
