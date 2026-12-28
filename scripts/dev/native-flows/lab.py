"""Login helpers shared by native release tests. Run only against this loopback fixture."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import sys
import urllib.request

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent / "email-auth"))
import verify as fixture

os.umask(0o077)
WORK = Path(os.environ["NATIVE_FLOW_LAB"])
API = "http://127.0.0.1:28080/api/v1"
fixture.SECRET = (WORK / "jwt.secret").read_bytes()
fixture.BASE = API + "/auth/"
fixture.REDIS_PORT = 35379
fixture.MAILPIT_PORT = 35825


class LocalOnly(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


urllib.request.install_opener(urllib.request.build_opener(urllib.request.ProxyHandler({}), LocalOnly))
ROLES = {
    "platform": ("platform_super", "", "", 0),
    "master": ("master", "T001", "M001", 0),
    "temple": ("temple_admin", "T001", "", 0),
    "shop": ("shop_admin", "", "", 1),
    "reader": ("fixture_reader", "", "", 0),
    "empty": ("fixture_empty", "", "", 0),
}
ROLES.update(rewardadmin=ROLES["platform"], mgmtplatform=ROLES["platform"], mgmttemple=ROLES["temple"])
CUSTOMERS = ("customer", "flowscustomer", "marketsample", "mgmtuser")
APPLICANTS = ("templeapp", "masterapp", "templejob", "masterjob", "mgrtemple", "mgrmaster")
ALL = (*ROLES, *CUSTOMERS, *APPLICANTS)


def register(role, kind=None):
    username = "apple" + role
    email = username + "@local.askxuan.test"
    payload = dict(email=email, username=username, password=(WORK / "local.pw").read_text(),
                   agreementVersion="2026-09-15")
    domain, purpose = ("admin", kind + "_register") if kind else ("user", "register")
    fixture.ok(fixture.post("email/code", dict(domain=domain, purpose=purpose, email=email)))
    payload["code"] = fixture.code_from_mail(email)
    if kind:
        session = fixture.ok(fixture.post("work/register", dict(payload, kind=kind)))
        if not session.get("accessToken"):
            raise RuntimeError("Registration did not return a session")
        (WORK / (role + ".login")).write_text(json.dumps(session))
    elif not fixture.ok(fixture.post("email/register", dict(payload, registrationMode="loginRequired")))["registered"]:
        raise RuntimeError("Registration failed")


def initialize(sql):
    hashed = subprocess.check_output([WORK / "provision", WORK / "local.pw"], text=True)
    if not hashed.startswith("$argon2id$"):
        raise RuntimeError("Password provisioning failed")
    script = """INSERT INTO askxuan_auth.role (code,name,authz_scope) VALUES
        ('fixture_reader','本机只读岗','platform'),('fixture_empty','本机空权限岗','platform');
        INSERT INTO askxuan_auth.role_permission (role_id,permission_id)
        SELECT r.id,p.id FROM askxuan_auth.role r CROSS JOIN askxuan_auth.permission p
        WHERE r.code='fixture_reader' AND p.code='platform.products.read';
    """
    for role, (code, temple, master, shop) in ROLES.items():
        script += f"""INSERT INTO askxuan_auth.admin_account
            (account,name,role_id,temple_id,master_id,shop_id,password,status)
            SELECT 'apple{role}','本机验收',id,'{temple}','{master}',{shop},'{hashed}','enabled'
            FROM askxuan_auth.role WHERE code='{code}';
        """
    script += """INSERT INTO askxuan_temple.temple_admin(temple_code,account_id,role)
        SELECT temple_id,id,'admin' FROM askxuan_auth.admin_account
        WHERE account in ('appletemple','applemgmttemple') AND temple_id='T001';"""
    sql(script)
    for role in CUSTOMERS:
        register(role)
    for role in (*CUSTOMERS, *ROLES):
        login(role)
        request(role, "/users/profile" if role in CUSTOMERS else "/auth/access")
    for kind in ("master", "temple"):
        register(kind + "app", kind)


def inputs(role):
    if role not in ALL:
        raise ValueError("Unknown test identity")
    return dict(account="apple" + role, password=(WORK / "local.pw").read_text(), **fixture.proof())


def login(role):
    route = "/auth/login" if role in CUSTOMERS else "/auth/admin/login"
    status, data = fixture.request(API + route, inputs(role))
    session = fixture.ok(data)
    if status != 200 or not session.get("accessToken"):
        raise RuntimeError("Local sign in failed")
    (WORK / (role + ".login")).write_text(json.dumps(session))


def token(role):
    if role not in ALL:
        raise ValueError("Unknown test identity")
    return json.loads((WORK / (role + ".login")).read_text())["accessToken"]


def client(role, route, method="GET", body=None):
    if not route.startswith("/") or "://" in route:
        raise ValueError("Expected a local route")
    return fixture.request(API + route, body, token(role) if role else None, method)


def request(role, route, method="GET", body=None):
    status, data = client(role, route, method, body)
    if status != 200 or data.get("code") != 0:
        raise RuntimeError(f"{role} {method} {route.split('?')[0]} HTTP {status} code {data.get('code')}")
    print("PASS", role, method, route.split("?")[0], flush=True)
    return data.get("data") or {}


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("action", choices=["input", "login"])
    parser.add_argument("role", choices=ALL)
    args = parser.parse_args()
    if args.action == "login":
        login(args.role)
    else:
        (WORK / (args.role + ".input")).write_text(json.dumps(inputs(args.role)))
