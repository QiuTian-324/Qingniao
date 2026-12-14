package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// SaveRefresh 记录 refresh token 白名单，单用户单会话（新登录顶掉旧会话）。
func (c *Client) SaveRefresh(ctx context.Context, uid, jti string, ttl time.Duration) error {
	ctx, cancel := c.withTimeout(ctx, 3*time.Second)
	defer cancel()
	return c.rdb.Set(ctx, key(KeyRefreshToken, uid), jti, ttl).Err()
}

// RefreshValid 校验 refresh token 是否仍在白名单内。
func (c *Client) RefreshValid(ctx context.Context, uid, jti string) bool {
	ctx, cancel := c.withTimeout(ctx, 3*time.Second)
	defer cancel()
	v, err := c.rdb.Get(ctx, key(KeyRefreshToken, uid)).Result()
	if err != nil {
		return false
	}
	return v == jti
}

// RevokeRefresh 退出登录 / 修改密码时清除。
func (c *Client) RevokeRefresh(ctx context.Context, uid string) error {
	ctx, cancel := c.withTimeout(ctx, 3*time.Second)
	defer cancel()
	return c.rdb.Del(ctx, key(KeyRefreshToken, uid)).Err()
}

// BlacklistAccess 主动登出时让未过期的 access token 立即失效。
func (c *Client) BlacklistAccess(ctx context.Context, jti string, ttl time.Duration) error {
	if ttl <= 0 {
		return nil
	}
	ctx, cancel := c.withTimeout(ctx, 3*time.Second)
	defer cancel()
	return c.rdb.Set(ctx, key(KeyBlacklist, jti), "1", ttl).Err()
}

func (c *Client) IsAccessBlacklisted(ctx context.Context, jti string) bool {
	ctx, cancel := c.withTimeout(ctx, 2*time.Second)
	defer cancel()
	n, err := c.rdb.Exists(ctx, key(KeyBlacklist, jti)).Result()
	return err == nil && n > 0
}

// ---- 登录失败计数 ----

func (c *Client) IncrLoginFail(ctx context.Context, account string, ttl time.Duration) (int64, error) {
	ctx, cancel := c.withTimeout(ctx, 3*time.Second)
	defer cancel()
	k := key(KeyLoginFail, account)
	n, err := c.rdb.Incr(ctx, k).Result()
	if err != nil {
		return 0, err
	}
	if n == 1 {
		c.rdb.Expire(ctx, k, ttl)
	}
	return n, nil
}

func (c *Client) LoginFailCount(ctx context.Context, account string) int64 {
	ctx, cancel := c.withTimeout(ctx, 2*time.Second)
	defer cancel()
	n, err := c.rdb.Get(ctx, key(KeyLoginFail, account)).Int64()
	if err != nil {
		return 0
	}
	return n
}

func (c *Client) ResetLoginFail(ctx context.Context, account string) {
	ctx, cancel := c.withTimeout(ctx, 2*time.Second)
	defer cancel()
	c.rdb.Del(ctx, key(KeyLoginFail, account))
}

// ---- 好友申请频控 ----

// IncrRequestLimit 返回该配对在窗口内的累计申请次数。
func (c *Client) IncrRequestLimit(ctx context.Context, fromUID, toUID string, ttl time.Duration) (int64, error) {
	ctx, cancel := c.withTimeout(ctx, 3*time.Second)
	defer cancel()
	k := key(KeyRequestLimit, fromUID+":"+toUID)
	n, err := c.rdb.Incr(ctx, k).Result()
	if err != nil {
		return 0, err
	}
	if n == 1 {
		c.rdb.Expire(ctx, k, ttl)
	}
	return n, nil
}

// ---- 通用限流（注册等） ----

func (c *Client) Hit(ctx context.Context, k string, limit int64, ttl time.Duration) (bool, error) {
	ctx, cancel := c.withTimeout(ctx, 3*time.Second)
	defer cancel()
	n, err := c.rdb.Incr(ctx, k).Result()
	if err != nil {
		return false, err
	}
	if n == 1 {
		c.rdb.Expire(ctx, k, ttl)
	}
	return n <= limit, nil
}

var _ = redis.Nil
