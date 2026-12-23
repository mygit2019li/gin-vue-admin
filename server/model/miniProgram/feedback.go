package miniProgram

// 反馈墙数据模型：一问一答，不做多轮对话。
//   /www/wwwroot/feedback/data/inbox/YYYY-MM-DD.json  当天全部反馈
//   /www/wwwroot/feedback/data/public.json            仅 public 条目（小程序公开列表）
//   /www/wwwroot/feedback/data/notices.json           置顶公告
//
// 状态 status：pending=待处理 / doing=处理中 / done=处理完成
// 可见性 visibility：public=所有人可见 / private=仅提问者可见
// 展示 show：false=待审核不展示（新提交默认） / true=后台审核通过后展示到反馈墙
//   show 用指针：nil=历史数据（无该字段，兼容为已展示），非 nil=明确值

// FeedbackItem 一条反馈（一问一答）
type FeedbackItem struct {
	ID         string `json:"id"`
	Q          string `json:"q"`          // 玩家问题
	A          string `json:"a"`          // 开发者回答（可空）
	OpenID     string `json:"openid"`     // 提问者 openid
	Source     string `json:"source"`     // 来源
	Time       string `json:"time"`        // 发起时间（完整 年-月-日 时:分:秒）
	AnswerTime string `json:"answer_time"` // 回答时间（完整 年-月-日 时:分:秒，未回答为空）
	Date       string `json:"date"`        // 展示短日期
	TS         int64  `json:"ts"`          // 发起 unix 秒
	Status     string `json:"status"`     // pending / doing / done
	Visibility string `json:"visibility"` // public / private
	Tag        string `json:"tag"`        // 标签（可选）
	Show       *bool  `json:"show"`       // nil=历史数据(视为已展示) / false=待审核 / true=已展示
}

// FeedbackPublicItem 展示用条目（public，不含 openid，但含按 openid 生成的昵称）
type FeedbackPublicItem struct {
	ID           string `json:"id"`
	Q            string `json:"q"`
	A            string `json:"a"`
	Name         string `json:"name"`          // 按 openid 稳定生成的昵称，替代「问」字展示
	QuestionTime string `json:"question_time"` // 提问时间（完整 年-月-日 时:分:秒）
	AnswerTime   string `json:"answer_time"`   // 回答时间（完整 年-月-日 时:分:秒，未回答为空）
	Status       string `json:"status"`
	Tag          string `json:"tag"`
	Date         string `json:"date"`
	TS           int64  `json:"ts"`
}

// Notice 置顶公告
type Notice struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Date string `json:"date"`
	TS   int64  `json:"ts"`
}

// FeedbackSubmitReq 玩家发起
type FeedbackSubmitReq struct {
	Q      string `json:"q"`
	Source string `json:"source"`
	Date   string `json:"date"`
	Code   string `json:"code"`
}

// FeedbackSaveReq 后台保存
type FeedbackSaveReq struct {
	ID         string `json:"id"`
	A          string `json:"a"`
	Status     string `json:"status"`
	Visibility string `json:"visibility"`
	Tag        string `json:"tag"`
	Date       string `json:"date"`
	Show       *bool  `json:"show"` // 是否展示到反馈墙；nil=不改动
}

// FeedbackDeleteReq 后台删除
//   scope=item：删除整条问题（回答一起删）
//   scope=answer：只删除回答（a 置空，问题保留）
type FeedbackDeleteReq struct {
	ID    string `json:"id"`
	Scope string `json:"scope"`
}

// NoticeSaveReq 后台添加公告
type NoticeSaveReq struct {
	Text string `json:"text"`
}
