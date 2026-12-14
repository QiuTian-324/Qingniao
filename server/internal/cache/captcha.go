package cache

import (
	"time"

	"github.com/mojocn/base64Captcha"
)

const captchaTTL = 2 * time.Minute

// Captcha 图形验证码，答案存服务端（进程内存即可，多实例部署时替换为 Redis store）。
type Captcha struct {
	store  base64Captcha.Store
	driver base64Captcha.Driver
}

func NewCaptcha() *Captcha {
	// 4 位数字，宽度 120 高度 44，干扰点 60，强干扰线
	driver := base64Captcha.NewDriverDigit(44, 120, 4, 0.7, 60)
	return &Captcha{
		store:  base64Captcha.NewMemoryStore(2048, captchaTTL),
		driver: driver,
	}
}

// Generate 返回 captchaId 与可直接放进 <img src> 的 base64 图片。
func (c *Captcha) Generate() (id, b64 string, err error) {
	id, b64, _, err = base64Captcha.NewCaptcha(c.driver, c.store).Generate()
	return id, b64, err
}

// Verify 校验并立即失效，防止同一码复用。
func (c *Captcha) Verify(id, answer string) bool {
	if id == "" || answer == "" {
		return false
	}
	return c.store.Verify(id, answer, true)
}
