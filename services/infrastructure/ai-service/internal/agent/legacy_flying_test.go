package agent

// Existing lower-trigram engine retained only as an independent golden comparison
// for the 216 combinations of period and facing in the imported charts.
import (
	"errors"
	"fmt"
	"math"
)

var mountainPalaces = []int{1, 1, 8, 8, 8, 3, 3, 3, 4, 4, 4, 9, 9, 9, 2, 2, 2, 7, 7, 7, 6, 6, 6, 1}

// Same-element dragon order in each palace: earth, heaven, human.
var palaceMountains = map[int][]int{1: {23, 0, 1}, 8: {2, 3, 4}, 3: {5, 6, 7}, 4: {8, 9, 10}, 9: {11, 12, 13}, 2: {14, 15, 16}, 7: {17, 18, 19}, 6: {20, 21, 22}}
var yangMountains = map[int]bool{23: true, 3: true, 4: true, 5: true, 9: true, 10: true, 11: true, 15: true, 16: true, 17: true, 21: true, 22: true}
var flight = []int{5, 6, 7, 8, 9, 1, 2, 3, 4}

func fly(center, sign int) map[int]int {
	m := map[int]int{}
	for i, p := range flight {
		m[p] = ((center-1+sign*i)%9+9)%9 + 1
	}
	return m
}
func flyingCharts(period int, facing float64) ([]EvidenceChart, error) {
	if period < 1 || period > 9 || math.IsNaN(facing) || math.IsInf(facing, 0) || facing < 0 || facing >= 360 {
		return nil, errors.New("请填写已确认的元运 1–9 和朝向 0–359.99°")
	}
	idx := int(math.Floor((facing+7.5)/15)) % 24
	offset := math.Abs(math.Mod(facing-float64(idx)*15+540, 360) - 180)
	if offset >= 4.5 {
		return nil, errors.New("当前算法仅支持下卦正向；兼向或分界请专业人员复核，不自动排盘")
	}
	sitting := (idx + 12) % 24
	base := fly(period, 1)
	sign := func(mountain, star int) int {
		original := mountain
		dragon := 0
		for i, m := range palaceMountains[mountainPalaces[mountain]] {
			if m == mountain {
				dragon = i
			}
		}
		if star != 5 {
			mountain = palaceMountains[star][dragon]
		} else {
			mountain = original
		}
		if yangMountains[mountain] {
			return 1
		}
		return -1
	}
	ms, ws := base[mountainPalaces[sitting]], base[mountainPalaces[idx]]
	mountain, water := fly(ms, sign(sitting, ms)), fly(ws, sign(idx, ws))
	items := []EvidenceItem{}
	labels := map[int]string{4: "巽 · 东南", 9: "离 · 南", 2: "坤 · 西南", 3: "震 · 东", 5: "中宫", 7: "兑 · 西", 8: "艮 · 东北", 1: "坎 · 北", 6: "乾 · 西北"}
	for _, p := range []int{4, 9, 2, 3, 5, 7, 8, 1, 6} {
		items = append(items, EvidenceItem{labels[p], fmt.Sprintf("%d / %d", mountain[p], water[p]), fmt.Sprintf("山星 / 向星 · 运星 %d", base[p])})
	}
	return []EvidenceChart{{Kind: "ninepalaces", Title: fmt.Sprintf("玄空下卦 · %d 运 · %s山%s向", period, mountainNames[sitting], mountainNames[idx]), Note: "南上北下；下卦三元龙阴阳顺逆飞，五黄按原山阴阳。元运由用户确认；不含替星、流年叠盘。算法 v1，传统文化参考。", Items: items}}, nil
}
