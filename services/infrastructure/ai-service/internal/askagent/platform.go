package askagent

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/askxuan/ai-service/internal/platformcatalog"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"golang.org/x/text/unicode/norm"
)

const PlatformToolName = platformcatalog.LookupToolName
const platformCallLimit = 3
const platformCardLimit = 5

type platformTool struct {
	lookup      platformcatalog.LookupFunc
	hooks       Hooks
	scopes      []string
	kinds       []string
	description string
	now         time.Time
	mu          sync.Mutex
	calls       int
	items       []platformcatalog.Candidate
}

func hasPlatformWords(text string, words ...string) bool {
	return slices.ContainsFunc(words, func(word string) bool { return strings.Contains(text, word) })
}

func currentPlatformScope(question string) string {
	question = strings.ToLower(norm.NFKC.String(question))
	parts := strings.FieldsFunc(question, func(r rune) bool { return strings.ContainsRune(",。;!?\n、", r) })
	return strings.TrimSpace(strings.Join(slices.DeleteFunc(parts, func(part string) bool {
		return hasPlatformWords(part, "出生", "生辰", "身份证", "身份證", "手机号", "手機號", "电话", "電話", "住址", "详细地址", "詳細地址", "我叫", "姓名是", "我的姓名", "我的名字", "邮箱", "郵箱", "birth", "my name", "phone", "address", "email")
	}), " "))
}

func platformTurn(input Input, hooks Hooks, now time.Time) *platformTool {
	if input.PlatformLookup == nil {
		return nil
	}
	current := currentPlatformScope(input.Question)
	if current == "" || hasPlatformWords(current, "别推荐", "別推薦", "不要推荐", "不要推薦", "不用推荐", "不用推薦", "do not recommend", "don't recommend") {
		return nil
	}
	kinds := platformKinds(current)
	if len(kinds) == 0 && hasPlatformWords(current, "是什么意思", "是什麼意思", "有什么含义", "有什麼含義", "象征什么", "象徵什麼", "如何理解", "怎么解释", "怎麼解釋", "what does", "history of") {
		return nil
	}
	_, mentionsPeriod := requestedPlatformPeriod(current)
	followUp := utf8.RuneCountInString(current) <= 36 && (hasPlatformWords(current, "就选", "选这个", "换成", "換成", "换一个", "換一個", "再来", "再來", "还有", "還有", "有没有", "哪家", "哪个", "哪個", "预算", "預算", "周六", "週六", "周日", "週日", "周末", "週末", "星期", "明天", "后天", "後天", "腕围", "腕圍", "what about", "instead", "tomorrow", "saturday", "sunday") || platformWeekday.MatchString(current) || platformDate.MatchString(current) ||
		mentionsPeriod || platformMoney.MatchString(current) || platformWrist.MatchString(current) || strings.HasSuffix(current, "市") || strings.HasSuffix(current, "省"))
	if len(kinds) == 0 && !followUp {
		return nil
	}
	scopes := []string{current}
	for i := len(input.PlatformHistory) - 1; i >= max(0, len(input.PlatformHistory)-3); i-- {
		previous := currentPlatformScope(input.PlatformHistory[i])
		if previous == "" {
			continue
		}
		before := platformKinds(previous)
		if len(before) == 0 || slices.ContainsFunc(before, func(kind string) bool {
			return slices.Contains(kinds, kind) || (kind == "temple" && slices.Contains(kinds, "temple_service"))
		}) {
			scopes = append(scopes, previous)
			continue
		}
		if len(kinds) == 0 {
			kinds = before
			scopes = append(scopes, previous)
		}
		break
	}
	if len(kinds) == 0 {
		return nil
	}
	available := platformcatalog.EnabledCapabilities(input.PlatformCapabilities)
	var description strings.Builder
	description.WriteString("按用户明确要求读取问玄平台目录。一次一个类别，最多三次。只返回可查看的候选，不能预约或购买。")
	enabled := make([]string, 0, len(kinds))
	for _, kind := range kinds {
		i := slices.IndexFunc(available, func(capability platformcatalog.Capability) bool { return capability.Code == kind })
		if i < 0 {
			continue
		}
		enabled = append(enabled, kind)
		capability := available[i]
		description.WriteString("\n" + kind + "（" + capability.Name + "）：" + capability.Description + "例：" + capability.Example)
		if p := slices.IndexFunc(input.PlatformCapabilities, func(policy platformcatalog.CapabilityPolicy) bool { return policy.Code == kind }); p >= 0 && input.PlatformCapabilities[p].Guidance != "" {
			description.WriteString(" 使用指引：" + input.PlatformCapabilities[p].Guidance)
		}
	}
	if len(enabled) == 0 {
		return nil
	}
	return &platformTool{lookup: input.PlatformLookup, hooks: hooks, scopes: scopes, kinds: enabled, description: description.String(), now: now.In(time.FixedZone("CST", 8*3600))}
}

func platformKinds(scope string) []string {
	making := hasPlatformWords(scope, "搭配", "设计", "設計", "想做", "帮我做", "幫我做", "给我做", "給我做", "做一串", "做一条", "做一條", "串一个", "串一個", "自制", "自製", "design", "make a") &&
		hasPlatformWords(scope, "手串", "手链", "手鏈", "佛珠", "珠子", "串珠", "一串", "bracelet", "beads")
	askingAvailability := strings.Contains(scope, "有") && (strings.HasSuffix(scope, "吗") || strings.HasSuffix(scope, "嗎"))
	if (!making && !askingAvailability && !hasPlatformWords(scope, "推荐", "推薦", "哪里", "哪裡", "哪儿", "哪些", "哪个", "哪個", "哪位", "找", "附近", "周边", "周邊", "有没有", "有沒有", "预约", "預約", "下单", "下單", "想买", "想買", "想去", "预算", "預算", "试戴", "試戴", "帮我做", "幫我做", "想做", "给我做", "給我做", "生成", "挑", "看看", "能不能", "可以吗", "可以嗎", "recommend", "find", "book", "buy", "design", "available", "where")) ||
		hasPlatformWords(scope, "别推荐", "別推薦", "不要推荐", "不要推薦", "不用推荐", "不用推薦", "do not recommend", "don't recommend") {
		return nil
	}
	var kinds []string
	if hasPlatformWords(scope, "寺", "庙", "廟", "道观", "道觀", "白云观", "白雲觀", "雍和宫", "雍和宮", "temple") {
		kinds = append(kinds, "temple")
	}
	if hasPlatformWords(scope, "祈福", "预约", "預約", "场次", "場次", "时段", "時段", "上香", "供灯", "供燈", "法事", "法会", "法會", "寺院服务", "寺院服務", "appointment", "ceremony", "service slot") &&
		(!hasPlatformWords(scope, "师傅", "師傅", "师父", "師父", "大师", "大師", "master") || slices.Contains(kinds, "temple")) {
		kinds = append(kinds, "temple_service")
	}
	if hasPlatformWords(scope, "师傅", "師傅", "师父", "師父", "大师", "大師", "法师", "法師", "咨询师", "諮詢師", "master", "consultant") {
		kinds = append(kinds, "master")
	}
	if making {
		kinds = append(kinds, "diy_editor", "diy_design")
	} else if hasPlatformWords(scope, "diy", "手串设计", "手串設計", "定制", "訂製", "定製", "串珠", "搭配方案", "设计方案", "設計方案") {
		kinds = append(kinds, "diy_design", "diy_editor")
	}
	purchase := hasPlatformWords(scope, "想买", "想買", "购买", "購買", "想购买", "想購買", "买一", "買一", "现成", "現成", "下单", "下單", "buy", "purchase", "ready-made")
	if (!making || purchase) && hasPlatformWords(scope, "商品", "商城", "文创", "文創", "手串", "手链", "手鏈", "佛珠", "配饰", "配飾", "香炉", "香爐", "香具", "香品", "水晶", "product", "shop", "bracelet", "gift") {
		kinds = append(kinds, "product")
	}
	if hasPlatformWords(scope, "报告", "報告", "专题", "專題", "report") {
		kinds = append(kinds, "topic")
	}
	return kinds
}

func (t *platformTool) Info(context.Context) (*schema.ToolInfo, error) {
	description := t.description + "\n价格上限、预约时间、尺寸与风格由平台从已确认的要求提取。"
	params := map[string]*schema.ParameterInfo{
		"kind":    {Type: schema.String, Required: true, Enum: t.kinds},
		"keyword": {Type: schema.String, Desc: "简短照录用户明确指定的公开类别或名称。只说找这一类时留空。不要写完整问题、私人姓名或出生信息。"},
	}
	if slices.Contains(t.kinds, "diy_editor") {
		params["keyword"].Desc += "搭配方案只填指定材料（如黑曜石）。"
		description += "\n用户要求自己做或搭配时，优先查询可编辑的手串方案。"
	}
	if slices.Contains(t.kinds, "temple") || slices.Contains(t.kinds, "temple_service") || slices.Contains(t.kinds, "master") {
		params["region"] = &schema.ParameterInfo{Type: schema.String, Desc: "用户明确选定的城市或省份。不要发送街道、详细地址或经纬度。"}
	}
	if slices.Contains(t.kinds, "temple_service") {
		params["templeId"] = &schema.ParameterInfo{Type: schema.String, Desc: "仅当用户明确输入公开寺院编号时使用。"}
		params["templeName"] = &schema.ParameterInfo{Type: schema.String, Desc: "简短照录用户明确指定的寺院名称；这时用 keyword 填指定服务名称。"}
		params["serviceCode"] = &schema.ParameterInfo{Type: schema.String, Desc: "仅当用户明确输入公开服务编号时使用。"}
	}
	if slices.Contains(t.kinds, "product") {
		description += "\n标为体验商品时说明页面提供模拟体验。"
	}
	return &schema.ToolInfo{
		Name:        PlatformToolName,
		Desc:        description,
		ParamsOneOf: schema.NewParamsOneOfByParams(params),
	}, nil
}

var platformTerm = regexp.MustCompile(`^[\p{L}][\p{L} \-·]{0,23}$`)
var platformCode = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)
var platformDate = regexp.MustCompile(`([0-9]{4})[-/年]([0-9]{1,2})[-/月]([0-9]{1,2})日?|([0-9]{1,2})(?:/|月)([0-9]{1,2})日?`)
var platformWeekday = regexp.MustCompile(`(下周|下週|下星期|本周|本週|这周|這週|周|週|星期|礼拜|禮拜)([一二三四五六日天])`)
var platformMoney = regexp.MustCompile(`([0-9]{1,6}(?:\.[0-9]{1,2})?)\s*(?:元|块|塊|cny|rmb|yuan)\s*(?:以内|以內|以下|之内|之內|之下)|(?:预算|預算|不超过|不超過|上限|under\b|budget\b|¥)\s*[¥:]?\s*(?:[0-9]{1,6}(?:\.[0-9]{1,2})?\s*[-~到至]\s*)?([0-9]{1,6}(?:\.[0-9]{1,2})?)|^([0-9]{1,6}(?:\.[0-9]{1,2})?)\s*(?:元|块|塊|cny|rmb|yuan)$`)
var platformWrist = regexp.MustCompile(`(?:手腕|腕围|腕圍|手围|手圍|wrist)\s*(?:是|约|約|为|為|[:：])?\s*([0-9]{2,3}(?:\.[0-9])?)\s*(厘米|公分|cm|毫米|mm)|^([0-9]{2,3}(?:\.[0-9])?)\s*(厘米|公分|cm|毫米|mm)$`)

func approvedPlatformKeyword(kind, value string, scopes []string) bool {
	if !platformTerm.MatchString(value) || len(platformKinds(value)) > 0 || hasPlatformWords(value, "帮我", "幫我", "推荐", "推薦", "请问", "請問", " my ", " for me", "附近", "住在") {
		return false
	}
	if slices.ContainsFunc(scopes, func(scope string) bool {
		return hasPlatformWords(scope, "查找“"+value+"”", "推荐“"+value+"”", "推薦“"+value+"”", "名字叫"+value, "产品叫"+value, "產品叫"+value, `find "`+value+`"`)
	}) {
		return true
	}
	switch kind {
	case "temple", "temple_service":
		return hasPlatformWords(value, "寺", "庙", "廟", "庵", "观", "觀", "宫", "宮", "祈福", "上香", "供灯", "供燈", "法会", "法會", "安太岁", "temple", "ceremony")
	case "master", "topic":
		return hasPlatformWords(value, "师傅", "師傅", "师父", "師父", "大师", "大師", "法师", "法師", "八字", "紫微", "风水", "風水", "占星", "六爻", "面相", "手相", "姓名", "解梦", "解夢", "选日", "擇日", "专题", "專題", "report", "master", "astrology")
	default:
		return hasPlatformWords(value, "手串", "手链", "手鏈", "佛珠", "香", "佛像", "菩提", "水晶", "黑曜石", "虎眼石", "青金石", "玛瑙", "瑪瑙", "檀木", "和田玉", "翡翠", "珍珠", "文创", "文創", "挂件", "掛件", "摆件", "擺件", "配饰", "配飾", "串珠", "珠子", "礼物", "禮物", "bracelet", "bead", "incense", "gift")
	}
}

func requestedPlatformDate(scope string, now time.Time) (time.Time, bool) {
	if matches := platformDate.FindAllStringSubmatch(scope, 2); len(matches) > 0 {
		if len(matches) != 1 {
			return time.Time{}, true
		}
		match := matches[0]
		year, _ := strconv.Atoi(match[1])
		if year == 0 {
			year = now.Year()
		}
		month, _ := strconv.Atoi(match[2] + match[4])
		day, _ := strconv.Atoi(match[3] + match[5])
		date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, now.Location())
		if int(date.Month()) == month && date.Day() == day {
			return date, true
		}
		return time.Time{}, true
	}
	if matches := platformWeekday.FindAllStringSubmatch(scope, 2); len(matches) > 0 {
		if len(matches) != 1 {
			return time.Time{}, true
		}
		weekdays := []string{"日", "一", "二", "三", "四", "五", "六", "天"}
		weekday := slices.Index(weekdays, matches[0][2]) % 7
		if strings.HasPrefix(matches[0][1], "下") {
			return now.AddDate(0, 0, 7-(int(now.Weekday())+6)%7+(weekday+6)%7), true
		}
		return now.AddDate(0, 0, (weekday-int(now.Weekday())+7)%7), true
	}
	for i, words := range [][]string{{"今天", "今日", "today"}, {"明天", "明日", "tomorrow"}, {"后天", "後天"}} {
		if hasPlatformWords(scope, words...) {
			return now.AddDate(0, 0, i), true
		}
	}
	return time.Time{}, hasPlatformWords(scope, "周末", "週末", "下周", "下週", "下月", "星期", "weekend", "next week")
}

func requestedPlatformPeriod(scope string) (string, bool) {
	// Later words win within the same user message, such as “不约上午，改到下午”.
	result, last := "", -1
	for label, words := range map[string][]string{
		"am": {"上午", "早上", "morning"}, "pm": {"下午", "afternoon"}, "evening": {"晚上", "晚间", "晚間", "evening"},
	} {
		for _, word := range words {
			if at := strings.LastIndex(scope, word); at > last {
				result, last = label, at
				before := strings.TrimSpace(scope[:at])
				after := strings.TrimSpace(scope[at+len(word):])
				if slices.ContainsFunc([]string{"不要", "不约", "不約", "别约", "別約", "排除", "not"}, func(term string) bool { return strings.HasSuffix(before, term) }) ||
					slices.ContainsFunc([]string{"不行", "不方便", "没空", "沒空", "不可以", "won't work"}, func(term string) bool { return strings.HasPrefix(after, term) }) {
					result = ""
				}
			}
		}
	}
	return result, last >= 0
}

func (t *platformTool) InvokableRun(ctx context.Context, raw string, _ ...tool.Option) (string, error) {
	var request *struct {
		Kind        string `json:"kind"`
		Keyword     string `json:"keyword"`
		Region      string `json:"region"`
		TempleID    string `json:"templeId"`
		TempleName  string `json:"templeName"`
		ServiceCode string `json:"serviceCode"`
	}
	const invalid = `{"status":"invalid_constraints","items":[],"message":"仅可使用用户本轮明确提出的简短公开检索条件。缺少信息请先询问。"}`
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.DisallowUnknownFields()
	if len(raw) > 1024 || decoder.Decode(&request) != nil || request == nil || decoder.Decode(new(any)) != io.EOF || !slices.Contains(t.kinds, request.Kind) {
		return invalid, nil
	}
	q := platformcatalog.Constraints{Kind: request.Kind}
	genericKeyword := map[string][]string{
		"temple":         {"寺庙", "寺廟", "寺院", "temple"},
		"temple_service": {"寺院服务", "寺院服務", "场次", "場次", "时段", "時段", "service slot"},
		"master":         {"师傅", "師傅", "大师", "大師", "master"},
		"product":        {"商品", "在售商品", "商城", "product", "products"},
		"diy_editor":     {"diy", "手串", "手链", "手鏈", "串珠", "珠子", "bracelet", "beads"},
		"diy_design":     {"diy", "公开作品", "公開作品"},
		"topic":          {"专题", "專題", "报告", "報告", "report"},
	}
	for spec, value := range map[string]string{"keyword": request.Keyword, "region": request.Region, "templeId": request.TempleID, "templeName": request.TempleName, "serviceCode": request.ServiceCode} {
		value = strings.TrimSpace(norm.NFKC.String(value))
		if value == "" {
			continue
		}
		lower := strings.ToLower(value)
		if !slices.ContainsFunc(t.scopes, func(scope string) bool { return strings.Contains(scope, lower) }) {
			return invalid, nil
		}
		switch spec {
		case "keyword":
			if slices.Contains(genericKeyword[q.Kind], lower) {
				continue
			}
			if !approvedPlatformKeyword(q.Kind, lower, t.scopes) {
				return invalid, nil
			}
			q.Keyword = value
		case "region":
			if !slices.Contains([]string{"temple", "temple_service", "master"}, q.Kind) || !platformTerm.MatchString(lower) || utf8.RuneCountInString(value) > 12 ||
				hasPlatformWords(lower, "街", "小区", "小區", "门牌", "門牌", "道路", "楼栋", "樓棟", "latitude", "longitude", "road", "street") || strings.HasSuffix(lower, "路") || strings.HasSuffix(lower, "号") || strings.HasSuffix(lower, "號") {
				return invalid, nil
			}
			q.Region = value
		case "templeName":
			if q.Kind != "temple_service" || !approvedPlatformKeyword("temple", lower, t.scopes) {
				return invalid, nil
			}
			q.TempleName = value
		case "templeId", "serviceCode":
			if q.Kind != "temple_service" || !platformCode.MatchString(lower) {
				return invalid, nil
			}
			if spec == "templeId" {
				q.TempleID = strings.ToUpper(value)
			} else {
				q.ServiceCode = strings.ToUpper(value)
			}
		}
	}
	if slices.Contains([]string{"temple", "temple_service", "master"}, q.Kind) && q.Region == "" && q.TempleID == "" && q.TempleName == "" && hasPlatformWords(t.scopes[0], "附近", "周边", "周邊", "near me", "nearby") {
		return `{"status":"needs_region","items":[],"message":"请问用户想在哪个城市查看。"}`, nil
	}
	if q.Kind == "temple_service" {
		for _, scope := range t.scopes {
			if q.Period == "" {
				period, mentioned := requestedPlatformPeriod(scope)
				if mentioned && period == "" {
					return `{"status":"needs_period","items":[],"message":"请先确认方便预约的时段。"}`, nil
				}
				q.Period = period
			}
			if q.Date != "" && q.Period != "" {
				break
			}
			if q.Date != "" {
				continue
			}
			date, mentioned := requestedPlatformDate(scope, t.now)
			if mentioned {
				if date.IsZero() {
					return `{"status":"needs_date","items":[],"message":"请用户选择具体预约日期后再查时段。"}`, nil
				}
				q.Date = date.Format(time.DateOnly)
			}
		}
		if q.Date == "" && q.Period != "" {
			return `{"status":"needs_date","items":[],"message":"请用户选择具体预约日期后再查所需时段。"}`, nil
		}
	}
	if q.Kind != "temple" {
		for _, scope := range t.scopes {
			if m := platformMoney.FindStringSubmatch(strings.TrimSpace(scope)); m != nil {
				value, _ := strconv.ParseFloat(m[1]+m[2]+m[3], 64)
				if value <= 0 {
					return `{"status":"needs_budget","items":[],"message":"暂时无法验证零预算下的选择，可向用户确认是否只需浏览免费内容。"}`, nil
				}
				q.BudgetCents = int(value*100 + 0.5)
				break
			}
		}
	}
	if q.Kind == "diy_editor" {
		for _, scope := range t.scopes {
			if m := platformWrist.FindStringSubmatch(strings.TrimSpace(scope)); m != nil {
				value, _ := strconv.ParseFloat(m[1]+m[3], 64)
				if slices.Contains([]string{"厘米", "公分", "cm"}, m[2]+m[4]) {
					value *= 10
				}
				millimeters := int(math.Round(value))
				if millimeters < 140 || millimeters > 200 || math.Abs(value-float64(millimeters)) > 1e-8 {
					return `{"status":"needs_wrist_size","items":[],"message":"请确认 14 至 20 厘米的实际腕围。"}`, nil
				}
				q.WristSizeMM = millimeters
				break
			}
		}
		for _, scope := range t.scopes {
			lastStyle := -1
			for _, style := range []struct{ key, simplified, traditional string }{
				{"dark", "深色", "深色"}, {"light", "浅色", "淺色"}, {"warm", "暖色", "暖色"}, {"cool", "冷色", "冷色"},
			} {
				at := max(strings.LastIndex(scope, style.simplified), strings.LastIndex(scope, style.traditional))
				if at > lastStyle {
					lastStyle, q.Style = at, style.key
					before := strings.TrimSpace(scope[:at])
					if slices.ContainsFunc([]string{"不要", "不想要", "排除", "避开", "避開"}, func(word string) bool { return strings.HasSuffix(before, word) }) {
						q.Style = ""
					}
				}
			}
			if lastStyle >= 0 {
				break
			}
		}
	}
	t.mu.Lock()
	if t.calls >= platformCallLimit {
		t.mu.Unlock()
		return `{"status":"limit","items":[],"message":"本轮目录查询已达上限。"}`, nil
	}
	t.calls++
	t.mu.Unlock()

	// Only the resolved category, date and period are safe to keep. Search terms,
	// location, profile details, identifiers and catalog rows never enter the trace.
	var answer string
	call := func() (string, error) {
		result, err := t.lookup(ctx, q)
		if err != nil || (result.Status != platformcatalog.Ready && result.Status != platformcatalog.Degraded) {
			result = platformcatalog.Result{Status: platformcatalog.Unavailable}
		}
		var count int
		answer, count = t.catalogResponse(q.Kind, result)
		brief, _ := json.Marshal(map[string]any{"status": result.Status, "count": count})
		return string(brief), nil
	}
	if t.hooks.Call != nil {
		criteria, _ := json.Marshal(platformcatalog.Constraints{Kind: q.Kind, Date: q.Date, Period: q.Period})
		if _, err := t.hooks.Call(ctx, "local", PlatformToolName, string(criteria), call); err != nil {
			return "", err
		}
	} else {
		_, _ = call()
	}
	return answer, nil
}

// Count only the validated items actually returned to the model for this call.
func (t *platformTool) catalogResponse(kind string, result platformcatalog.Result) (string, int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	diy := kind == "diy_editor" || kind == "diy_design"
	t.items = slices.DeleteFunc(t.items, func(old platformcatalog.Candidate) bool { return old.Kind == kind || (diy && old.Kind == "diy") })
	if result.Status == platformcatalog.Unavailable {
		return `{"status":"unavailable","items":[],"message":"平台目录暂不可用，无法确认现有选择。"}`, 0
	}
	// The model receives public card summaries; the server keeps the verified activation payload.
	summaries := make([]map[string]string, 0, 2)
	for _, item := range result.Items {
		if len(t.items) == platformCardLimit || len(summaries) == 2 {
			break
		}
		matchesKind := item.Kind == kind || (diy && item.Kind == "diy" && item.ID == "diy")
		if !matchesKind || item.ID == "" || item.Title == "" || slices.ContainsFunc(t.items, func(old platformcatalog.Candidate) bool { return old.Kind == item.Kind && old.ID == item.ID }) {
			continue
		}
		t.items = append(t.items, item)
		summaries = append(summaries, map[string]string{"kind": item.Kind, "title": item.Title, "detail": item.Detail})
	}
	out, _ := json.Marshal(map[string]any{"status": result.Status, "items": summaries})
	return string(out), len(summaries)
}
