package xt

import (
	"encoding/base64"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/lixh00/xt/utils"
	"log"
	"net/http"
	"os"
)

// Response defines the standard API response interface.
type Response interface {
	SetHeader(k, v string) Response
	Result(code int, data any, msg, err string)
	Ok()
	OkWithMessage(message string)
	OkWithData(data any)
	OkDetailed(data any, message string)
	Fail()
	FailWithMessage(message string)
	FailWithError(msg string, err error)
	FailWithErrorAndCode(msg string, err error, code int)
	FailWithMessageAndCode(message string, code int)
}

// 返回数据包装
type responseData struct {
	Code   int    `json:"code"`
	Data   any    `json:"data"`
	Msg    string `json:"message"`
	ErrMsg string `json:"errMsg,omitempty"`
}

type resp struct {
	ctx *gin.Context
}

// 定义状态码
const (
	ERROR   = http.StatusInternalServerError
	SUCCESS = http.StatusOK
)

// R creates a Response for the given multi-tenant context, setting tenant headers automatically.
func R(ctx *MultiTenantContext) Response {
	x := ctx.Context
	x.Header("Tenant-Id", ctx.TenantInfo.Id)                                                           // 租户Id
	x.Header("Tenant-Name", base64.StdEncoding.EncodeToString([]byte(ctx.TenantInfo.Name)))            // 租户名称
	x.Header("Tenant-Short-Name", base64.StdEncoding.EncodeToString([]byte(ctx.TenantInfo.ShortName))) // 租户简称
	x.Header("Tenant-Logo", base64.StdEncoding.EncodeToString([]byte(ctx.TenantInfo.Logo)))            // 租户logo
	x.Header("Tenant-Type-Code", ctx.TenantInfo.TypeCode)                                              // 租户类型代码
	if ctx.TenantInfo.Extended != nil {
		x.Header("Tenant-Version", utils.Get(ctx.TenantInfo.Extended, "version").ToString()) // 租户版本
	}
	return &resp{ctx: x}
}

// SetHeader sets a custom response header.
func (r *resp) SetHeader(k, v string) Response {
	r.ctx.Header(k, v)
	return r
}

// Result assembles and sends a JSON response.
func (r *resp) Result(code int, data any, msg, err string) {
	respData := responseData{
		Code:   code,
		Data:   data,
		Msg:    msg,
		ErrMsg: err,
	}

	if os.Getenv("SHOW_RESP_DATA") == "true" {
		bs, er := json.Marshal(respData)
		if er != nil {
			log.Printf("返回数据序列化失败: %s", er.Error())
		} else {
			log.Printf("返回数据: %s", string(bs))
		}
	}

	r.ctx.JSON(code, respData)
}

// Ok sends a success response with no data.
func (r *resp) Ok() {
	r.Result(SUCCESS, nil, "操作成功", "")
}

// OkWithMessage sends a success response with a custom message.
func (r *resp) OkWithMessage(message string) {
	r.Result(SUCCESS, nil, message, "")
}

// OkWithData sends a success response with data.
func (r *resp) OkWithData(data any) {
	r.Result(SUCCESS, data, "操作成功", "")
}

// OkDetailed sends a success response with data and a custom message.
func (r *resp) OkDetailed(data any, message string) {
	r.Result(SUCCESS, data, message, "")
}

// Fail sends a default failure response.
func (r *resp) Fail() {
	r.Result(ERROR, nil, "操作失败", "")
}

// FailWithMessage sends a failure response with a custom message.
func (r *resp) FailWithMessage(message string) {
	r.Result(ERROR, nil, message, "")
}

// FailWithError sends a failure response with a message and error detail.
func (r *resp) FailWithError(msg string, err error) {
	r.Result(ERROR, nil, msg, err.Error())
}

// FailWithErrorAndCode sends a failure response with a message, error detail, and custom status code.
func (r *resp) FailWithErrorAndCode(msg string, err error, code int) {
	r.Result(code, nil, msg, err.Error())
}

// FailWithMessageAndCode sends a failure response with a custom message and status code.
func (r *resp) FailWithMessageAndCode(message string, code int) {
	r.Result(code, nil, message, "")
}
