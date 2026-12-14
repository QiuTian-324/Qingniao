package cache

import (
	"context"
	"strconv"
	"time"
)

const onlineTTL = 90 * time.Second

// SetOnline 心跳续期；同一用户多端登录时后者覆盖前者（P0 单端在线）。
func (c *Client) SetOnline(ctx context.Context, uid, connID string) error {
	ctx, cancel := c.withTimeout(ctx, 2*time.Second)
	defer cancel()
	return c.rdb.Set(ctx, key(KeyOnline, uid), connID, onlineTTL).Err()
}

func (c *Client) SetOffline(ctx context.Context, uid string) {
	ctx, cancel := c.withTimeout(ctx, 2*time.Second)
	defer cancel()
	c.rdb.Del(ctx, key(KeyOnline, uid))
}

func (c *Client) IsOnline(ctx context.Context, uid string) bool {
	ctx, cancel := c.withTimeout(ctx, 1*time.Second)
	defer cancel()
	n, err := c.rdb.Exists(ctx, key(KeyOnline, uid)).Result()
	return err == nil && n > 0
}

// BatchOnline 一次性读取多个 uid 的在线状态，避免 N 次往返。
func (c *Client) BatchOnline(ctx context.Context, uids []string) map[string]bool {
	res := make(map[string]bool, len(uids))
	if len(uids) == 0 {
		return res
	}
	keys := make([]string, 0, len(uids))
	for _, u := range uids {
		keys = append(keys, key(KeyOnline, u))
	}
	ctx, cancel := c.withTimeout(ctx, 2*time.Second)
	defer cancel()
	vals, err := c.rdb.MGet(ctx, keys...).Result()
	if err != nil {
		return res
	}
	for i, v := range vals {
		res[uids[i]] = v != nil
	}
	return res
}

// ---- 好友申请未读数 ----

func (c *Client) IncrFriendReqUnread(ctx context.Context, uid string) int64 {
	ctx, cancel := c.withTimeout(ctx, 2*time.Second)
	defer cancel()
	k := key(KeyUnreadFriend, uid)
	pipe := c.rdb.TxPipeline()
	incr := pipe.HIncrBy(ctx, k, "pending", 1)
	pipe.HSet(ctx, k, "syncedAt", time.Now().Unix())
	_, err := pipe.Exec(ctx)
	if err != nil {
		return 0
	}
	return incr.Val()
}

func (c *Client) DecrFriendReqUnread(ctx context.Context, uid string, n int64) {
	if n <= 0 {
		return
	}
	ctx, cancel := c.withTimeout(ctx, 2*time.Second)
	defer cancel()
	k := key(KeyUnreadFriend, uid)
	pipe := c.rdb.TxPipeline()
	decr := pipe.HIncrBy(ctx, k, "pending", -n)
	pipe.HSet(ctx, k, "syncedAt", time.Now().Unix())
	_, err := pipe.Exec(ctx)
	if err == nil && decr.Val() < 0 {
		c.rdb.HSet(ctx, k, "pending", 0)
	}
}

func (c *Client) GetFriendReqUnread(ctx context.Context, uid string) int64 {
	n, _ := c.GetFriendReqUnreadWithSync(ctx, uid)
	return n
}

// GetFriendReqUnreadWithSync 返回未读数和上次回源时间（Unix 秒）。
// syncedAt 为 0 表示缓存里还没有可信快照，调用方应回源数据库。
func (c *Client) GetFriendReqUnreadWithSync(ctx context.Context, uid string) (int64, int64) {
	ctx, cancel := c.withTimeout(ctx, 2*time.Second)
	defer cancel()
	k := key(KeyUnreadFriend, uid)
	vals, err := c.rdb.HMGet(ctx, k, "pending", "syncedAt").Result()
	if err != nil || len(vals) < 2 {
		return 0, 0
	}
	n, _ := strconv.ParseInt(strconvString(vals[0]), 10, 64)
	syncedAt, _ := strconv.ParseInt(strconvString(vals[1]), 10, 64)
	return n, syncedAt
}

// SetFriendReqUnread 用数据库回源结果覆盖缓存，并记录同步时间。
func (c *Client) SetFriendReqUnread(ctx context.Context, uid string, n int64) {
	if n < 0 {
		n = 0
	}
	ctx, cancel := c.withTimeout(ctx, 2*time.Second)
	defer cancel()
	k := key(KeyUnreadFriend, uid)
	c.rdb.HSet(ctx, k, "pending", n, "syncedAt", time.Now().Unix())
}

// strconvString 把 redis 的 interface{} 值转成字符串（nil -> ""）。
func strconvString(v any) string {
	if v == nil {
		return ""
	}
	s, _ := v.(string)
	return s
}

func (c *Client) ResetFriendReqUnread(ctx context.Context, uid string) {
	ctx, cancel := c.withTimeout(ctx, 2*time.Second)
	defer cancel()
	c.rdb.Del(ctx, key(KeyUnreadFriend, uid))
}
