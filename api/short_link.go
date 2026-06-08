package api

import (
	"github.com/cngamesdk/shortlink/global"
	"github.com/cngamesdk/shortlink/response"
	"github.com/cngamesdk/shortlink/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Create(c *gin.Context) {
	var req service.CreateShortLinkReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithCode(response.CodeParamErr, err.Error(), c)
		return
	}

	resp, err := service.CreateShortLink(c.Request.Context(), &req, "api")
	if err != nil {
		global.LOG.ErrorCtx(c.Request.Context(), "创建短链接失败", zap.Error(err))
		response.FailWithMessage("创建失败: "+err.Error(), c)
		return
	}

	response.OkWithData(resp, c)
}

func List(c *gin.Context) {
	var req service.ShortLinkListReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithCode(response.CodeParamErr, err.Error(), c)
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	resp, err := service.ShortLinkList(c.Request.Context(), &req)
	if err != nil {
		response.FailWithMessage("查询失败: "+err.Error(), c)
		return
	}

	response.OkWithData(resp, c)
}

func Update(c *gin.Context) {
	var req service.UpdateShortLinkReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithCode(response.CodeParamErr, err.Error(), c)
		return
	}

	if err := service.UpdateShortLink(c.Request.Context(), &req); err != nil {
		response.FailWithMessage("更新失败: "+err.Error(), c)
		return
	}

	response.Ok(c)
}

func Detail(c *gin.Context) {
	var req service.ShortLinkDetailReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithCode(response.CodeParamErr, err.Error(), c)
		return
	}

	resp, err := service.ShortLinkDetail(c.Request.Context(), req.Id)
	if err != nil {
		response.FailWithMessage("查询失败: "+err.Error(), c)
		return
	}

	response.OkWithData(resp, c)
}

func Delete(c *gin.Context) {
	var req service.ShortLinkDetailReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithCode(response.CodeParamErr, err.Error(), c)
		return
	}

	if err := service.DeleteShortLink(c.Request.Context(), req.Id); err != nil {
		response.FailWithMessage("删除失败: "+err.Error(), c)
		return
	}

	response.Ok(c)
}
