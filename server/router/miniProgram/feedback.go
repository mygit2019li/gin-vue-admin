package miniProgram

import (
	"github.com/flipped-aurora/gin-vue-admin/server/api/v1"
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

type FeedbackRouter struct{}

func (s *FeedbackRouter) InitFeedbackRouter(Router *gin.RouterGroup, PublicRouter *gin.RouterGroup) {
	// 管理端：走 GVA 的 JWT + Casbin 鉴权，和后台其它菜单一致
	feedbackRouter := Router.Group("feedback").Use(middleware.OperationRecord())
	feedbackRouterWithoutRecord := Router.Group("feedback")
	// 玩家端：无需登录，供小程序提交与加载反馈墙
	publicRouter := PublicRouter.Group("feedback")

	api := v1.ApiGroupApp.MiniProgramApiGroup.FeedbackApi
	{
		feedbackRouterWithoutRecord.GET("list", api.List)
		feedbackRouterWithoutRecord.GET("notices", api.Notices)
		feedbackRouter.POST("save", api.Save)
		feedbackRouter.POST("delete", api.Delete)
		feedbackRouter.POST("addNotice", api.AddNotice)
		feedbackRouter.POST("deleteNotice", api.DeleteNotice)
	}
	{
		publicRouter.POST("submit", api.Submit)
		publicRouter.GET("wall", api.Wall)
		publicRouter.GET("public", api.PublicList)
	}
}
