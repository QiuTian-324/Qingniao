package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Key 前缀集中管理，避免散落在业务代码里。
const (
	KeyRefreshToken  = "im:token:refresh:"      // + uid  -> jti
	KeyBlacklist     = "im:token:black:"        // + jti  -> 1
	KeyCaptcha       = "im:captcha:"            // + captchaId
	KeyLoginFail     = "im:login:fail:"         // + account -> count
	KeyOnline        = "im:online:"             // + uid -> connId
	KeyUnreadFriend  = "im:unread:friend_req:"  // + uid -> hash
	KeyRequestLimit  = "im:req:limit:"          // + from:to -> count
	KeyRegisterLimit = "im:register:limit:"     // + ip
)

type Client struct {
	rdb *redis.Client
}

func New(addr, password string, db, poolSize int) *Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		PoolSize:     poolSize,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})
	return &Client{rdb: rdb}
}

func (c *Client) Raw() *redis.Client { return c.rdb }

func (c *Client) Ping(ctx context.Context) error {
	return c.rdb.Ping(ctx).Err()
}

func (c *Client) Close() error { return c.rdb.Close() }

func (c *Client) withTimeout(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, d)
}

func key(pattern, suffix string) string { return fmt.Sprintf("%s%s", pattern, suffix) }
