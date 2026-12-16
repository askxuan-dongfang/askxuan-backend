"""Rebuild deterministic, offline tables using the two pinned upstream calculators."""
from pathlib import Path
import json
import re
import sys

root = Path(sys.argv[1]).resolve()
out = Path(__file__).resolve().parents[2] / "services/infrastructure/ai-service/internal/agent/data"
sys.path[:0] = [str(root / "wind/skills/fengshui-master/scripts"), str(root / "names/scripts")]
from kanyu import bazhai, core, feixing, zibai
from build_index import build_candidate_rows, to_simplified, to_traditional, get_stroke_number_traditional

# The same nine palace order as the Go and mobile renderers, south at the top.
order = "巽离坤震中兑艮坎乾"
def grid(d):
    return "".join(str(d[p]) for p in order)

charts = {}
for period in range(1,10):
    for facing in core.MOUNTAINS:
        for substitute in (False,True):
            ch = feixing.feixing_chart(period,core.opposite(facing),substitute)
            charts[f"{period}{facing}{int(substitute)}"] = dict(
                base=grid(ch.yunpan),mountain=grid(ch.shan),water=grid(ch.xiang),
                pattern=feixing.main_pattern(ch) or "",house=ch.sit_palace)
homes = {}
for trigram in core.PALACES:
    places = {v:k for k,v in bazhai.younian(trigram).items()}
    homes[trigram] = [places.get(p,"") for p in order]
cycles = []
for y in range(2000,2036):
    cycles.append([grid(core.fly(n,True)) for n in [zibai.annual_center(y)] +
                   [zibai.monthly_center(y,m) for m in range(1,13)]])
assert len(charts)==432 and all(len(set(x["water"]))==9 for x in charts.values())
(out/"fengshui-v3.json").write_text(json.dumps(
    dict(charts=charts,houses=homes,cycles=cycles),sort_keys=True,ensure_ascii=False,separators=(",",":"))+"\n")

# Reviewed given-name shortlist. Only verified ordered pairs from a single clause survive.
shortlist = """
清扬 婉如 静好 悠然 思齐 子衿 子宁 攸宁 其琛 维桢 嘉言 云舒 明哲 令仪 柔嘉 徽音 清和
嘉卉 景行 德音 思成 佩玖 亦安 之恒 如松 如竹 乔木 维清 维新 采薇 白露 星言 之华 永言
雨霏 燕宁 佳人 淑慎 怀德 君子 亦柔 静姝 以宁 安歌 明月 清风 思远 依依 若华 亦乐
知新 思贤 志学 文质 仁德 修己 怀仁 弘毅 乐山 知明 之礼 博文 慎言 允恭 志道 亦可 亦知
文雅 如玉 嘉树 正则 灵均 望舒 怀瑾 嘉名 修远 兰芷 云霓 芳洲 杜若 容与 江离 兰佩
承宇 安之 陆离 怀信 高阳 远游 辰良 乐康 沅芷 兰芳 思君 安宁 嘉南 怀沙 明昭 怀柔 霁月
雅南 俊彦 之翰 婉清 明德 允文 亦辰 若水 安贞 其羽 元吉 含章 自强 厚德 文明 有恒 之谦
子安 令德 和乐 之兰 云中 予安 维夏 言笑 如云 景明 之南 宜家 静言 远道 敬之 予怀 昭明
维德 显允 邦彦 锡光 思柔 令闻 令望 清猗 斯年 维祺 攸归 奕奕 如琢 如英 攸宜 芃芃 维叶 清涟 叶蓁 绿竹 如璋
清婉 子佩 琼瑶 琼琚 佩玉 琼华 和鸣 维桑 柔惠 君德 文茵 如圭 如月 如升 如川 松柏 南山 载阳 景福 燕绥 维翰
云汉 维扬 灼华 燕婉 舒窈 月皎 鹿鸣 安乐 之光 秉文 江汉 穆清 之湄 乐知 敬事 有信 博学 见贤 乐水 亦悦
依仁 游艺 笃志 近思 温良 安仁 立人 弘道 约礼 行简 成美 乐之 昭质 修能 杜衡 云旗 若木 嘉志 怀瑜 怀兰
云霏 远志 高翔 修洁 扬灵 芳菲 之洲 皓皓 闻歌 芳华 之遥 以安 怀瑶 之源 展诗
""".split()
shortlist = list(dict.fromkeys(shortlist))
valid = {s:("",get_stroke_number_traditional(to_traditional(s[0])),
                get_stroke_number_traditional(to_traditional(s[1]))) for s in shortlist}
folder = root/"names/data"
def passages():
    for book, field in [("诗经","content"),("论语","paragraphs")]:
        for item in json.loads((folder/f"{book}.json").read_text()):
            title = to_simplified(item.get("title") or item["chapter"])
            for line in item[field]:
                yield book,title,line
    chapter = ""
    for line in (folder/"楚辞.txt").read_text(encoding="utf-8-sig").splitlines():
        s = line.strip()
        if re.match(r"^[一二三四五六七八九十]+、",s):
            chapter = s.split("、",1)[1].strip()
        elif chapter and s:
            yield "楚辞",chapter,s
candidates={}
for book,title,text in passages():
    for line in re.split("[，。！；？,;!?：:“”]",text):
        clause = to_simplified(line.strip())
        if len(clause)<3 or len(clause)>22: continue
        chars = [(i,c,c,0) for i,c in enumerate(clause)]
        for name,_,_,a,b,*_ in build_candidate_rows(book,chars,valid,{}):
            if b-a>3 or name in {'德音','怀沙','思君','江离','远游','清和','子宁','思远','怀信','明月'}:continue
            priority=(b-a,len(clause))
            if name not in candidates or priority<candidates[name][0]:
                candidates[name]=(priority,dict(name=name,book=book,chapter=title,line=clause))
rows=[candidates[n][1] for n in shortlist if n in candidates]
assert len(rows)>=40 and len(set(x["name"] for x in rows))==len(rows)
(out/"name-passages.json").write_text(json.dumps(rows,ensure_ascii=False,indent=2)+"\n")
print(f"{len(charts)} charts, {len(homes)} houses, {len(cycles)} cycles, {len(rows)} sourced names")
