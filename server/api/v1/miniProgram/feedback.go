package miniProgram

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/flipped-aurora/gin-vue-admin/server/model/miniProgram"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type FeedbackApi struct{}

func (api *FeedbackApi) Submit(c *gin.Context) {
	var req miniProgram.FeedbackSubmitReq
	if err := c.ShouldBindJSON(&req); err != nil { response.FailWithMessage("参数错误", c); return }
	id, err := feedbackService.Submit(req)
	if err != nil { global.GVA_LOG.Warn("feedback 提交失败", zap.Error(err)); response.FailWithMessage(err.Error(), c); return }
	response.OkWithData(gin.H{"id": id}, c)
}

// Wall 玩家拉取：公告 + 可见反馈（公开路由）
func (api *FeedbackApi) Wall(c *gin.Context) {
	var body struct { Code string `json:"code"` }
	_ = c.ShouldBindJSON(&body)
	code := body.Code
	if code == "" { code = c.Query("code") }
	notices, items := feedbackService.Wall(code)
	c.JSON(200, gin.H{"notices": notices, "items": items})
}

// PublicList 公开列表文件（兼容）
func (api *FeedbackApi) PublicList(c *gin.Context) {
	list, err := feedbackService.PublicList()
	if err != nil { response.FailWithMessage("读取失败", c); return }
	c.JSON(200, list)
}

// List 后台全部
func (api *FeedbackApi) List(c *gin.Context) {
	rows, total, shown, err := feedbackService.List()
	if err != nil { global.GVA_LOG.Error("feedback 列表失败", zap.Error(err)); response.FailWithMessage("获取失败", c); return }
	response.OkWithDetailed(gin.H{"list": rows, "total": total, "shown": shown}, "获取成功", c)
}

// Save 后台保存
func (api *FeedbackApi) Save(c *gin.Context) {
	var req miniProgram.FeedbackSaveReq
	if err := c.ShouldBindJSON(&req); err != nil { response.FailWithMessage("参数错误", c); return }
	count, err := feedbackService.Save(req)
	if err != nil { global.GVA_LOG.Error("feedback 保存失败", zap.Error(err)); response.FailWithMessage(err.Error(), c); return }
	response.OkWithDetailed(gin.H{"shownTotal": count}, "保存成功", c)
}

// Notices 公告列表（后台）
func (api *FeedbackApi) Notices(c *gin.Context) {
	response.OkWithData(gin.H{"list": feedbackService.Notices()}, c)
}

// AddNotice 添加公告（后台）
func (api *FeedbackApi) AddNotice(c *gin.Context) {
	var req miniProgram.NoticeSaveReq
	if err := c.ShouldBindJSON(&req); err != nil { response.FailWithMessage("参数错误", c); return }
	if err := feedbackService.AddNotice(req.Text); err != nil { response.FailWithMessage(err.Error(), c); return }
	response.OkWithMessage("添加成功", c)
}

// DeleteNotice 删除公告（后台）
func (api *FeedbackApi) DeleteNotice(c *gin.Context) {
	var req struct { ID string `json:"id"` }
	if err := c.ShouldBindJSON(&req); err != nil { response.FailWithMessage("参数错误", c); return }
	if err := feedbackService.DeleteNotice(req.ID); err != nil { response.FailWithMessage(err.Error(), c); return }
	response.OkWithMessage("删除成功", c)
}

// Delete 删除反馈：scope=item 删整条 / scope=answer 只删回答（后台）
func (api *FeedbackApi) Delete(c *gin.Context) {
	var req miniProgram.FeedbackDeleteReq
	if err := c.ShouldBindJSON(&req); err != nil { response.FailWithMessage("参数错误", c); return }
	if err := feedbackService.Delete(req.ID, req.Scope); err != nil { response.FailWithMessage(err.Error(), c); return }
	response.OkWithMessage("删除成功", c)
}
