"""Optional local content workflow. Only synthetic accounts and the lab gateway are used."""
import argparse
import json
from pathlib import Path
from urllib.parse import urlencode, urlsplit
import urllib.request
from lab import API, WORK, client, request

AUTHOR = "masterjob"
VIEWER = "marketsample"
MOD = "rewardadmin"


def denied(role, path, method, payload, expected):
    status, result = client(role, path, method, payload)
    assert status == 200 and result.get("code") in expected, (method, path, status, result.get("code"))
    print("PASS expected", result["code"], path)


def upload(path):
    data = path.read_bytes()
    if not data.startswith(b"\x89PNG\r\n\x1a\n"):
        raise ValueError("Use a public PNG belonging to the app, e.g. the local brand logo")
    ticket = request(AUTHOR, "/media/uploads/credentials", "POST", dict(
        fileName="native-fixture.png", mediaType="image", contentType="image/png", fileSize=len(data)))
    asset = ticket["mediaId"]
    dest = urlsplit(ticket["uploadUrl"])
    if (dest.scheme, dest.netloc, dest.path) != ("http", urlsplit(API).netloc, f"/api/v1/media/transfer/{asset}"):
        raise RuntimeError("Media transfer is not confined to the lab")
    req = urllib.request.Request(ticket["uploadUrl"], data=data, method="PUT", headers=ticket["uploadHeaders"])
    with urllib.request.urlopen(req, timeout=30) as result:
        assert result.status == 204
    info = request(AUTHOR, f"/media/{asset}/complete", "POST", {})
    assert info["status"] == "ready" and info["fileSize"] == len(data)
    print("PASS local object storage transfer", len(data), "bytes")
    return asset


def article(path):
    media = upload(path)
    root = "/admin/masters/community/posts"
    entry = dict(type="article", title="本机行旅记录", content="资料未补充", coverMediaId=media,
                 assets=[dict(mediaId=media, assetType="image", sort=0)], submit=True)
    item = request(AUTHOR, root, "POST", entry)
    assert item["status"] == "pending"
    pid = item["id"]
    action = "/admin/platform/community/posts/" + pid
    public = "/community/posts/" + pid
    denied(VIEWER, public, "GET", None, (40440,))
    denied(MOD, action + "/reject", "PUT", {}, (40001,))
    declined = request(MOD, action + "/reject", "PUT", dict(remark="请补充说明"))
    assert declined["status"] == "rejected" and declined["auditRemark"] == "请补充说明"
    entry["content"] = "本机合成记录，供跨角色审核与搜索核验。"
    again = request(AUTHOR, root + "/" + pid, "PUT", entry)
    assert again["status"] == "pending"
    request(MOD, action + "/approve", "PUT", dict(remark="资料已补全"))
    visible = request(VIEWER, public)
    assert visible["status"] == "approved" and not visible.get("auditRemark") and not visible.get("ownerId")
    assert visible["assets"][0]["mediaId"] == media
    print("PASS post pending, reject with reason, edit, resubmit, approve, public visibility")
    return pid


def comments(pid):
    path = "/community/posts/" + pid + "/comments"
    admin = "/admin/platform/community/comments"
    denied(VIEWER, path, "POST", dict(content="   "), (40001,))
    denied(VIEWER, path, "POST", dict(content="长" * 501), (40001,))
    first = request(VIEWER, path, "POST", dict(content="本机待退回测试评论"))
    second = request(VIEWER, path, "POST", dict(content="本机待通过测试评论"))
    assert first["status"] == second["status"] == "pending"
    queue = request(MOD, admin + "?status=pending&page=1&size=50")
    assert {first["id"], second["id"]}.issubset({row["id"] for row in queue["list"]})
    assert request(VIEWER, path)["total"] == 0
    reject = admin + "/" + first["id"] + "/reject"
    approve = admin + "/" + second["id"] + "/approve"
    denied(MOD, reject, "PUT", {}, (40001,))
    assert request(MOD, reject, "PUT", dict(remark="合成评论退回"))["status"] == "rejected"
    for _ in range(2):
        assert request(MOD, approve, "PUT", {})["status"] == "approved"
    denied(MOD, admin + "/" + first["id"] + "/approve", "PUT", {}, (40440,))
    visible = request(VIEWER, path)
    assert visible["total"] == 1 and visible["list"][0]["id"] == second["id"]
    assert not visible["list"][0].get("auditRemark")
    assert request(VIEWER, "/community/posts/" + pid)["commentCount"] == 1
    print("PASS invalid comment rejection, pending visibility, reason, duplicate approval and exact count")


def placement(pid):
    article = request(VIEWER, "/community/posts/" + pid)
    image = urlsplit(article["assets"][0]["url"]).path
    assert image.startswith("/api/v1/media/shared/")
    root = "/admin/marketing/banners"
    public = "/marketing/banners?placement=customer_home&size=100"
    data = dict(title="本机行旅推荐", imageUrl=image, linkType="product", linkValue="2", placement="customer_home")
    item = request(MOD, root, "POST", data)
    path = root + "/" + str(item["id"])
    assert all(r["id"] != item["id"] for r in request(VIEWER, public)["list"])
    request(MOD, path, "PUT", dict(status="enabled"))
    current = next(r for r in request(VIEWER, public)["list"] if r["id"] == item["id"])
    assert current["linkType"] == "product" and current["linkValue"] == "2"
    print("PASS banner draft hidden, active placement and product link")
    return path


def search(pid):
    for path in ("/beliefs", "/beliefs/directory-tags", "/regions", "/service-types", "/intentions/tags"):
        items = request(VIEWER, path)["list"]
        assert len(items) > 0
        print("PASS search metadata", path, len(items))
    for path in ("/temples", "/masters", "/products", "/community/feed", "/diy/designs"):
        ids = set()
        for page in range(1, 101):
            result = request(VIEWER, path + "?" + urlencode(dict(page=page, size=5)))
            batch = result["list"] or []
            new = {str(row["id"]) for row in batch}
            assert len(new) == len(batch) and ids.isdisjoint(new)
            ids.update(new)
            if len(ids) == result["total"]:
                break
            assert batch
        assert len(ids) == result["total"]
        print("PASS paginated search source", path, "rows", len(ids), "pages", page)
    placements = request(VIEWER, "/marketing/banners?placement=customer_home&size=100")
    print("PASS search placement rows", len(placements["list"] or []))
    content = request(VIEWER, "/community/posts/" + pid)["content"]
    for term in ("本机行旅", content[:5]):
        result = request(VIEWER, "/community/feed?" + urlencode(dict(keyword=term, sort="popular")))
        assert any(r["id"] == pid for r in result["list"])
    print("PASS post title and body match")
    for kind, path in (("temples", "/temples/T001"), ("masters", "/masters/M001"),
                       ("products", "/products/2"), ("posts", "/community/posts/" + pid)):
        result = request(VIEWER, path)
        assert result
        print("PASS detail back-read", kind)


def reports():
    # Only receipts completed for the two isolated API journeys are eligible.
    role = "mgmttemple"
    owner = str(json.loads((WORK / (role + ".login")).read_text())["userInfo"]["userId"])
    rows = request(role, "/admin/reviews?page=1&size=50")["list"]
    base = "/admin/platform/reviews/reports"
    for fixture, handling in [("temple-mgmt", "rejected"), ("api", "handled")]:
        booking = json.loads((WORK / (fixture + ".json")).read_text())["id"]
        review = next(r for r in rows if r["targetType"] == "booking" and r["targetId"] == booking and r["status"] == "normal")
        rid = str(review["id"])
        report = request(role, "/admin/reviews/" + rid + "/report", "POST",
                         dict(reporterId=owner, reason="本机测试流程反馈"))
        pending = request(MOD, base + "?status=pending")
        assert any(r["id"] == report["id"] for r in pending["list"])
        action = base + "/" + str(report["id"]) + "/handle"
        data = dict(handleResult=handling, remark="本机合成处理")
        assert request(MOD, action, "PUT", data)["status"] == handling
        denied(MOD, action, "PUT", data, (40903,))
        if handling == "handled":
            denied(VIEWER, "/reviews/" + rid, "GET", None, (40409,))
        else:
            assert request(VIEWER, "/reviews/" + rid)["status"] == "normal"
        print("PASS reported review", handling, "dedicated order", fixture)


def seeded_design_report():
    base = "/admin/audit/reports"
    items = request(MOD, base + "?targetType=design&status=pending")["list"]
    row = next(r for r in items if r["targetId"] == "DD20260615001")
    actor = str(json.loads((WORK / (MOD + ".login")).read_text())["userInfo"]["userId"])
    path = base + "/" + str(row["id"]) + "/handle"
    data = dict(handleResult="rejected", handlerId=actor, remark="本机退回验证")
    assert request(MOD, path, "PUT", data)["status"] == "rejected"
    denied(MOD, path, "PUT", data, (40903,))
    reread = request(MOD, base + "?targetType=design&status=rejected")["list"]
    assert any(r["id"] == row["id"] and r["status"] == "rejected" for r in reread)
    print("PASS seeded design report, resolution history, duplicate rejection")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--logo", type=Path)
    parser.add_argument("--reviews", action="store_true")
    parser.add_argument("--design-report", action="store_true")
    args = parser.parse_args()
    if not __debug__ or not (WORK / "run.id").is_file():
        parser.error("Only use with the disposable backend and assertions enabled")
    if args.logo:
        pid = article(args.logo)
        comments(pid)
        banner = placement(pid)
        search(pid)
        request(MOD, banner, "PUT", dict(status="disabled"))
        off = request(AUTHOR, "/admin/masters/community/posts/" + pid + "/status", "PUT", dict(status="off_shelf"))
        assert off["status"] == "off_shelf"
        denied(VIEWER, "/community/posts/" + pid, "GET", None, (40440,))
        print("PASS post hidden after owner takes down")
    if args.reviews:
        reports()
    if args.design_report:
        seeded_design_report()
