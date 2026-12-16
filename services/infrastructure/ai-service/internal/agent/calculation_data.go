package agent

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Built offline by scripts/ai-calculations/build_data.py. No client input or
// third-party process is involved in loading the compiled tables.
//
//go:embed data/fengshui-v3.json
var windJSON []byte

//go:embed data/name-passages.json
var namesJSON []byte

type namePassage struct{ Name, Book, Chapter, Line string }
type flightGrid struct{ Base, Mountain, Water, House, Pattern string }

var passages []namePassage
var wind struct {
	Charts map[string]flightGrid
	Houses map[string][]string
	Cycles [][]string
}

func init() {
	if json.Unmarshal(windJSON, &wind) != nil || len(wind.Charts) != 432 || len(wind.Cycles) != 36 ||
		json.Unmarshal(namesJSON, &passages) != nil || len(passages) < 3 {
		panic("invalid embedded calculation tables")
	}
}

// Choose names only from the reviewed source pairs. The existing dictionary
// then recalculates every candidate with the actual surname, including compound surnames.
func sourcedNames(in map[string]any) ([]string, EvidenceChart, error) {
	surname := strings.TrimSpace(stringValue(in["surname"]))
	avoid := surname + stringValue(in["avoidChars"])
	prefs := stringValue(in["preferences"])
	book := map[string]string{"shijing": "诗经", "chuci": "楚辞", "lunyu": "论语"}[stringValue(in["nameSource"])]
	type candidate struct {
		entry namePassage
		score int
		order uint32
	}
	var matches []candidate
	for _, p := range passages {
		if book != "" && p.Book != book || strings.ContainsAny(p.Name, avoid) {
			continue
		}
		score := 0
		if strings.Contains(prefs, p.Book) {
			score += 10
		}
		if strings.Contains(prefs, p.Name) {
			score += 15
		}
		for _, r := range p.Name {
			if strings.ContainsRune(prefs, r) {
				score += 3
			}
		}
		first, _ := utf8.DecodeRuneInString(p.Name)
		if k, _, _ := strokes(first); k == 0 {
			continue
		}
		last, _ := utf8.DecodeLastRuneInString(p.Name)
		if k, _, _ := strokes(last); k == 0 {
			continue
		}
		h := fnv.New32a()
		_, _ = h.Write([]byte(surname + p.Name))
		matches = append(matches, candidate{p, score, h.Sum32()})
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		return matches[i].order < matches[j].order
	})
	b := EvidenceChart{Kind: "table", Title: "候选名字与出处", Columns: []string{"候选", "出处", "取字原句（简体）", "取字位置"}, Note: "位置按原句从 1 开始计数，不含姓氏。重名与商标另行核查。"}
	var names []string
	for _, m := range matches[:min(3, len(matches))] {
		p := m.entry
		name := surname + p.Name
		names = append(names, name)
		letters := []rune(p.Name)
		line := []rune(p.Line)
		positions := []string{}
		cursor := 0
		for _, letter := range letters {
			for cursor < len(line) && line[cursor] != letter {
				cursor++
			}
			if cursor == len(line) {
				return nil, b, errors.New("取字与原句不一致")
			}
			cursor++
			positions = append(positions, fmt.Sprintf("%c为第%d字", letter, cursor))
		}
		b.Rows = append(b.Rows, []string{name, "《" + p.Book + "》" + p.Chapter, p.Line, strings.Join(positions, "、")})
	}
	if len(names) == 0 {
		return nil, b, errors.New("避用条件下无可核验的候选名字，请调整选书或用字")
	}
	return names, b, nil
}

func personalName(in map[string]any) bool {
	surname := strings.TrimSpace(stringValue(in["surname"]))
	return stringValue(in["mode"]) == "create" && strings.TrimSpace(stringValue(in["name"])) == "" && utf8.RuneCountInString(surname) <= 2 && strings.IndexFunc(surname, func(r rune) bool { return !unicode.Is(unicode.Han, r) }) < 0
}

var gridNames = []string{"巽 · 东南", "离 · 南", "坤 · 西南", "震 · 东", "中宫", "兑 · 西", "艮 · 东北", "坎 · 北", "乾 · 西北"}

func enhancedSpace(in map[string]any, period int, bearing float64) ([]EvidenceChart, error) {
	if period < 1 || period > 9 || math.IsNaN(bearing) || bearing < 0 || bearing >= 360 {
		return nil, errors.New("元运或向度超出范围")
	}
	idx := int(math.Floor((bearing+7.5)/15)) % 24
	off := math.Abs(math.Mod(bearing-float64(idx)*15+540, 360) - 180)
	mode := stringValue(in["flyingMethod"])
	sub := 0
	label := "下卦"
	if mode == "substitute" {
		if off <= 3 || off >= 6 {
			return nil, errors.New("替卦须确认偏离山中线超过 3° 且小于 6°，临界向度请复测")
		}
		label = "替卦"
		sub = 1
	} else if off >= 4.5 {
		return nil, errors.New("偏离山中线达到 4.5°，请核对实测向度和排法")
	}
	facing := mountainNames[idx]
	chart := wind.Charts[fmt.Sprintf("%d%s%d", period, facing, sub)]
	primary := EvidenceChart{Kind: "ninepalaces", Title: fmt.Sprintf("玄空%s · %d 运 · %s山%s向", label, period, mountainNames[(idx+12)%24], facing), Note: fmt.Sprintf("向度 %g°，偏离中线 %.2f°。南上北下，山星在前、向星在后。", bearing, off) + chart.Pattern}
	year, month := 0, 0
	if s := stringValue(in["flightYear"]); s != "" {
		year, _ = strconv.Atoi(s)
		if year < 1900 || year > 2100 {
			return nil, errors.New("流年请输入立春后的年份")
		}
	}
	if s := stringValue(in["flightMonth"]); s != "" {
		month, _ = strconv.Atoi(s)
		if month < 1 || month > 12 || year == 0 {
			return nil, errors.New("流月需要先确定流年，寅月至丑月依次填 1–12")
		}
	}
	house := EvidenceChart{Kind: "table", Title: "八宅游年 · " + chart.House + "宅", Columns: []string{"方位", "宅卦游年"}, Note: "按坐山定宅卦。只作传统方位对照，不推定房间位置、居住效果或个人命卦。"}
	for i, name := range gridNames {
		detail := "山星 / 向星 · 运星 " + chart.Base[i:i+1]
		if year != 0 {
			grids := wind.Cycles[(year-2000+108)%36]
			detail += fmt.Sprintf(" · %d 流年 %c", year, grids[0][i])
			if month != 0 {
				detail += fmt.Sprintf(" · %c月 %c", []rune("寅卯辰巳午未申酉戌亥子丑")[month-1], grids[month][i])
			}
		}
		primary.Items = append(primary.Items, EvidenceItem{name, fmt.Sprintf("%c / %c", chart.Mountain[i], chart.Water[i]), detail})
		if i != 4 {
			house.Rows = append(house.Rows, []string{name, wind.Houses[chart.House][i]})
		}
	}
	return []EvidenceChart{primary, house}, nil
}
