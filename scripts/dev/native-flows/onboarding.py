"""Exercise identity lifecycle with synthetic documents and an isolated reviewer."""
import json
import secrets
import urllib.request
from lab import API, client, login, register, request, token

BASE = "/auth/onboarding/"


def upload(role):
    boundary = "qapart" + secrets.token_hex(12)
    message = (f'--{boundary}\r\nContent-Disposition: form-data; name="file"; filename="local.pdf"\r\n'
               'Content-Type: application/pdf\r\n\r\n%PDF-1.4\n% local test data only\n%%EOF\r\n'
               f'--{boundary}--\r\n').encode()
    headers = {"Authorization": "Bearer " + token(role), "Content-Type": "multipart/form-data; boundary=" + boundary}
    req = urllib.request.Request(API + BASE + "evidence", data=message, headers=headers)
    with urllib.request.urlopen(req, timeout=20) as response:
        data = json.load(response)
    if data.get("code") != 0:
        raise RuntimeError("Private proof upload failed")
    print("PASS private evidence uploaded")
    return data["data"]["id"]


def submit(kind, role):
    register(role, kind)
    item = request(role, BASE + "application")
    assert item["status"] == "draft" and item["kind"] == kind
    for operation in ("reviews", "managed"):
        status, result = client(role, BASE + operation)
        assert status == 200 and result["code"] == 40301
        print("PASS applicant cannot use", operation)

    evidence = upload(role)
    fields = dict(name="本机验收" + ("师傅" if kind == "master" else "寺院"), legalName="测试经办人",
                  contact="仅本地测试", region="杭州", address="本机测试地址", registrationNumber="QA-LOCAL",
                  belief="han_buddhism", sect="禅宗", traditionCodes=["chan"], position="文化交流",
                  description="合成资料", evidenceIds=[evidence])
    saved = request(role, BASE + "application", "POST", dict(
        profile=fields, revision=item["revision"], submit=False))
    assert saved["profile"]["name"] == fields["name"]
    other = "templeapp" if kind == "master" else "masterapp"
    status, denied = client(other, BASE + "evidence?id=" + evidence)
    assert denied.get("code") in (40301, 40010)
    print("PASS foreign evidence denied")

    data = request(role, BASE + "application", "POST", dict(profile=fields, revision=saved["revision"], submit=True))
    assert data["status"] == "submitted"
    print("PASS submitted", role, data["id"])
    return data


def verify(kind):
    role = kind + "job"
    data = submit(kind, role)
    ref = data["id"]
    rejected = request("platform", BASE + "review", "POST", dict(
        id=ref, revision=data["revision"], approve=False, note="本机退回补充验证"))
    assert rejected["success"]
    data = request(role, BASE + "application")
    assert data["status"] == "rejected" and data["reviewNote"] == "本机退回补充验证"
    print("PASS rejection note visible")

    fields = data["profile"]
    fields["description"] = "已补充本机合成资料"
    data = request(role, BASE + "application", "POST", dict(profile=fields, revision=data["revision"], submit=True))
    assert data["status"] == "submitted"
    queue = request("platform", BASE + "reviews?status=submitted")["list"]
    assert any(row["id"] == ref for row in queue)
    decision = dict(id=ref, revision=data["revision"], approve=True, note="本机隔离验证")
    assert request("platform", BASE + "review", "POST", decision)["success"]
    assert client("platform", BASE + "review", "POST", decision)[1].get("code") != 0
    print("PASS resubmission, approval and duplicate rejection")
    assert client(role, BASE + "application")[1].get("code") != 0
    print("PASS old session revoked")
    login(role)
    app = request(role, BASE + "application")
    assert app["status"] == "approved" and app["entityCode"]
    history = request("platform", BASE + "history?id=" + str(ref))["list"]
    assert len(history) >= 5
    request(role, BASE + "managed" if kind == "temple" else "/admin/masters/profile")
    print("PASS history and approved role access", kind)


def verify_all():
    for kind in ("master", "temple"):
        verify(kind)
        submit(kind, "mgr" + kind)
