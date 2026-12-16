"""Read-only three-engine comparison for synthetic inputs. No external API or customer data."""
import argparse
import json
from pathlib import Path
import subprocess
import sys
import tempfile
from datetime import datetime
from urllib.request import Request, urlopen

parser=argparse.ArgumentParser()
parser.add_argument("cache",type=Path)
parser.add_argument("--http",help="optional private TaiBu HTTP endpoint (default: local compiled core)")
parser.add_argument("--core",type=Path,default=Path(__file__).resolve().parents[3]/"ai-module-skills/taibu/packages/core")
parser.add_argument("--cases",nargs="+",default=["1990-01-15T09:30","1992-05-17T22:24","2026-10-28T14:30"])
parser.add_argument("--boundaries", action="store_true", help="include leap dates, solar-term changes, late Zi hour and year rollover")
opts=parser.parse_args()
if opts.boundaries:
    opts.cases = list(dict.fromkeys([*opts.cases,
        "1992-02-29T00:30", "2000-02-29T12:01", "2017-08-21T22:30",
        "2017-08-21T23:30", "2017-08-22T00:30", "2024-02-04T15:00",
        "2024-02-04T18:00", "2025-08-12T09:00", "2025-12-31T23:35",
        "2026-01-01T00:15", "2026-06-21T15:40", "2026-12-21T10:02"]))
cache=opts.cache.resolve()
subprocess.run([sys.executable,str(Path(__file__).with_name("prepare.py")),str(cache)],check=True,stdout=subprocess.DEVNULL)


def taibu(tool,fields):
    if opts.http:
        data=json.dumps({"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":tool,"arguments":fields}}).encode()
        req=Request(opts.http,data=data,headers={"Content-Type":"application/json","Accept":"application/json, text/event-stream","MCP-Protocol-Version":"2025-03-26"})
        with urlopen(req,timeout=20) as resp:
            body=resp.read().decode()
        data=next((l[5:].strip() for l in body.splitlines() if l.startswith("data:")),body)
        return json.loads(data)["result"]["structuredContent"]
    js="""import {executeTool,buildToolSuccessPayload} from './dist/mcp/index.js';
    const [tool,fields]=JSON.parse(process.argv[1]);
    const result=await executeTool(tool,fields);
    console.log(JSON.stringify(buildToolSuccessPayload(tool,result,{detailLevel:'full'}).structuredContent));"""
    return json.loads(subprocess.check_output(["node","--input-type=module","-e",js,json.dumps([tool,fields])],cwd=opts.core))


def compare(iso,subject):
    time=datetime.fromisoformat(iso)
    stamp=time.isoformat(timespec="seconds")+"+08:00"
    question="合成案例，核对排盘事实"
    date=dict(year=time.year,month=time.month,day=time.day,hour=time.hour,minute=time.minute)
    birth=dict(birthYear=time.year,birthMonth=time.month,birthDay=time.day,birthHour=time.hour,birthMinute=time.minute,gender="male")
    qi=subject=="qimen"
    primary=taibu(subject,dict(date if qi else birth,detailLevel="full",timeBasis="beijing",**({"question":question,"juMethod":"chaibu","panType":"zhuan"} if qi else {})))
    req=dict(question=question,currentTime=stamp)
    if qi:
        req["divinationTime"]=stamp
    else:
        req.update(gender="male",birth=dict(year=time.year,month=time.month,day=time.day,timezone=8,clock=dict(kind="exact",hour=time.hour,minute=time.minute,second=0)))
    cli=cache/"mingyu/mingyu.mjs"
    second=json.loads(subprocess.check_output(["node","--permission","--allow-fs-read="+str(cli.parent),str(cli),"calculate",subject],input=json.dumps(req).encode()))["data"]
    folder={"bazi":"bazi","ziwei":"ziwei-doushu","qimen":"qimen-dunjia"}[subject]
    with tempfile.TemporaryDirectory() as temp:
        infile,outfile=Path(temp)/"in.json",Path(temp)/"out.json"
        infile.write_text(json.dumps(dict(time_input=date,birth_time=date,gender="男",question=question,location=dict(timezone="Asia/Shanghai"))))
        subprocess.run([sys.executable,str(cache/"num"/folder/"scripts"/(subject+"_cli.py")),"--input",str(infile),"--output",str(outfile)],check=True)
        third=json.loads(outfile.read_text())
    chart=third.get("chart")
    if subject=="bazi":
        a=[v["干支"] for v in primary["四柱"]]
        b=[second["chart"]["pillars"][k]["ganZhi"] for k in ("year","month","day","hour")]
        c=[third["pillars"][k]["ganzhi"] for k in ("year","month","day","time")]
        fields=["年柱","月柱","日柱","时柱"]
    elif subject=="ziwei":
        palaces=primary["十二宫位"]
        a=[next(p["干支"][-1] for p in palaces if p["宫位"]=="命宫"),next(p["干支"][-1] for p in palaces if p["是否身宫"]=="是"),primary["基本信息"]["五行局"]]
        b=[second["natal"][k] for k in ("soulBranch","bodyBranch","fiveElementsClass")]
        c=[chart["ming_gong"]["branch"],chart["shen_gong"]["branch"],chart["wuxing_ju"]["name"]]
        fields=["命宫","身宫","五行局"]
    else:
        p=primary["基本信息"]
        a=p["四柱"].split()+[p["局式"],p["值符"].removesuffix("星"),p["值使"]]
        b=[second["ganzhi"][k] for k in ("year","month","day","hour")]+[("阳遁" if second["isYangDun"] else "阴遁")+str(second["juShu"])+"局",second["zhiFu"].removesuffix("星"),second["zhiShi"]]
        c=[third["ganzhi"][k] for k in ("year","month","day","time")]+[chart["dun_type"]+str(chart["ju_number"])+"局",chart["zhifu"]["star"].removesuffix("星"),chart["zhishi"]["door"]]
        fields=["年柱","月柱","日柱","时柱","局式","值符","值使"]
    diff=[label for label,x,y,z in zip(fields,a,b,c,strict=True) if not x==y==z]
    return dict(time=iso,topic=subject,fields=fields,taibu=a,mingyu=b,numerologist=c,differences=diff)


rows=[compare(time,k) for time in opts.cases for k in ("bazi","ziwei","qimen")]
print(json.dumps(rows,ensure_ascii=False,indent=2))
if any(row["differences"] for row in rows):
    raise SystemExit(1)
