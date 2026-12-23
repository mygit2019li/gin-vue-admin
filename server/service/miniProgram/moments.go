package miniProgram

import (
	"sort"
	"strings"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/miniProgram"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
	"gorm.io/gorm"
)

type MomentsService struct{}

// Categories
func (s *MomentsService) CreateCategory(category miniProgram.MomentsCategory) (err error) {
	err = global.GVA_DB.Create(&category).Error
	return err
}

func (s *MomentsService) DeleteCategory(category miniProgram.MomentsCategory) (err error) {
	err = global.GVA_DB.Delete(&category).Error
	return err
}

func (s *MomentsService) UpdateCategory(category miniProgram.MomentsCategory) (err error) {
	err = global.GVA_DB.Save(&category).Error
	return err
}

func (s *MomentsService) GetCategoryList() (list []miniProgram.MomentsCategory, err error) {
	err = global.GVA_DB.Order("sort desc").Find(&list).Error
	return
}

// Copywriting
func (s *MomentsService) CreateCopywriting(cp miniProgram.MomentsCopywriting) (err error) {
	err = global.GVA_DB.Create(&cp).Error
	return err
}

func (s *MomentsService) DeleteCopywriting(cp miniProgram.MomentsCopywriting) (err error) {
	err = global.GVA_DB.Delete(&cp).Error
	return err
}

func (s *MomentsService) UpdateCopywriting(cp miniProgram.MomentsCopywriting) (err error) {
	err = global.GVA_DB.Save(&cp).Error
	return err
}

func (s *MomentsService) GetCopywritingList(info request.PageInfo, categoryId uint) (list interface{}, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	db := global.GVA_DB.Model(&miniProgram.MomentsCopywriting{})
	if categoryId > 0 {
		db = db.Where("category_id = ?", categoryId)
	}
	var cps []miniProgram.MomentsCopywriting
	err = db.Count(&total).Error
	if err != nil {
		return
	}
	err = db.Limit(limit).Offset(offset).Order("sort desc").Find(&cps).Error
	return cps, total, err
}

// Public API for Mini Program
type MomentsPublicResponse struct {
	Category miniProgram.MomentsCategory   `json:"category"`
	Items    []miniProgram.MomentsCopywriting `json:"items"`
}

// IncrCount 原子递增阅读数或下载数。type: view | download
func (s *MomentsService) IncrCount(id uint, countType string) error {
	column := ""
	switch countType {
	case "view":
		column = "view_count"
	case "download":
		column = "download_count"
	default:
		return gorm.ErrInvalidField
	}
	return global.GVA_DB.Model(&miniProgram.MomentsCopywriting{}).
		Where("id = ?", id).
		UpdateColumn(column, gorm.Expr(column+" + 1")).Error
}

func (s *MomentsService) GetPublicMomentsList() (res []MomentsPublicResponse, err error) {
	// 初始化res为空切片，确保即使没有数据也返回空数组而不是nil
	res = []MomentsPublicResponse{}

	var categories []miniProgram.MomentsCategory
	err = global.GVA_DB.Where("is_hidden = ?", false).Order("sort desc").Find(&categories).Error
	if err != nil {
		return res, err
	}

	for _, cat := range categories {
		var items []miniProgram.MomentsCopywriting
		err = global.GVA_DB.Where("category_id = ? AND is_hidden = ?", cat.ID, false).Order("sort desc").Find(&items).Error
		if err != nil {
			return res, err
		}
		res = append(res, MomentsPublicResponse{
			Category: cat,
			Items:    items,
		})
	}
	return res, nil
}

// escapeLike 转义 LIKE 通配符，避免用户输入 % 或 _ 造成全表通配
func escapeLike(keyword string) string {
	replacer := strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_")
	return replacer.Replace(keyword)
}

// synonymGroups 同义词组：用户搜索词命中组内任一词时，扩展为整组 OR 匹配。
// 用于跨同义表达搜索（搜「老爸生日」也能出「爸爸生日」的文案）。
// 组内必须是可互换的近义表达，上位词（如「孩子」）不要与具体称谓混入同组。
var synonymGroups = [][]string{
	// 称谓
	{"爸爸", "老爸", "老爹", "爹地", "爹", "父亲", "爸比", "老爷子"},
	{"妈妈", "老妈", "老娘", "妈咪", "娘亲", "母亲"},
	{"爷爷", "祖父"},
	{"奶奶", "祖母"},
	{"外公", "姥爷"},
	{"外婆", "姥姥"},
	{"老公", "丈夫", "爱人"},
	{"老婆", "妻子", "太太", "媳妇"},
	{"男朋友", "男友", "男票"},
	{"女朋友", "女友", "女票"},
	{"闺蜜", "好姐妹", "姐妹"},
	{"兄弟", "哥们", "好兄弟"},
	{"老师", "师父", "师傅"},
	{"老板", "领导", "上司"},
	{"宝宝", "宝贝", "小宝宝"},
	{"儿子", "孩子", "娃"},
	{"女儿", "闺女"},
	// 场景
	{"生日", "生辰"},
	{"新年", "春节", "过年"},
	{"圣诞", "圣诞节"},
	{"中秋", "中秋节"},
	{"早安", "早上好", "早呀"},
}

type kwTerm struct {
	word  string
	group []string
}

// synonymTerms 展开后的词表，按词长降序，贪心最长匹配
var synonymTerms []kwTerm

func init() {
	seen := make(map[string][]string)
	for _, g := range synonymGroups {
		for _, w := range g {
			seen[w] = g
		}
	}
	for w, g := range seen {
		synonymTerms = append(synonymTerms, kwTerm{word: w, group: g})
	}
	sort.Slice(synonymTerms, func(i, j int) bool {
		return len(synonymTerms[i].word) > len(synonymTerms[j].word)
	})
}

type kwSegment struct {
	words []string // 该段参与 OR 匹配的词：同义词组，或单段原文
}

// segmentKeyword 把关键词切段：命中同义词的部分成组段（整组词），
// 其余连续字符累积为普通段（按原文 LIKE）。段与段之间 AND。
// 例：「老爸生日」→ [{老爸,爸爸,父亲,爹,老爷子,...}, {生日}]
func segmentKeyword(kw string) []kwSegment {
	var segs []kwSegment
	var buf []rune
	rs := []rune(kw)
	for i := 0; i < len(rs); {
		matched := false
		for _, t := range synonymTerms {
			wr := []rune(t.word)
			if i+len(wr) <= len(rs) && string(rs[i:i+len(wr)]) == t.word {
				if len(buf) > 0 {
					segs = append(segs, kwSegment{words: []string{string(buf)}})
					buf = buf[:0]
				}
				segs = append(segs, kwSegment{words: t.group})
				i += len(wr)
				matched = true
				break
			}
		}
		if !matched {
			buf = append(buf, rs[i])
			i++
		}
	}
	if len(buf) > 0 {
		segs = append(segs, kwSegment{words: []string{string(buf)}})
	}
	return segs
}

// buildSearchSegments 把关键词切成段，返回每段参与 OR 匹配的词列表（同义词组或单段原文）。
// 段与段之间 AND。
func buildSearchSegments(keyword string) [][]string {
	segs := segmentKeyword(keyword)
	out := make([][]string, 0, len(segs))
	for _, sg := range segs {
		out = append(out, sg.words)
	}
	return out
}

// searchBySegments 按分段条件搜索可见文案，按分类分组，只返回有命中的分类。
// 每段的匹配范围 = 文案正文 OR 搜索标签(tags) OR 所属分类名：
// tags 由图片内容识别生成，正文没写到的词（如图里的「生日快乐」字样）靠 tags 命中；
// 分类名参与匹配：「老爸生日」的「生日」段可由生日分类名命中。
// 段间 AND，段内词 OR。
func (s *MomentsService) searchBySegments(segs [][]string) ([]MomentsPublicResponse, error) {
	res := []MomentsPublicResponse{}
	var categories []miniProgram.MomentsCategory
	if err := global.GVA_DB.Where("is_hidden = ?", false).Order("sort desc").Find(&categories).Error; err != nil {
		return res, err
	}
	for _, cat := range categories {
		var conds []string
		args := []interface{}{cat.ID, false}
		for _, words := range segs {
			ors := make([]string, 0, len(words)*3)
			for _, w := range words {
				like := "%" + escapeLike(w) + "%"
				ors = append(ors, "text LIKE ?")
				args = append(args, like)
				ors = append(ors, "tags LIKE ?")
				args = append(args, like)
			}
			// 分类名命中也算该段命中
			for _, w := range words {
				ors = append(ors, "? LIKE ?")
				args = append(args, cat.Name, "%"+escapeLike(w)+"%")
			}
			conds = append(conds, "("+strings.Join(ors, " OR ")+")")
		}
		var items []miniProgram.MomentsCopywriting
		cond := strings.Join(conds, " AND ")
		if err := global.GVA_DB.
			Where("category_id = ? AND is_hidden = ? AND "+cond, args...).
			Order("sort desc").Find(&items).Error; err != nil {
			return res, err
		}
		if len(items) > 0 {
			res = append(res, MomentsPublicResponse{
				Category: cat,
				Items:    items,
			})
		}
	}
	return res, nil
}

// SearchPublicMoments 按关键词搜索可见文案，同义词自动扩展 + 分类名参与匹配：
// 「老爸生日」→ (正文含 老爸|爸爸|父亲|... 或 分类名含) AND (正文含 生日|生辰 或 分类名含)。
// 扩展查询无结果时回退原始整词匹配兜底。
func (s *MomentsService) SearchPublicMoments(keyword string) (res []MomentsPublicResponse, err error) {
	res = []MomentsPublicResponse{}
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return res, nil
	}

	res, err = s.searchBySegments(buildSearchSegments(keyword))
	if err != nil {
		return res, err
	}
	if len(res) == 0 {
		// 同义扩展没命中，回退为原始整词匹配，保证能兜底
		res, err = s.searchBySegments([][]string{{keyword}})
	}
	return res, err
}
