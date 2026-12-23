package miniProgram

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/miniProgram"
	"go.uber.org/zap"
)

type FeedbackService struct{}

var (
	feedbackMu   sync.Mutex
	feedbackBase = "/www/wwwroot/feedback/data"
)

func feedbackDir() string      { if d := strings.TrimSpace(os.Getenv("FEEDBACK_DATA_DIR")); d != "" { return d }; return feedbackBase }
func inboxDir() string         { return filepath.Join(feedbackDir(), "inbox") }
func publicPath() string       { return filepath.Join(feedbackDir(), "public.json") }
func noticesPath() string      { return filepath.Join(feedbackDir(), "notices.json") }
func cstNow() time.Time        { return time.Now().In(time.FixedZone("CST", 8*3600)) }
func dayOf(t time.Time) string { return t.Format("2006-01-02") }

func randomID() string {
	b := make([]byte, 3); _, _ = rand.Read(b)
	return cstNow().Format("20060102150405") + "-" + hex.EncodeToString(b)
}

// nameFromOpenid 按 openid 稳定生成唯一昵称：形容词 + 动物 + 4位数字。
// 同一 openid 每次结果一致；不同 openid 组合空间 12*12*10000，碰撞概率极低。
var fbAdjs = []string{"温柔", "活泼", "好奇", "贪吃", "慵懒", "机灵", "安静", "调皮", "聪明", "可爱", "勇敢", "浪漫"}
var fbAnimals = []string{"小鹿", "小猫", "小兔", "小熊", "小狐", "小獾", "小鲸", "小鸮", "小熊猫", "小狼", "小鹿角", "小云豹"}

func nameFromOpenid(openid string) string {
	if strings.TrimSpace(openid) == "" { return "匿名访客" }
	h := fnv.New64a()
	_, _ = h.Write([]byte(openid))
	v := h.Sum64()
	adj := fbAdjs[int(v%uint64(len(fbAdjs)))]
	animal := fbAnimals[int((v/uint64(len(fbAdjs)))%uint64(len(fbAnimals)))]
	num := (v / 1000003) % 10000
	return fmt.Sprintf("%s%s%04d", adj, animal, num)
}

func readJSON(path string, out interface{}) bool {
	b, err := os.ReadFile(path)
	if err != nil { return false }
	return json.Unmarshal(b, out) == nil
}

func readRows(path string) []miniProgram.FeedbackItem {
	rows := []miniProgram.FeedbackItem{}
	if !readJSON(path, &rows) { return []miniProgram.FeedbackItem{} }
	return rows
}

func atomicWrite(path string, v interface{}) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil { return err }
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil { return err }
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0644); err != nil { return err }
	return os.Rename(tmp, path)
}

func allRows() []miniProgram.FeedbackItem {
	all := []miniProgram.FeedbackItem{}
	entries, err := os.ReadDir(inboxDir())
	if err != nil { return all }
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") { continue }
		all = append(all, readRows(filepath.Join(inboxDir(), e.Name()))...)
	}
	return all
}

// compat 兼容历史字段：旧数据 status 可能是 fixed/reply/plan/notice，映射为三值
func compat(r *miniProgram.FeedbackItem) {
	switch r.Status {
	case "done", "doing", "pending":
	default:
		switch r.Status {
		case "fixed", "reply", "notice": r.Status = "done"
		case "plan": r.Status = "doing"
		default: r.Status = "pending"
		}
	}
	if r.Visibility != "private" { r.Visibility = "public" }
	if r.Show == nil { t := true; r.Show = &t }   // 历史数据无 show 字段，兼容为已展示
	if r.AnswerTime == "" && strings.TrimSpace(r.A) != "" { r.AnswerTime = r.Time } // 历史数据回答时间缺失，用提问时间兜底
}

// isShown 是否已审核展示
func isShown(r miniProgram.FeedbackItem) bool { return r.Show != nil && *r.Show }

func rebuildPublic() (int, error) {
	all := allRows()
	out := []miniProgram.FeedbackPublicItem{}
	for _, r := range all {
		compat(&r)
		if !isShown(r) { continue }               // 未审核展示的不进公开列表
		if r.Visibility != "public" { continue }
		out = append(out, miniProgram.FeedbackPublicItem{
			ID: r.ID, Q: r.Q, A: r.A, Name: nameFromOpenid(r.OpenID),
			QuestionTime: r.Time, AnswerTime: r.AnswerTime,
			Status: r.Status, Tag: r.Tag, Date: r.Date, TS: r.TS,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].TS > out[j].TS })
	return len(out), atomicWrite(publicPath(), out)
}

func (s *FeedbackService) EnsurePublic() {
	if _, err := os.Stat(publicPath()); os.IsNotExist(err) {
		feedbackMu.Lock(); defer feedbackMu.Unlock()
		if _, err := rebuildPublic(); err != nil { global.GVA_LOG.Warn("feedback 初始化 public.json 失败", zap.Error(err)) }
	}
	if _, err := os.Stat(noticesPath()); os.IsNotExist(err) {
		feedbackMu.Lock(); defer feedbackMu.Unlock()
		_ = atomicWrite(noticesPath(), []miniProgram.Notice{})
	}
}

func codeToOpenid(code string) string {
	code = strings.TrimSpace(code)
	appid := strings.TrimSpace(os.Getenv("FEEDBACK_WX_APPID"))
	secret := strings.TrimSpace(os.Getenv("FEEDBACK_WX_SECRET"))
	if code == "" || appid == "" || secret == "" { return "" }
	q := url.Values{}
	q.Set("appid", appid); q.Set("secret", secret); q.Set("js_code", code); q.Set("grant_type", "authorization_code")
	resp, err := http.Get("https://api.weixin.qq.com/sns/jscode2session?" + q.Encode())
	if err != nil { global.GVA_LOG.Warn("feedback code2session 请求失败", zap.Error(err)); return "" }
	defer resp.Body.Close()
	var data struct { OpenID string `json:"openid"`; ErrCode int `json:"errcode"`; ErrMsg string `json:"errmsg"` }
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil { global.GVA_LOG.Warn("feedback code2session 解析失败", zap.Error(err)); return "" }
	if data.OpenID == "" { global.GVA_LOG.Warn("feedback code2session 无 openid", zap.Int("errcode", data.ErrCode), zap.String("errmsg", data.ErrMsg)) }
	return data.OpenID
}

// sctNotify 收到提问后由后端调用 Server酱（方糖）推送到开发者微信。
// SendKey 从环境变量 FB_SCT_KEY 读取（明文只在服务器，不进代码库）。
// 推送失败只记日志，绝不影响反馈入库。
func sctNotify(q, source, date string) {
	key := strings.TrimSpace(os.Getenv("FB_SCT_KEY"))
	if key == "" { return }
	src := strings.TrimSpace(source)
	if src == "" { src = "未知页面" }
	// 兼容旧客户端传的英文代号
	if src == "home" || src == "feedback" { src = "反馈墙" }
	if src == "bgpick" { src = "选背景页" }
	desp := "【猫咪小游戏·新反馈】\n" + q + "\n\n来源：" + src + " · " + date
	form := url.Values{}
	form.Set("title", "猫咪小游戏 · 新反馈")
	form.Set("desp", desp)
	req, err := http.NewRequest("POST", "https://sctapi.ftqq.com/"+key+".send", strings.NewReader(form.Encode()))
	if err != nil { global.GVA_LOG.Warn("feedback 方糖推送构造失败", zap.Error(err)); return }
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil { global.GVA_LOG.Warn("feedback 方糖推送失败", zap.Error(err)); return }
	defer resp.Body.Close()
	var out struct { Code int `json:"code"`; Message string `json:"message"` }
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if out.Code != 0 { global.GVA_LOG.Warn("feedback 方糖业务失败", zap.Int("code", out.Code), zap.String("msg", out.Message)) }
}

// Submit 玩家发起反馈
func (s *FeedbackService) Submit(req miniProgram.FeedbackSubmitReq) (string, error) {
	q := strings.TrimSpace(req.Q)
	if q == "" { return "", errors.New("内容不能为空") }
	if len([]rune(q)) > 100 { q = string([]rune(q)[:100]) }
	now := cstNow(); oid := codeToOpenid(req.Code)
	show := false   // 新提交默认不展示，后台审核勾选「展示」后才进反馈墙
	item := miniProgram.FeedbackItem{
		ID: randomID(), Q: q, OpenID: oid, Source: req.Source,
		Time: now.Format("2006-01-02 15:04:05"), Date: req.Date, TS: now.Unix(),
		Status: "pending", Visibility: "public", Show: &show,
	}
	if item.Date == "" { item.Date = fmt.Sprintf("%d/%d", int(now.Month()), now.Day()) }
	feedbackMu.Lock(); defer feedbackMu.Unlock()
	path := filepath.Join(inboxDir(), dayOf(now)+".json")
	rows := readRows(path); rows = append(rows, item)
	if err := atomicWrite(path, rows); err != nil { return "", err }
	if _, err := rebuildPublic(); err != nil { global.GVA_LOG.Warn("feedback 重建公开列表失败", zap.Error(err)) }
	// 异步通知开发者，不阻塞玩家提交（推送失败只记日志）
	qNotify, srcNotify, dateNotify := item.Q, item.Source, item.Date
	go sctNotify(qNotify, srcNotify, dateNotify)
	return item.ID, nil
}

// Wall 玩家拉取：公告 + 该用户可见反馈（全部 public + 自己 private）
func (s *FeedbackService) Wall(code string) ([]miniProgram.Notice, []miniProgram.FeedbackPublicItem) {
	notices := []miniProgram.Notice{}
	readJSON(noticesPath(), &notices)
	sort.Slice(notices, func(i, j int) bool { return notices[i].TS > notices[j].TS })

	oid := codeToOpenid(code)
	all := allRows()
	items := []miniProgram.FeedbackPublicItem{}
	for _, r := range all {
		compat(&r)
		if !isShown(r) { continue }               // 未审核展示的不给玩家看（含提问者自己）
		if r.Visibility != "public" && !(oid != "" && r.OpenID == oid) { continue }
		items = append(items, miniProgram.FeedbackPublicItem{
			ID: r.ID, Q: r.Q, A: r.A, Name: nameFromOpenid(r.OpenID),
			QuestionTime: r.Time, AnswerTime: r.AnswerTime,
			Status: r.Status, Tag: r.Tag, Date: r.Date, TS: r.TS,
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].TS > items[j].TS })
	return notices, items
}

// List 后台全部（不做可见性过滤）
func (s *FeedbackService) List() ([]miniProgram.FeedbackItem, int, int, error) {
	all := allRows()
	for i := range all { compat(&all[i]) }
	sort.Slice(all, func(i, j int) bool { return all[i].TS > all[j].TS })
	shown := 0
	for _, r := range all { if isShown(r) { shown++ } }
	return all, len(all), shown, nil
}

// Save 后台保存：回答/状态/可见性/标签/日期
func (s *FeedbackService) Save(req miniProgram.FeedbackSaveReq) (int, error) {
	if req.ID == "" { return 0, errors.New("缺少 id") }
	st := req.Status
	switch st {
	case "pending", "doing", "done":
	default: st = "pending"
	}
	feedbackMu.Lock(); defer feedbackMu.Unlock()
	entries, err := os.ReadDir(inboxDir())
	if err != nil { return 0, err }
	hit := false
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") { continue }
		path := filepath.Join(inboxDir(), e.Name())
		rows := readRows(path); changed := false
		for i := range rows {
			if rows[i].ID != req.ID { continue }
			oldA := rows[i].A
			rows[i].A = req.A
			// 回答时间：有回答且内容新增/变更时记录当前时间；回答清空时一并清空
			if strings.TrimSpace(req.A) == "" {
				rows[i].AnswerTime = ""
			} else if strings.TrimSpace(oldA) == "" || oldA != req.A {
				rows[i].AnswerTime = cstNow().Format("2006-01-02 15:04:05")
			}
			rows[i].Status = st
			rows[i].Tag = req.Tag
			if req.Date != "" { rows[i].Date = req.Date }
			if req.Visibility == "private" { rows[i].Visibility = "private" } else { rows[i].Visibility = "public" }
			if req.Show != nil { rows[i].Show = req.Show }   // 后台审核：勾选展示 / 取消展示
			hit, changed = true, true
			break
		}
		if changed { if err := atomicWrite(path, rows); err != nil { return 0, err } }
	}
	if !hit { return 0, errors.New("未找到该反馈") }
	return rebuildPublic()
}

// Delete 后台删除：scope=item 删整条（回答一起删）/ scope=answer 只删回答（a 置空）
func (s *FeedbackService) Delete(id, scope string) error {
	if id == "" { return errors.New("缺少 id") }
	feedbackMu.Lock(); defer feedbackMu.Unlock()
	entries, err := os.ReadDir(inboxDir())
	if err != nil { return err }
	hit := false
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") { continue }
		path := filepath.Join(inboxDir(), e.Name())
		rows := readRows(path)
		next := make([]miniProgram.FeedbackItem, 0, len(rows))
		changed := false
		for _, r := range rows {
			if r.ID != id { next = append(next, r); continue }
			hit = true
			if scope == "answer" {
				r.A = ""                 // 只删回答，问题保留
				r.AnswerTime = ""        // 回答时间一并清空
				next = append(next, r)
			} else {
				changed = true           // 删整条：不 append，连同回答一起移除
				continue
			}
			changed = true
		}
		if changed {
			if err := atomicWrite(path, next); err != nil { return err }
		}
	}
	if !hit { return errors.New("未找到该反馈") }
	if _, err := rebuildPublic(); err != nil { return err }
	return nil
}

// Notices 公告列表
func (s *FeedbackService) Notices() []miniProgram.Notice {
	out := []miniProgram.Notice{}
	readJSON(noticesPath(), &out)
	sort.Slice(out, func(i, j int) bool { return out[i].TS > out[j].TS })
	return out
}

// AddNotice 后台添加置顶公告
func (s *FeedbackService) AddNotice(text string) error {
	text = strings.TrimSpace(text)
	if text == "" { return errors.New("内容不能为空") }
	if len([]rune(text)) > 200 { text = string([]rune(text)[:200]) }
	feedbackMu.Lock(); defer feedbackMu.Unlock()
	out := []miniProgram.Notice{}
	readJSON(noticesPath(), &out)
	now := cstNow()
	out = append(out, miniProgram.Notice{
		ID: randomID(), Text: text,
		Date: fmt.Sprintf("%d/%d", int(now.Month()), now.Day()), TS: now.Unix(),
	})
	return atomicWrite(noticesPath(), out)
}

// DeleteNotice 后台删除公告
func (s *FeedbackService) DeleteNotice(id string) error {
	feedbackMu.Lock(); defer feedbackMu.Unlock()
	out := []miniProgram.Notice{}
	readJSON(noticesPath(), &out)
	kept := out[:0]
	for _, n := range out { if n.ID != id { kept = append(kept, n) } }
	return atomicWrite(noticesPath(), kept)
}

// PublicList 兼容旧调用
func (s *FeedbackService) PublicList() ([]miniProgram.FeedbackPublicItem, error) {
	b, err := os.ReadFile(publicPath())
	if err != nil {
		if os.IsNotExist(err) { s.EnsurePublic(); b, err = os.ReadFile(publicPath()) }
		if err != nil { return []miniProgram.FeedbackPublicItem{}, err }
	}
	out := []miniProgram.FeedbackPublicItem{}
	if err := json.Unmarshal(b, &out); err != nil { return []miniProgram.FeedbackPublicItem{}, err }
	return out, nil
}
