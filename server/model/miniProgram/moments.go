package miniProgram

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

type MomentsCategory struct {
	global.GVA_MODEL
	Name string `json:"name" form:"name" gorm:"column:name;comment:分类名称"`
	Sort int    `json:"sort" form:"sort" gorm:"column:sort;comment:排序"`
	IsHidden bool   `json:"isHidden" form:"isHidden" gorm:"column:is_hidden;comment:是否隐藏"`
}

func (MomentsCategory) TableName() string {
	return "mp_moments_categories"
}

type MomentsCopywriting struct {
	global.GVA_MODEL
	CategoryID    uint   `json:"categoryId" form:"categoryId" gorm:"column:category_id;comment:分类ID"`
	Text          string `json:"text" form:"text" gorm:"column:text;type:text;comment:文案内容"`
	Images        string `json:"images" form:"images" gorm:"column:images;type:text;comment:图片列表JSON"`
	Tags          string `json:"tags" form:"tags" gorm:"column:tags;type:varchar(500);comment:搜索标签(逗号分隔),来自图片内容识别"`
	Sort          int    `json:"sort" form:"sort" gorm:"column:sort;comment:排序"`
	IsHidden      bool   `json:"isHidden" form:"isHidden" gorm:"column:is_hidden;comment:是否隐藏"`
	ViewCount     int    `json:"viewCount" form:"viewCount" gorm:"column:view_count;default:0;comment:阅读数"`
	DownloadCount int    `json:"downloadCount" form:"downloadCount" gorm:"column:download_count;default:0;comment:下载数"`
}

func (MomentsCopywriting) TableName() string {
	return "mp_moments_copywriting"
}
