package xt

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// GinHandler wraps a MultiTenantHandlerFunc into a standard gin.HandlerFunc.
func GinHandler(handler MultiTenantHandlerFunc) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		mc := new(MultiTenantContext)
		mc.Context = ctx

		tid, ti, err := tenantIdResolver(ctx)
		if err != nil {
			ctx.JSON(http.StatusForbidden, responseData{
				Code: http.StatusForbidden,
				Msg:  err.Error(),
			})
			return
		}
		mc.TenantId = tid
		mc.TenantInfo = ti

		db, exist := clientMap[tid]
		if !exist {
			ctx.JSON(http.StatusForbidden, responseData{
				Code: http.StatusForbidden,
				Msg:  "租户状态异常",
			})
			return
		}
		mc.DB = db
		mc.Reply = R(mc)
		handler(mc)
	}
}

// 获取租户ID
func getTenantId(ctx *gin.Context) (id string, info TenantInfo, err error) {
	var p tenantInfo
	if err = ctx.ShouldBindHeader(&p); err != nil {
		return
	}
	return p.TenantId, clientInfoMap[p.TenantId], nil
}

// GetAllTenantInfo 获取所有租户信息
func GetAllTenantInfo() (datas []TenantInfo) {
	for _, v := range clientInfoMap {
		datas = append(datas, v)
	}
	return
}
