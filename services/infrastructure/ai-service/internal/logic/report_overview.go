package logic

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/askxuan/ai-service/internal/reportdoc"
)

// Older H5 and iOS builds filled in an optional question. Only recognize an
// exact template for this report's actual title, not a user's similar question.
func personalQuestion(title, question string) string {
	q := strings.TrimSpace(question)
	switch strings.TrimSuffix(strings.TrimSuffix(q, "。"), ".") {
	case "请围绕" + title + "生成一份完整专题报告，梳理主要依据与可行建议",
		"请根据已确认资料生成" + title + "专题报告，区分计算依据与文化解释，给出行动建议":
		return ""
	}
	return q
}

var overviewFocus = map[string]string{
	"bazi":        "四柱各讲一段，先写干支与日主关系，再说四柱之间如何相互支撑或牵制。合看月令、藏干、通根、透干和五行流通，解释旺衰判断的依据与反例。没有充足条件不硬定格局、喜用。分别展开做事方式、事业学习、资源管理、人际与关系。区分原局、大运、各个实际返回的流年，比较相邻阶段变化与不变之处。",
	"ziwei":       "从命宫、身宫、五行局和全盘主线讲起。十二宫必须各有独立解读。逐宫说明本宫主题、真实星曜组合或空宫、日常可观察的表现。每一宫至少解释一组对宫或三合的相互作用。逐项按“本命逐宫关系”中当前宫对应的一行读取，仆役即交友。不按列表顺序推算，重点宫详查中的对宫和三合只属于该重点宫。逐颗核对星名、所在宫及四化方向，文昌与文曲分开写，不能合称昌曲自化。命宫、官禄、财帛、夫妻及所选重点宫加深一层，解释四化及宫际联动。综合命财官迁与人际关系，再比较大限和两期实际运限。不能把他宫主星写成本宫坐守，疾厄宫只谈传统概念与日常作息。",
	"marriage":    "先分别解读你和对方的四柱、日主、月令、五行和各自结构，再对照日主互见、日支和具体跨盘干支关系。说明一处相互支持、一处潜在张力如何共同存在。分别讲沟通节奏、共同开支、个人边界、长期协作和分歧修复。例子只是假设，不替双方分配现实性格，不虚构关系阶段、旅行计划或婚期。",
	"liuyao":      "沿用本次起卦，由卦名、上下卦和整体意象进入世应与六亲。由初爻到上爻逐条说明爻位、实际动静、各自作用与关联，动爻再解释变化方向。无动爻按静卦解释。若未指定目标，分别说明各取用视角，不擅定所问事项，不重复起卦。",
	"qimen":       "先解释起局时间、节气、局式、值符和值使，再依九宫星门神、干及状态讲各自牵制。中宫只按实际寄宫资料说明，不为中宫虚设八门。比较两处反差明显的宫位，再归纳适合观察节奏和条件的线索，不虚构项目或选项。",
	"fengshui":    "按现有资料区分使用、采光、通风、动线与噪声，说明相互影响。图纸尺寸只用已校准的测算。有宅盘才逐宫说明山向运星和八宅差别，已有的年、月飞星分层对照。无坐向就用观察清单，不虚构房间位置。按成本和可逆性给出调整次序与前后对照。",
	"naming":      "逐个解释候选的连读感受、字义、取字依据和使用取舍。以随附的字典与出处表为准，核对候选归属及对比关系。用点名、介绍、听写的实际场景说明区别。只有一个名字时分析它的长处与读写成本，不凑第二个。未核定的读音、重名、商标各自说明，不编分数。",
	"date_select": "围绕已填事项，逐个解释保留的实际日期、宜忌及未列出项的不同含义，说明为什么优先、备选或暂缓。黄历与工作日、实际可用性分开。只有一天时深入解释当天的不同事项与限制，不自造备选日。",
	"fortune":     "完整解释所选日期的历法信息及宜忌之间的关系。个人版再说明日主与流日十神怎样互动，选了三日则逐日比较变化。通用版不虚构个人命盘和日程。从做事、交流、休息三个方面给出可选择的安排和晚间回顾，不编时辰和吉凶分数。",
	"tarot":       "解读实际选中的牌阵，每个牌位都讲清牌名、方向、所处位置如何改变含义，再串起牌之间的共同主题和矛盾。单牌只解释实抽的一面，给两种可自查的理解。没有提问时不假设职业或感情情境，不重新抽牌。",
	"dream":       "按发生顺序复述梦里最关键的变化。分开情节、梦中情绪、醒后感受与已知背景。挑出原述中的具体细节提出两种不同理解，说明各自依据和可能不成立的地方。若有重复梦境再比较前后变化。简短原述也不补写情节，不预言。",
	"face_palm":   "按所选面部或掌心模式说明图像可见范围。用位置、相对方向、轮廓或线条的连续性逐处比较，解释哪些细节受遮挡而无法区分，如何复拍核对。传统名词只作位置索引，绝不根据外貌推断人格、健康、身份、运势或寿命。",
}

type overviewPlan struct {
	focus    string
	sections []string
}

// Use the results of this single calculation, including filtered dates and the
// actual number of cards. No new calls, draws or fabricated alternatives.
func planOverview(code string, blocks []reportdoc.Block) overviewPlan {
	p := overviewPlan{focus: overviewFocus[code]}
	switch code {
	case "bazi":
		p.sections = []string{"年柱", "月柱", "日柱", "时柱", "五行与月令", "阶段变化"}
	case "ziwei":
		p.sections = []string{"命宫", "兄弟宫", "夫妻宫", "子女宫", "财帛宫", "疾厄宫", "迁移宫", "交友宫", "官禄宫", "田宅宫", "福德宫", "父母宫"}
	case "marriage":
		p.sections = []string{"你的命盘", "对方的命盘", "两盘互动", "沟通与边界", "共同生活"}
	case "liuyao":
		p.sections = []string{"初爻", "二爻", "三爻", "四爻", "五爻", "上爻"}
	case "qimen":
		p.sections = []string{"坎宫", "坤宫", "震宫", "巽宫", "中宫", "乾宫", "兑宫", "艮宫", "离宫"}
	case "fengshui":
		p.sections = []string{"空间观察", "调整顺序", "复查方法"}
	case "dream":
		p.sections = []string{"梦境转折", "第一种理解", "第二种理解", "醒后回看"}
	case "face_palm":
		p.sections = []string{"观察范围", "局部对照", "复拍核对"}
	case "fortune":
		p.sections = []string{"当日主线", "做事节奏", "交流与休息", "晚间回看"}
	}
	for _, b := range blocks {
		if b.Source != code {
			continue
		}
		switch {
		case code == "fengshui" && b.Kind == "ninepalaces":
			for _, item := range b.Items {
				name, _, _ := strings.Cut(item.Label, " · ")
				p.sections = append(p.sections, strings.TrimSuffix(name, "宫")+"宫")
			}
		case code == "date_select" && b.Title == "日期逐日对照":
			for _, row := range b.Rows {
				p.sections = append(p.sections, row[0])
			}
		case code == "naming" && b.Title == "名字读音与用字核验":
			for i := range b.Rows {
				p.sections = append(p.sections, fmt.Sprintf("名字%d", i+1))
			}
		case code == "tarot" && b.Kind == "cards":
			for i := range b.Items {
				p.sections = append(p.sections, fmt.Sprintf("牌位%d", i+1))
			}
		}
	}
	return p
}

func (p overviewPlan) instructions() string {
	return "\n【全专题解读】用户未提个人问题，无需提问或要求补充可选信息。保留已配置的二级目录。摘要提炼两三个最显著的特点。正文先用一段话串起整体结构和最值得注意的矛盾，再逐章深入，结尾综合看各部分怎样相互影响。不要把某一个假设的困惑或决策当成全篇主线。\n" +
		p.focus + "\n把下列小节分别放在合适的二级章节内，每个用独立的 Markdown 三级标题（### 加空格，标题照写，序号与原表顺序对应）：" + strings.Join(p.sections, "、") + "。小节下用独立自然段结合具体信息说明含义、原因、和其他部分的联系及适用边界。每段至少30个汉字，重点处多讲一层。不能用清单、表格或术语堆砌代替。缺少某项资料时解释可判范围与不能推出的内容，不造事实、不套统一话术。\n"
}

func (p overviewPlan) validate(content string) error {
	explained := map[string]bool{}
	seen := map[string]bool{}
	section := ""
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") {
			section = ""
			if title, ok := strings.CutPrefix(line, "### "); ok {
				section = strings.Trim(title, " *")
				// A short subtitle may follow the label, e.g. “命宫 · 破军坐守”.
				if i := strings.IndexAny(section, " ：:·（("); i > 0 {
					section = section[:i]
				}
				if section == "仆役宫" {
					section = "交友宫"
				}
			}
			continue
		}
		if section == "" || strings.Contains(line, "|") || strings.HasPrefix(line, ">") || strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
			continue
		}
		text := strings.ReplaceAll(line, "**", "")
		if utf8.RuneCountInString(text) >= 30 && !seen[text] {
			explained[section] = true
			seen[text] = true
		}
	}
	var missing []string
	for _, s := range p.sections {
		if !explained[s] {
			missing = append(missing, s)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("完整解读缺少独立分析：%s。请用对应的 ### 三级标题，标题下各写一段至少30字的具体解释，不能只列结果或复制其他段落", strings.Join(missing, "、"))
	}
	return nil
}
