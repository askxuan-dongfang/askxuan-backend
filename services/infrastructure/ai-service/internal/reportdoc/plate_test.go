package reportdoc

import "testing"

func TestInteractivePlateSources(t *testing.T) {
	d := New()
	d.Add("xiaoliuren", `{"起课信息":{"农历月":3,"农历日":15,"时辰":"未时","时辰序号":8},"推演链":{"月上起":"速喜","日上落":"小吉","时上落":"空亡"},"结果":{"落宫":"空亡","五行":"土","方位":"中央","性质":"凶","释义":"合成解释","诗诀":"合成诗诀"}}`)
	if len(d.Blocks) != 3 || d.Blocks[1].Items[2].Detail != "8" || d.Blocks[2].Items[4].Value != "合成诗诀" {
		t.Fatal(d.Blocks)
	}
	d = New()
	d.Add("meihua", `{"卦盘":{"本卦":{"卦名":"泽风大过","上卦":"兑","下卦":"巽","卦辞":"原卦辞"},"动爻":"初六","体卦":{"卦名":"兑","五行":"金","所属":"上卦"},"用卦":{"卦名":"巽","五行":"木","所属":"下卦"}},"体用分析":{"关系":"体克用"}}`)
	if len(d.Blocks) != 3 || d.Blocks[1].Note != "体克用" || d.Blocks[2].Rows[0][2] != "原卦辞" {
		t.Fatal(d.Blocks)
	}
	d = New()
	d.Add("daliuren", `{"基本信息":{"月将":"亥","月将名称":"登明","课式":"测试课","关键状态":{"空亡":["寅","卯"]}}}`)
	if len(d.Blocks) != 1 || d.Blocks[0].Items[1].Detail != "登明" || d.Blocks[0].Items[3].Value != "寅 · 卯" {
		t.Fatal(d.Blocks)
	}
}
