package logic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/askxuan/ai-service/internal/agent"
	"github.com/askxuan/ai-service/internal/reportdoc"
)

// Only derive detail from the already authorized calculation and its validated
// arguments. No additional tool names or data sources come from the model.
type computedChart struct {
	tool       string
	args, data map[string]any
}

// TaiBu returns palaces in reading order, not branch order. Match its
// computeSanFangSiZheng offsets against the natal index, never a slice position.
type palaceLinks struct {
	Opposite string    `json:"对宫"`
	Trines   [2]string `json:"三合宫"`
}

func natalPalaceLinks(chart map[string]any) (map[string]palaceLinks, error) {
	rows, _ := chart["十二宫位"].([]any)
	var positions [12]string
	if len(rows) != len(positions) {
		return nil, errors.New("紫微本命十二宫资料不完整")
	}
	for _, row := range rows {
		palace, _ := row.(map[string]any)
		index, ok := palace["宫位索引"].(float64)
		name, _ := palace["宫位"].(string)
		if !ok || index < 0 || index >= 12 || index != float64(int(index)) || name == "" || positions[int(index)] != "" {
			return nil, errors.New("紫微本命宫位索引无效或重复")
		}
		positions[int(index)] = name
	}
	links := make(map[string]palaceLinks, len(positions))
	for i, name := range positions {
		links[name] = palaceLinks{Opposite: positions[(i+6)%12], Trines: [2]string{positions[(i+4)%12], positions[(i+8)%12]}}
	}
	if len(links) != 12 {
		return nil, errors.New("紫微本命宫位名称重复")
	}
	return links, nil
}

func (m *reportMCP) details(ctx context.Context, r *Report, charts []computedChart, facts map[string]any) ([]map[string]any, error) {
	if len(charts) == 0 {
		return nil, nil
	}
	first := charts[0]
	var extra []map[string]any
	call := func(code string, args map[string]any) error {
		config, _ := json.Marshal(agent.ToolConfig{Server: "taibu", Tool: code, Enabled: true})
		payload, err := json.Marshal(args)
		if err != nil {
			return err
		}
		raw, err := m.Call(ctx, string(config), string(payload))
		if err != nil {
			return fmt.Errorf("%s: %w", code, err)
		}
		data := reportdoc.Structured(raw)
		if len(data) == 0 {
			return errors.New("empty calculation detail")
		}
		if err := verifyChartDetail(code, charts, data); err != nil {
			return err
		}
		if code == "liuyao_line" {
			query, _ := data["查询"].(map[string]any)
			if query["本卦"] != args["hexagramName"] || args["changedHexagramName"] != nil && query["变卦"] != args["changedHexagramName"] {
				return errors.New("line detail does not match original hexagram")
			}
		}
		extra = append(extra, map[string]any{"tool": code, "状态": "详查", "data": data})
		return nil
	}
	switch r.SkillCode {
	case "bazi":
		if first.tool != "bazi" {
			return nil, errors.New("missing birth chart")
		}
		if err := call("bazi_wuxing", first.args); err != nil {
			return nil, err
		}
		year := time.Now().In(time.FixedZone("CST", 8*3600)).Year()
		if ref, _ := facts["targetDate"].(string); ref != "" {
			date, err := time.Parse("2006-01-02", ref)
			if err != nil {
				return nil, err
			}
			year = date.Year()
		}
		if birth, ok := first.args["birthYear"].(float64); ok && year >= int(birth) {
			a := maps.Clone(first.args)
			a["year"] = year
			if err := call("bazi_relations", a); err != nil {
				return nil, err
			}
			a = maps.Clone(first.args)
			a["fromYear"] = year
			a["toYear"] = min(9998, year+2)
			if err := call("bazi_liunian_scan", a); err != nil {
				return nil, err
			}
		}
	case "marriage":
		if len(charts) != 2 || first.tool != "bazi" || charts[1].tool != "bazi" {
			return nil, errors.New("both natal charts required")
		}
		a, b := maps.Clone(first.args), maps.Clone(charts[1].args)
		delete(a, "detailLevel")
		delete(b, "detailLevel")
		a["name"] = "你"
		b["name"] = "对方"
		if err := call("bazi_hepan", map[string]any{"a": a, "b": b, "detailLevel": "full"}); err != nil {
			return nil, err
		}
	case "ziwei":
		if first.tool != "ziwei" {
			return nil, errors.New("missing natal chart")
		}
		palace, _ := facts["focusPalace"].(string)
		if palace == "" || palace == "auto" {
			palace = "命宫"
			for _, item := range []struct {
				words  []string
				palace string
			}{
				{[]string{"事业", "工作", "职业", "岗位", "带队", "评审"}, "官禄"},
				{[]string{"婚", "恋", "伴侣", "感情"}, "夫妻"},
				{[]string{"财帛", "财务", "收入"}, "财帛"},
				{[]string{"合作", "协作", "朋友"}, "仆役"},
				{[]string{"搬家", "房屋", "住宅"}, "田宅"},
				{[]string{"出行", "迁移", "异地"}, "迁移"},
			} {
				if strings.Contains(r.Question, item.palace) {
					palace = item.palace
					break
				}
				for _, word := range item.words {
					if strings.Contains(r.Question, word) {
						palace = item.palace
						break
					}
				}
				if palace != "命宫" {
					break
				}
			}
		}
		a := maps.Clone(first.args)
		a["palace"] = palace
		if err := call("ziwei_palace", a); err != nil {
			return nil, err
		}
	case "liuyao":
		pan, _ := first.data["卦盘"].(map[string]any)
		base, _ := pan["本卦"].(map[string]any)
		changed, _ := pan["变卦"].(map[string]any)
		name, _ := base["卦名"].(string)
		if name == "" {
			return nil, errors.New("missing original hexagram")
		}
		a := maps.Clone(first.args)
		delete(a, "numbers")
		delete(a, "changedHexagramName")
		a["method"] = "select"
		a["hexagramName"] = name
		a["role"] = "世"
		if v, _ := changed["卦名"].(string); v != "" {
			a["changedHexagramName"] = v
			a["role"] = "动"
		}
		if err := call("liuyao_line", a); err != nil {
			return nil, err
		}
	case "qimen":
		info, _ := first.data["基本信息"].(map[string]any)
		palaces, _ := first.data["九宫盘"].([]any)
		for _, v := range palaces {
			p, _ := v.(map[string]any)
			if p["八门"] == nil || p["八门"] != info["值使"] {
				continue
			}
			a := maps.Clone(first.args)
			a["palace"] = p["宫位序号"]
			if err := call("qimen_palace", a); err != nil {
				return nil, err
			}
			detail := extra[0]["data"].(map[string]any)
			stars, _ := detail["星门神"].(map[string]any)
			if duty, ok := detail["值符值使"].(map[string]any); ok && duty["值使"] != fmt.Sprint(p["八门"], " 落", p["宫位"]) {
				return nil, errors.New("值使详查与九宫落位不一致，请核查排盘")
			}
			for _, key := range []string{"八门", "九星", "八神"} {
				if p[key] != nil && stars[key] != p[key] {
					return nil, fmt.Errorf("奇门%s与主盘不一致", key)
				}
			}
			break
		}
		if len(extra) == 0 {
			return nil, errors.New("九宫缺少值使门")
		}
	case "date_select":
		if facts["dateMode"] == "range" && (facts["weekdayOnly"] == nil || facts["weekdayOnly"] == "all") {
			event, _ := facts["event"].(string)
			event = agent.AlmanacActivity(event)
			if err := call("almanac_select", map[string]any{"startDate": facts["targetDate"], "endDate": facts["endDate"], "activity": event}); err != nil {
				return nil, err
			}
		}
	}
	return extra, nil
}

// These checks compare different projections of the same underlying chart.
// Never count them as an independent engine or choose an answer by voting.
func verifyChartDetail(tool string, charts []computedChart, detail map[string]any) error {
	switch tool {
	case "bazi_wuxing":
		base, _ := charts[0].data["基本信息"].(map[string]any)
		day, _ := detail["日主"].(map[string]any)
		if base["日主"] != nil && day["天干"] != base["日主"] {
			return errors.New("日主与五行详查不一致")
		}
	case "bazi_hepan":
		pair, _ := detail["双方"].([]any)
		for i, c := range charts {
			original, _ := c.data["四柱"].([]any)
			if len(original) == 0 {
				continue
			}
			if len(pair) != 2 {
				return errors.New("合盘缺少双方资料")
			}
			person, _ := pair[i].(map[string]any)
			pillars, _ := person["四柱"].([]any)
			if len(pillars) != len(original) {
				return errors.New("合盘柱位不完整")
			}
			for j, a := range original {
				v, _ := a.(map[string]any)
				w, _ := pillars[j].(map[string]any)
				if v["干支"] != w["干支"] || v["柱"] != w["柱"] {
					return errors.New("合盘与原局四柱不一致")
				}
			}
		}
	case "ziwei_palace":
		rows, _ := charts[0].data["十二宫位"].([]any)
		if len(rows) == 0 {
			return nil
		}
		target, _ := detail["宫位概览"].(map[string]any)
		for _, row := range rows {
			palace, _ := row.(map[string]any)
			if palace["宫位索引"] == target["宫位索引"] && palace["干支"] == target["干支"] && palace["宫位"] == target["宫位"] {
				return nil
			}
		}
		return errors.New("紫微详查与原盘宫位不一致")
	}
	return nil
}
