#!/usr/bin/env python3
"""Configure only the private compose project in this directory."""
import json
import os
from pathlib import Path
import subprocess
import sys
import time

root = Path(__file__).resolve().parents[3]
out = Path(os.environ["CAPACITY_BUILD_DIR"]) / "conf"
out.mkdir(exist_ok=True)
password = "capacity-local-only"
secret = "isolated-capacity-drill-local-signing-key-20261201"
redis = {"Host": "cache:6379", "Pass": password, "Type": "node"}
mq = {"Host": "queue", "Port": 5672, "User": "capacity", "Password": password, "VHost": "/"}
im = {"APIURL": "", "AdminUserID": "imAdmin", "Secret": password}
def connection(service):
    return f"{service}_user:{password}@tcp(db:3306)/askxuan_{service}?charset=utf8mb4&interpolateParams=true&parseTime=true&loc=Local"

addresses = {"auth": 8081, "master": 8084, "booking": 8085, "marketing": 8095, "diy": 8088}
paths = {"auth": "auth", "chats": "booking", "bookings": "booking", "marketing": "marketing", "diy": "diy"}
configs = {
    "gateway": {"Auth": {"AccessSecret": secret}, "Etcd": {"Hosts": [], "Key": "gateway"}, "Security": {"AuthTarget":"127.0.0.1:8081", "AuditTarget":"127.0.0.1:8094"},
                "NoAuthPaths": ["/api/v1/health", "/api/v1/auth/login", "/api/v1/auth/admin/login"],
                "Upstreams": [{"Prefix":"/api/v1/"+path, "Target":"127.0.0.1:"+str(addresses[service])} for path,service in paths.items()]},
    "auth": {"MySQL":{"DataSource":connection("auth")}, "Auth":{"AccessSecret":secret,"AccessExpire":7200,"RefreshExpire":604800}, "Redis":redis, "IM":im},
    "booking":{"MySQL":{"DataSource":connection("booking")}, "AuthSecret":secret, "RabbitMQ":mq, "GatewayBaseURL":"http://127.0.0.1:8080","IM":im,
               **{name:{"Endpoints":["127.0.0.1:"+str(port)],"NonBlock":True} for name,port in [("TempleRpc",9083),("MasterRpc",9084),("PaymentRpc",9090)]}},
    "master":{"MySQL":{"DataSource":connection("master")},"AuthSecret":secret,"RabbitMQ":mq,"Redis":redis,
              "MasterRpc":{"Name":"master-rpc","ListenOn":"127.0.0.1:9084"}, "DiyRpc":{"Endpoints":["127.0.0.1:9088"],"NonBlock":True}},
    "marketing":{"MySQL":{"DataSource":connection("marketing")},"Auth":{"AccessSecret":secret}},
    "diy":{"DataSource":connection("diy"),"AuthSecret":secret,"Redis":redis,"RabbitMQ":mq,"DiyRpc":{"Name":"diy-rpc","ListenOn":"127.0.0.1:9088"}}
}
for name, conf in configs.items():
    cfg = {"Name":name,"Host":"0.0.0.0" if name=="gateway" else "127.0.0.1","Port":addresses.get(name,8080),
           "Timeout":120000 if name=="booking" else 15000,"MaxConns":16000,"Log":{"Level":"error","Mode":"console"},"Middlewares":{"Log":False},"DevServer":{"Enabled":False},**conf}
    (out/(name+".yaml")).write_text(json.dumps(cfg))
if "--config-only" in sys.argv:
    sys.exit(0)

compose = ["docker","compose","-f",str(Path(__file__).with_name("compose.yaml"))]
for attempt in range(60):
    check = subprocess.run(compose+["exec","-T","-e","MYSQL_PWD="+password,"db","mysql","--protocol=tcp","-h127.0.0.1","-uroot","askxuan","-e","SELECT 1"], stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
    if check.returncode == 0: break
    time.sleep(1)
else:
    sys.exit("Isolated MySQL did not become ready")
def sql(text):
    subprocess.run(compose+["exec","-T","-e","MYSQL_PWD="+password,"db","mysql","-uroot","askxuan"],input=text,text=True,check=True,stdout=subprocess.DEVNULL)

sql("CREATE DATABASE IF NOT EXISTS quiet_local; CREATE USER IF NOT EXISTS 'quiet'@'%' IDENTIFIED BY '"+password+"'; GRANT ALL ON quiet_local.* TO 'quiet'@'%';")
for name in ["auth","booking","marketing","diy","master","user","order","payment","temple","finance"]:
    sql(f"CREATE USER IF NOT EXISTS '{name}_user'@'%' IDENTIFIED BY '{password}'; GRANT ALL ON askxuan_{name}.* TO '{name}_user'@'%';")
for db,service in [("temple","master"),("payment","diy"),("user","auth"),("master","auth"),("temple","auth"),("master","booking"),("auth","booking"),("user","booking"),("temple","diy"),("master","diy")]:
    sql(f"GRANT SELECT ON askxuan_{db}.* TO '{service}_user'@'%';")
# Migrations already present on the released services, including the checkout retry table under test.
reward_schema = (root/"scripts/db/20261013_wishes_creator_rewards.sql").read_text()
start = reward_schema.index("CREATE TABLE IF NOT EXISTS askxuan_diy.creator_reward_policy")
sql("\n".join(line for line in reward_schema[start:].splitlines() if not line.startswith("GRANT ")))
for migration in ["20261013_region_tags","20260911_diy_studio","20261020_diy_publication_gate","20260912_chat_experience","20260915_email_identity","20261221_account_username","20261022_user_session_revision","20261022_admin_rbac","20261022_admin_platform_disabled","20261026_diy_material_modeling","20261016_reward_prizes","20261017_reward_probabilities","20261017_reward_repeat_spins","20261117_reward_pool_prizes","20261201_diy_checkout_request"]:
    sql((root/"scripts/db"/(migration+".sql")).read_text())
sql(Path(__file__).with_name("fixtures.sql").read_text())

commands = bytearray()
for i in range(1, 10001):
    user = 800000+i
    args = ["SETEX",f"identity:session:capacity-{user}","14400",json.dumps({"domain":"user","userId":user,"epoch":""})]
    commands.extend(f"*{len(args)}\r\n".encode())
    for arg in args:
        raw=arg.encode()
        commands.extend(f"${len(raw)}\r\n".encode()+raw+b"\r\n")
subprocess.run(compose+["exec","-T","-e","REDISCLI_AUTH="+password,"cache","redis-cli","--pipe"],input=commands,check=True)
subprocess.run(compose+["exec","-T","-e","REDISCLI_AUTH="+password,"cache","redis-cli","SETEX","identity:session:capacity-master","14400",json.dumps({"domain":"admin","userId":3,"epoch":""})],check=True,stdout=subprocess.DEVNULL)
