"""Local mock-only design publication and cross-customer copy. Use dedicated test data."""
import json
import uuid
from urllib.parse import urlencode
from lab import WORK, request, client

OWNER = "marketsample"
OTHER = "flowscustomer"
MOD = "rewardadmin"


def publish():
    uid = str(json.loads((WORK / "marketsample.login").read_text())["userInfo"]["userId"])
    materials = request(OWNER, "/diy/materials?page=1&size=100")["list"]
    choices = [row for row in materials if row["category"] == "main_bead" and row["spec"] == "10mm" and row["stock"] >= 20]
    cord = next(row for row in materials if row["category"] == "cord" and row["stock"] > 0)
    pattern = [choices[1] if i % 4 == 0 else choices[0] for i in range(20)]
    document = dict(version=2, wristSizeMm=160, fitAllowanceMm=8,
                    beads=[dict(materialId=x["id"], spec=x["spec"]) for x in pattern],
                    cord=dict(materialId=cord["id"], spec=cord["spec"]))
    payload = dict(userId=uid, name="行旅珠串", description="两种木质与菩提搭配，仅在本机可见。",
                   designData=json.dumps(document), totalPrice=sum(x["unitPrice"] for x in pattern) + cord["unitPrice"])
    saved = request(OWNER, "/diy/designs", "POST", payload)
    path = "/diy/designs/" + str(saved["id"])
    private = request(OWNER, path)
    assert private["status"] == "private"
    assert client(OTHER, path + "?view=published")[1].get("code") == 40414
    raw = json.loads(private["designData"])
    assert len(raw["beads"]) == 20 and len(raw["items"]) == 3
    print("PASS owner-only design and canonical 20-bead, 3-line composition")
    check = request(OWNER, "/diy/orders/availability", "POST", dict(designId=saved["id"], items=raw["items"]))
    assert check["orderable"] and check["materialFee"] == private["totalPrice"]
    address = request(OWNER, "/users/addresses", "POST", dict(
        name="测试收件人", phone="13800000000", province="浙江省", city="杭州市", district="西湖区",
        detail="本机设计交付", isDefault=False))
    orderData = dict(userId=uid, designId=saved["id"], addressId=address["id"], expectedBlessFee=0,
                     requestId=str(uuid.uuid4()), items=raw["items"])
    order = request(OWNER, "/diy/orders", "POST", orderData)
    assert request(OWNER, "/diy/orders", "POST", orderData)["id"] == order["id"]
    quoteData = dict(orderType="diy_order", orderNo=order["orderNo"])
    quote = request(OWNER, "/payments/checkout/quote", "POST", quoteData)
    if not quote.get("mockEnabled") or quote.get("stripeEnabled"):
        raise RuntimeError("Only simulated payment allowed")
    receipt = request(OWNER, "/payments/checkout", "POST",
                      dict(quoteData, expectedCents=quote["amountCents"], channel="mock"))
    assert receipt["channel"] == "mock" and receipt["status"] == "success"
    current = request(OWNER, "/diy/orders/" + str(order["id"]))
    assert current["paymentStatus"] == "success"
    print("PASS duplicate order prevented, mock checkout and receipt")
    admin_order = "/admin/diy/orders/" + str(order["id"])
    if current["status"] == "pending_review":
        request(MOD, admin_order + "/review", "PUT", dict(action="approve"))
    owner = request(OWNER, path)
    assert owner["publicationEligibility"]["canPublish"]
    request(OWNER, path + "/status", "PUT", dict(status="public", revision=owner["revision"],
                                                tags=dict(fiveElements=["wood"], meanings=["peace"])))
    snap = request(OTHER, path + "?view=published")
    query = urlencode(dict(keyword="行旅", fiveElement="wood", meaning="peace", page=1, size=5))
    matching = request(OTHER, "/diy/designs?" + query)
    assert any(d["id"] == saved["id"] for d in matching["list"])
    copied = request(OTHER, path + "/copy", "POST", {})
    copy_data = request(OTHER, "/diy/designs/" + str(copied["id"]))
    assert copy_data["status"] == "private"
    assert copy_data["sourceDesignId"] == saved["id"] and copy_data["sourcePublicationId"] == snap["publication"]["id"]
    print("PASS tagged public search, cross-customer copy and frozen attribution", saved["id"], order["id"])
    (WORK / "published-sample.json").write_text(json.dumps(dict(order=order["id"], design=saved["id"])))


def fulfill():
    sample = json.loads((WORK / "published-sample.json").read_text())
    path = "/diy/orders/" + str(sample["order"])
    current = request(OWNER, path)
    assert current["designId"] == sample["design"] and current["paymentStatus"] == "success"
    assert current["status"] == "in_making"
    assert client(OWNER, path + "/confirm", "PUT", {})[1]["code"] == 40903
    result = request(MOD, "/admin" + path + "/make-complete", "PUT", {})
    assert result["status"] == "awaiting_shipment"
    shipment = dict(expressCompany="本机模拟物流", trackingNo="LOCAL-DIY-ONLY")
    for _ in range(2):
        assert request(MOD, "/admin" + path + "/ship", "PUT", shipment)["status"] == "shipped"
    assert request(OWNER, path)["logistics"]["trackingNo"] == shipment["trackingNo"]
    for _ in range(2):
        assert request(OWNER, path + "/confirm", "PUT", {})["status"] == "completed"
    print("PASS mock production, premature receipt rejection, duplicate delivery and receipt")


if __name__ == "__main__":
    if not __debug__ or not (WORK / "run.id").is_file():
        raise SystemExit("Requires the disposable development environment")
    publish()
    fulfill()
