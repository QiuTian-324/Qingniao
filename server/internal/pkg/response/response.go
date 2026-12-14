package response

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"im/server/internal/pkg/errcode"
)

type Body struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	TraceID string `json:"traceId,omitempty"`
}

const CtxTraceID = "traceId"

func traceID(c *gin.Context) string {
	if v, ok := c.Get(CtxTraceID); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// OK 返回成功响应，data 为 nil 时输出 null。
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Body{Code: 0, Message: "ok", Data: data, TraceID: traceID(c)})
}

// Fail 返回业务错误。
func Fail(c *gin.Context, e *errcode.Error) {
	if e == nil {
		e = errcode.ErrInternal
	}
	status := e.HTTP
	if status == 0 {
		status = http.StatusBadRequest
	}
	c.AbortWithStatusJSON(status, Body{Code: e.Code, Message: e.Msg, TraceID: traceID(c)})
}

// FailErr 兼容直接返回 error 的场景：业务错误原样透出，其他一律 500。
func FailErr(c *gin.Context, err error) {
	var be *errcode.Error
	if errors.As(err, &be) {
		Fail(c, be)
		return
	}
	Fail(c, errcode.ErrInternal)
}

// Bind 统一参数绑定失败处理，返回是否继续。
func Bind(c *gin.Context, obj any) bool {
	if err := c.ShouldBindJSON(obj); err != nil {
		Fail(c, errcode.ErrParam.WithMsg("参数格式有误："+err.Error()))
		return false
	}
	return true
}
