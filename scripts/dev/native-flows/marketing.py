"""Local-only product, coupon, prize and points journeys. All shipping references are fictitious."""
from datetime import datetime, timedelta, timezone
import time
import uuid
from lab import client, request


def buyer(*args):
    return request("marketsample", *args)


def admin(*args):
    return request("rewardadmin", *args)


def reject(path, body, code=None):
    status, data = client("marketsample", path, "POST", body)
    assert status == 200 and data.get("code") not in (None, 0, 50001)
    if code is not None:
        assert data["code"] == code
    print("PASS expected rejection", path, data["code"])


def coupons():
    now = datetime.now(timezone(timedelta(hours=8)))
    root = "/admin/marketing/coupons"
    for name, start, end in (("未开始", 1, 2), ("已过期", -2, -1), ("有效", -1, 1)):
        body = dict(name="本机测试" + name, type="full_reduce", value=5, minAmount=100, totalCount=1,
                    startTime=(now + timedelta(days=start)).strftime("%Y-%m-%d %H:%M:%S"),
                    endTime=(now + timedelta(days=end)).strftime("%Y-%m-%d %H:%M:%S"))
        cid = admin(root, "POST", body)["id"]
        assert cid > 0
        path = f"/marketing/coupons/{cid}/receive"
        if name != "有效":
            reject(path, {}, 40009)
        else:
            first = buyer(path, "POST", {})
            assert buyer(path, "POST", {})["id"] == first["id"]
            assert any(r["couponId"] == cid for r in buyer("/marketing/my-coupons?status=unused")["list"])
            admin(root + "/" + str(cid), "PUT", dict(endTime=(now - timedelta(hours=1)).strftime("%Y-%m-%d %H:%M:%S")))
            rows = buyer("/marketing/my-coupons?status=expired")["list"]
            assert any(r["couponId"] == cid and r["status"] == "expired" for r in rows)
            assert not any(r["couponId"] == cid for r in buyer("/marketing/my-coupons?status=unused")["list"])
        received = next(r["receivedCount"] for r in admin(root)["list"] if r["id"] == cid)
        assert received == int(name == "有效")
        print("PASS coupon lifecycle and inventory", name)


SHIPMENT = dict(carrier="本机模拟配送", trackingNo="LOCAL-ONLY-0001")
ADDRESS = dict(receiver="演示收件人", mobile="13800000000", address="仅本机隔离验收使用")


def points():
    before = buyer("/points")["balance"]
    product = admin("/admin/points/products", "POST", dict(
        name="积分测试礼品", pointsPrice=2, stock=5, status="on_sale", category="本机验收"))
    pid = product["id"]
    assert any(r["id"] == pid for r in buyer("/points/products"))
    req = dict(ADDRESS, productId=pid, expectedPrice=2, quantity=1, requestKey=uuid.uuid4().hex)
    reject("/points/orders", dict(req, expectedPrice=3))
    first = buyer("/points/orders", "POST", req)
    assert buyer("/points/orders", "POST", req)["id"] == first["id"]
    assert buyer("/points")["balance"] == before - 2
    path = "/points/orders/" + str(first["id"]) + "/cancel"
    buyer(path, "POST", {})
    buyer(path, "POST", {})
    assert buyer("/points")["balance"] == before
    assert next(r for r in buyer("/points/products") if r["id"] == pid)["stock"] == 5
    print("PASS points redemption replay, cancel, stock and balance restoration")

    order = buyer("/points/orders", "POST", dict(req, requestKey=uuid.uuid4().hex))
    path = "/points/orders/" + str(order["id"])
    reject(path + "/complete", {})
    admin("/admin" + path + "/ship", "POST", SHIPMENT)
    buyer(path + "/complete", "POST", {})
    assert any(r["id"] == order["id"] for r in buyer("/points/orders?status=completed"))
    assert buyer("/points")["balance"] == before - 2
    admin("/admin/points/report")
    print("PASS points fulfillment and reporting")


def prizes(kind):
    root = "/marketing/rewards/campaigns"
    admin_root = "/admin" + root
    now = int(time.time())
    prize = dict(kind="physical", name="本机样品", value=100, quantity=1, capacity=1)
    if kind == "wheel":
        prize["probabilityBps"] = 10000
    draft = dict(title="本机积分活动", kind=kind, description="模拟测试", rules="仅本机模拟，不对外发货",
                 pointsCost=2, budget=100, capacity=1, prizes=[prize], startsAt=now-60, endsAt=now+3600)
    before = buyer("/points")["balance"]
    saved = admin(admin_root, "POST", draft)
    path = root + "/" + str(saved["id"])
    admin("/admin" + path + "/publish", "POST", {})
    detail = buyer(path)
    body = dict(requestKey=uuid.uuid4().hex, expectedPoints=2)
    if kind == "pool":
        body["prizeId"] = detail["campaign"]["prizes"][0]["id"]
    reject(path + "/join", dict(body, expectedPoints=3))
    entry = buyer(path + "/join", "POST", body)
    assert buyer(path + "/join", "POST", body)["id"] == entry["id"]
    assert buyer("/points")["balance"] == before - 2
    if kind == "pool":
        admin("/admin" + path + "/draw", "POST", {})
    orders = buyer("/marketing/rewards/orders")
    order = next(o for o in orders if o["entryId"] == entry["id"])
    path_order = "/marketing/rewards/orders/" + str(order["id"])
    buyer(path_order + "/claim", "POST", ADDRESS)
    admin("/admin" + path_order + "/ship", "POST", SHIPMENT)
    buyer(path_order + "/complete", "POST", {})
    latest = buyer("/marketing/rewards/orders")
    assert any(o["status"] == "completed" and o["id"] == order["id"] for o in latest)
    assert admin("/admin" + path + "/audit")
    print("PASS", kind, "participation, duplicate prevention, claim, fulfillment, audit")


def verify_all(sql):
    # Mock checkout does not earn redeemable points. Only seed this new account, like the store integration tests.
    sql("""INSERT INTO askxuan_payment.points_account(user_id,balance)
        SELECT user_id,64 FROM askxuan_auth.auth_identity WHERE domain='user' AND username='applemarketsample';""")
    assert buyer("/points")["balance"] == 64
    coupons()
    points()
    prizes("wheel")
    prizes("pool")
    rows = buyer("/points/ledger")
    assert sum(r["delta"] for r in rows) == -6
    assert buyer("/points")["balance"] == 58
    print("PASS seeded 64 points, debits and reversals sum to -6, closing balance 58")
