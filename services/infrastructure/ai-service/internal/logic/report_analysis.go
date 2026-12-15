package logic

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// A staged release can keep unverified topics on their existing report flow.
func useCaseAnalysis(enabled bool, topics, code string) bool {
	if !enabled || analysisFocus[code] == "" {
		return false
	}
	for _, topic := range strings.Split(topics, ",") {
		if name := strings.TrimSpace(topic); name == code || name == "*" {
			return true
		}
	}
	return false
}

// A topic guide is not evidence and cannot supply a case-specific conclusion.
var analysisFocus = map[string]string{
	"bazi":        "先解释命局中相互制约的两股力量，例如得令与泄耗分别来自哪里，再说明它们对本次选择各意味着什么。用具体年份对照一个不变的基础条件和一个变化的条件，分开流年、大运与现实试做周期。不要把藏干个数等同旺衰。通根只用于解释命局，不能对应客户、资产、邀请资格或表达风格。专业能力和他人反馈只能在条件句中举例。",
	"ziwei":       "选出与问题最相关的本宫，沿本宫、对宫、三方的关系讲清主线。空宫注明借看对象和局限。再把命宫、身宫和问题涉及的另一宫串成一件具体的事。两期比较要说清不变的底盘、改变的运限，以及同一选择为何会有不同侧重。重点宫各写一句有判断的小结，切勿逐星抄表。仆役宫是提问者本命盘的一部分，对方资源、真实沟通习惯和行为均未知。给出待验证的问题，不能推定对方会怎样做。",
	"marriage":    "把两个人各自明确说过的话和两张盘分开。选同一件日常小事，写双方各自在意什么，一种互补如何也可能变成摩擦，冲突升级在哪一步。给出一句双方可以直接说的话、一个分歧处理约定。角色不明就按两种可能写。",
	"liuyao":      "紧扣这一次所问的一件事。由取用、世应、本卦、关键动爻到变卦说明判断怎样变化。没有动爻则说明静卦读法。解释一个容易相反理解的地方，指出选择甲或乙的现实分界。不得重起一卦。",
	"qimen":       "说明为何选值使门及所在宫。把门、星、神在这次问题中各能说明什么、彼此有何牵制讲清楚。把两个可选方案放进同一条件对照，给出由小范围尝试转入下一步的可见信号。不得替团队补写进度。",
	"fengshui":    "按用户实际使用的房间和时段追踪一条具体问题。解释环境观察与传统方位各能回答什么。已填飞星才逐层比较宅盘、流年和流月。不把朝向当位置。说清先改哪一处，为什么另一处暂缓，给出一次只改一个因素的前后对照和无效时的备选。",
	"naming":      "逐个给完整姓名作出取舍，解释原句语境、字义、姓与名连读的声调和字形。针对日常叫名或介绍自己的场景，比较最容易混淆的两个候选，说明什么偏好会改变推荐顺序。单名也写出一个实际优势和一个需试读的疑点。未查重就不能声称罕见。",
	"date_select": "先回答用户要办的具体事项。优选和备选逐日对照，宜、忌和未列三类不能混淆。同日分事项，解释为何适合一项却不能顺推另一项。若没有符合项，说明先放宽哪个条件及代价，不能另造日期。",
	"fortune":     "从用户当天的具体安排里选一个先后次序。解释当日依据与现实日程怎样共同影响这个取舍，哪种临时变化会让顺序反过来。通用版不用个人命盘。有个人周期表时把当日与前后两天放在同一任务下比较，说明不变与变化。最后只留一个晚上能回答的问题。",
	"dream":       "重建梦里发生的先后和情绪转折，抓住一个不合常理的细节。给两种确实不同的理解，各说明对应的画面、现实线索，以及本人可以据什么否定它。区分梦中感受与醒后感受。给出下次想记录的具体变化，避免逐物贴标签、预言和诊断。",
	"tarot":       "将实际牌名、正逆位、所在牌位放回问题。先说牌与牌之间的呼应或冲突，再讲两种选择分别要付出的代价。单牌则解释同一意象的两种读法。不重抽，不把牌位当事实。写一个行动后就能观察到的信号。",
	"face_palm":   "围绕用户点名的位置，说明清晰和不清晰的部分如何影响观察。用图上可定位的相邻区域比较两种可能读法，说明何处不能判别，给出能区分这两种读法的复拍方法。不要编造不可见细节，不从外貌推断个人属性、健康或命运。",
}

const analysisBrief = `写成个案解读。摘要直接给出对本题的倾向及最重要的限制。正文在首个 ## 标题前写两段自然的分析，每段至少26字，不加标题、不放表格、不重复摘要。
第一段选两条具体线索，说明两者如何互相加强或抵消，为什么这会影响用户正在做的选择。术语第一次出现时用日常话解释其在本题中的作用，讲清从资料到判断的过程。
第二段写最有力的另一种解释或备选，明确什么条件会让你改判，并给一个能分辨这两种情况的观察或小尝试。缺资料时给有区别的条件判断。没有文献时仍要分析已确认的细节和现实取舍，不虚构传统断语。
每一个 ## 章节都先用至少26字的自然段解释这部分对本题的意义，再按需附表或列清单。至少两章展开不同的一处细节，给出贴近这次提问的场景，写出做法的代价和复查方法。具体事实与假设写清边界，信息局限集中说一次。不要照搬这里的写作指令、示意词或固定标题。
落到生活场景时，先从原问题找现实依据。每条判断都要看清对象，不能由盘面推出本人能力、工作现状、他人的资源或偏好。没有自述时，写“如果出现……可以……”这样的观察方案。摘要用日常语言先说选择，术语留在正文。
本题重点：`

func validateAnalysis(content string) error {
	sections := strings.Split("\n"+strings.TrimSpace(content), "\n## ")
	seen := map[string]bool{}
	for i, section := range sections {
		title := "开篇"
		if i > 0 {
			title, section, _ = strings.Cut(section, "\n")
		}
		paragraphs := 0
		for _, line := range strings.Split(section, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "#") || strings.HasPrefix(line, ">") || strings.Contains(line, "|") || strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
				continue
			}
			if utf8.RuneCountInString(line) < 26 || seen[line] {
				continue
			}
			paragraphs++
			seen[line] = true
		}
		if i == 0 && paragraphs < 2 {
			return fmt.Errorf("在首个二级标题前分两段写出本题分析，每段至少26字。第一段解释两条具体依据如何支持判断，第二段给出可能改变判断的条件与验证办法")
		}
		if paragraphs == 0 {
			return fmt.Errorf("“%.38s”缺少独立分析，请用至少26字的自然段解释此处依据对用户问题的具体意义，图表、清单、重复段落不能代替解释", title)
		}
	}
	return nil
}

// The comparison harness highlights convention-sensitive inputs. Keep the
// calculation intact and describe the actual convention for this chart only.
func chartConvention(code string, args, chart map[string]any) string {
	if code != "bazi" && code != "qimen" {
		return ""
	}
	key := "hour"
	if code == "bazi" {
		key = "birthHour"
	}
	late := args[key] == float64(23)
	if correction, ok := chart["时间校正"].(map[string]any); ok {
		if actual, _ := correction["实际排盘时间"].(string); actual != "" {
			_, clock, _ := strings.Cut(actual, "T")
			late = strings.HasPrefix(clock, "23:")
		}
	}
	var note string
	if late {
		note = "排盘时刻在晚子时。本盘日柱按零点换日，采用子初换日的排法可能显示次日的日柱。"
	}
	if code == "qimen" && args["zhiFuJiGong"] == "ji_liuyi" {
		info, _ := chart["基本信息"].(map[string]any)
		if info["值符"] == "天禽星" || info["值符"] == "天禽" {
			note += "天禽居中，本盘采用阳遁寄艮八、阴遁寄坤二的排法。若固定寄坤二，值使可能不同。"
		}
	}
	return note
}
