package errcode

import "net/http"

// Error 是业务错误：Code 给前端判断，Msg 直接可展示，HTTP 用于状态码。
type Error struct {
	Code int    `json:"code"`
	Msg  string `json:"message"`
	HTTP int    `json:"-"`
}

func (e *Error) Error() string { return e.Msg }

func New(code int, msg string, httpStatus int) *Error {
	return &Error{Code: code, Msg: msg, HTTP: httpStatus}
}

// WithMsg 复制一份错误并替换文案，用于补充上下文（如"用户名 xxx 已存在"）。
func (e *Error) WithMsg(msg string) *Error {
	cp := *e
	cp.Msg = msg
	return &cp
}

// 通用
var (
	ErrParam        = New(10001, "参数校验失败", http.StatusBadRequest)
	ErrUnauthorized = New(10002, "未登录或登录已失效", http.StatusUnauthorized)
	ErrForbidden    = New(10003, "没有操作权限", http.StatusForbidden)
	ErrTooManyReq   = New(10004, "请求过于频繁，请稍后再试", http.StatusTooManyRequests)
	ErrNotFound     = New(10005, "资源不存在", http.StatusNotFound)
	ErrInternal     = New(50000, "服务器开小差了，请稍后再试", http.StatusInternalServerError)
)

// 账号
var (
	ErrWrongPassword   = New(20001, "用户名或密码错误", http.StatusBadRequest)
	ErrUsernameTaken   = New(20002, "用户名已被占用", http.StatusBadRequest)
	ErrUserDisabled    = New(20003, "账号已被禁用，请联系管理员", http.StatusForbidden)
	ErrLoginLocked     = New(20004, "失败次数过多，请 15 分钟后再试", http.StatusTooManyRequests)
	ErrCaptchaInvalid  = New(20005, "验证码错误或已过期", http.StatusBadRequest)
	ErrOldPassword     = New(20006, "原密码不正确", http.StatusBadRequest)
	ErrSamePassword    = New(20007, "新密码不能与原密码相同", http.StatusBadRequest)
	ErrUserNotFound    = New(20008, "用户不存在", http.StatusNotFound)
	ErrTokenInvalid    = New(20009, "登录凭证无效，请重新登录", http.StatusUnauthorized)
	ErrAccountConflict = New(20010, "该邮箱或手机号已被绑定", http.StatusBadRequest)
)

// 好友
var (
	ErrAlreadyFriend  = New(30001, "你们已经是好友了", http.StatusBadRequest)
	ErrAddSelf        = New(30002, "不能添加自己为好友", http.StatusBadRequest)
	ErrRequestPending = New(30003, "已有待处理的申请，请勿重复提交", http.StatusBadRequest)
	ErrReversePending = New(30004, "对方已向你发起申请，请到「新的朋友」处理", http.StatusBadRequest)
	ErrRequestHandled = New(30005, "申请不存在或已处理", http.StatusBadRequest)
	ErrNotFriend      = New(30006, "你们还不是好友", http.StatusBadRequest)
	ErrFriendOpLimit  = New(30007, "操作过于频繁，请稍后再试", http.StatusTooManyRequests)
	ErrTargetNotFound = New(30008, "用户不存在", http.StatusNotFound)
	ErrBlockedByUser  = New(30009, "对方已将你加入黑名单", http.StatusBadRequest)
	ErrAlreadyBlocked = New(30010, "你已将该用户加入黑名单，请先解除", http.StatusBadRequest)
	ErrNotBlocked     = New(30011, "该用户不在你的黑名单中", http.StatusBadRequest)
	ErrGroupNotFound  = New(30012, "分组不存在", http.StatusNotFound)
	ErrGroupExists    = New(30013, "分组名称已存在", http.StatusBadRequest)
	ErrGroupDefault   = New(30014, "默认分组不能删除或重命名", http.StatusBadRequest)
	ErrGroupHasMember = New(30015, "分组内还有好友，请先移动后再删除", http.StatusBadRequest)
)

// 消息（4xxxx）
var (
	ErrConvNotFound    = New(40001, "会话不存在", http.StatusNotFound)
	ErrNotConvMember   = New(40002, "你不是该会话成员", http.StatusForbidden)
	ErrMessageNotFound = New(40003, "消息不存在或已删除", http.StatusNotFound)
	ErrRecallTimeout   = New(40004, "消息超过 2 分钟，无法撤回", http.StatusBadRequest)
	ErrChatBlocked     = New(40005, "对方已被拉黑或拉黑了你，无法发送", http.StatusBadRequest)
	ErrGroupFull       = New(40006, "群人数已达上限", http.StatusBadRequest)
	ErrNoGroupPerm     = New(40007, "只有群主或管理员可执行此操作", http.StatusForbidden)
	ErrFileHashBad     = New(40008, "文件哈希校验失败", http.StatusBadRequest)
	ErrFileTooLarge    = New(40009, "文件体积超限", http.StatusRequestEntityTooLarge)
	ErrFileTypeBad     = New(40010, "不支持的文件类型", http.StatusUnsupportedMediaType)
	ErrMomentNotFound  = New(40011, "动态不存在或无权查看", http.StatusNotFound)
	ErrMomentNoAccess  = New(40012, "超出可见范围", http.StatusForbidden)
)

// AI 助手（6xxxx）
var (
	ErrAIDisabled      = New(60001, "AI 服务尚未配置", http.StatusServiceUnavailable)
	ErrAIConvNotFound  = New(60002, "对话不存在", http.StatusNotFound)
	ErrAIBadInput      = New(60003, "请输入要发送的内容", http.StatusBadRequest)
	ErrAIModelNotFound = New(60004, "模型不存在或未开通", http.StatusBadRequest)
	ErrAIUpstream      = New(60005, "AI 服务暂时不可用，请稍后重试", http.StatusBadGateway)
	ErrAIBadSize       = New(60006, "不支持的图片尺寸", http.StatusBadRequest)
	ErrAITooFrequent   = New(60007, "AI 请求过于频繁，请稍后再试", http.StatusTooManyRequests)
	ErrAIBalance       = New(60008, "智谱 BigModel 账号余额不足或可用资源包已用完，请充值后再试", http.StatusPaymentRequired)
)
