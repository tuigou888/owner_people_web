package service

// BizError 业务错误：携带面向用户的中文提示与可选 HTTP 状态码。
// handler 层统一识别该类错误并原样返回提示，避免把数据库/绑定层原始报错泄漏给客户端。
type BizError struct {
	Msg    string
	Status int
}

func (e *BizError) Error() string { return e.Msg }

// bizErr 400 业务校验错误
func bizErr(msg string) error {
	return &BizError{Msg: msg, Status: 400}
}

// bizStatusErr 指定状态码的业务错误（如 404 资源不存在）
func bizStatusErr(status int, msg string) error {
	return &BizError{Msg: msg, Status: status}
}
