package miniProgram

import "github.com/flipped-aurora/gin-vue-admin/server/service"

type ApiGroup struct {
	BannerApi
	MomentsApi
	FeedbackApi
}

var bannerService = service.ServiceGroupApp.MiniProgramServiceGroup.BannerService
var momentsService = service.ServiceGroupApp.MiniProgramServiceGroup.MomentsService
var feedbackService = service.ServiceGroupApp.MiniProgramServiceGroup.FeedbackService
