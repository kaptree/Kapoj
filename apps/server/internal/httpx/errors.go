package httpx

import "net/http"

// AppError is an error that maps to a specific HTTP status and API error code.
type AppError struct {
	Status  int
	Code    int
	Message string
}

func (e *AppError) Error() string { return e.Message }

func newErr(status, code int, msg string) *AppError {
	return &AppError{Status: status, Code: code, Message: msg}
}

var (
	ErrBadRequest              = newErr(http.StatusBadRequest, 40000, "请求体格式错误")
	ErrAIKeyNotConfigured      = newErr(http.StatusBadRequest, 40002, "AI 加密密钥未配置")
	ErrInvalidEmailToken       = newErr(http.StatusBadRequest, 40003, "链接无效或已过期")
	ErrUnauthorized            = newErr(http.StatusUnauthorized, 40100, "未登录或登录已过期")
	ErrInvalidCredentials      = newErr(http.StatusUnauthorized, 40101, "账号或密码错误")
	ErrInvalidAgentToken       = newErr(http.StatusUnauthorized, 40102, "Agent token 无效或已吊销")
	ErrForbidden               = newErr(http.StatusForbidden, 40300, "没有权限执行此操作")
	ErrUserBanned              = newErr(http.StatusForbidden, 40301, "账号已被封禁")
	ErrContestAIDisabled       = newErr(http.StatusForbidden, 40302, "比赛期间已禁用 AI")
	ErrEmailNotVerified        = newErr(http.StatusForbidden, 40303, "邮箱尚未验证，请先完成邮箱验证")
	ErrAgentDisabled           = newErr(http.StatusForbidden, 40304, "Agent 已停用")
	ErrNotFound                = newErr(http.StatusNotFound, 40400, "资源不存在")
	ErrNoAgentProblem          = newErr(http.StatusNotFound, 40401, "没有可领取的题目")
	ErrUsernameTaken           = newErr(http.StatusConflict, 40901, "用户名已被占用")
	ErrEmailTaken              = newErr(http.StatusConflict, 40902, "邮箱已被注册")
	ErrSlugTaken               = newErr(http.StatusConflict, 40903, "题目标识已存在")
	ErrJobRunning              = newErr(http.StatusConflict, 40904, "任务正在执行")
	ErrPayloadTooLarge         = newErr(http.StatusRequestEntityTooLarge, 41300, "请求体过大")
	ErrTooManyAttempts         = newErr(http.StatusTooManyRequests, 42901, "登录失败次数过多，请 5 分钟后再试")
	ErrTooManySubmissions      = newErr(http.StatusTooManyRequests, 42902, "提交过于频繁，请稍后再试")
	ErrTooManyAIRequests       = newErr(http.StatusTooManyRequests, 42903, "AI 请求过于频繁，请稍后再试")
	ErrTooManyPasswordAttempts = newErr(http.StatusTooManyRequests, 42904, "修改密码尝试次数过多，请 5 分钟后再试")
	ErrTooManyEmailRequests    = newErr(http.StatusTooManyRequests, 42905, "邮件请求过于频繁，请稍后再试")
	ErrTooManyAgentRequests    = newErr(http.StatusTooManyRequests, 42906, "Agent 请求过于频繁，请稍后再试")
	ErrTooManyCodeRuns         = newErr(http.StatusTooManyRequests, 42907, "代码运行过于频繁，请稍后再试")
	ErrCodeRunQueueFull        = newErr(http.StatusTooManyRequests, 42908, "在线运行队列已满，请稍后再试")
	ErrInternal                = newErr(http.StatusInternalServerError, 50000, "服务器内部错误")
	ErrBadGateway              = newErr(http.StatusBadGateway, 50200, "AI 服务调用失败")
	ErrMailSendFailed          = newErr(http.StatusBadGateway, 50201, "邮件发送失败，请稍后重试")
	ErrUnavailable             = newErr(http.StatusServiceUnavailable, 50300, "依赖服务不可用")
	ErrMailNotConfigured       = newErr(http.StatusServiceUnavailable, 50301, "邮件服务未配置或未就绪")
)

// ErrValidation reports which input failed validation.
func ErrValidation(msg string) *AppError {
	return newErr(http.StatusBadRequest, 40001, msg)
}
