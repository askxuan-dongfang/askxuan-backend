"""Prepare local UI samples using public business operations and the mock channel."""
from datetime import date, timedelta
import json
from lab import WORK, request


def customer(*args):
    return request("customer", *args)


def payment(kind, number, checkout):
    target = dict(orderType=kind, orderNo=number)
    quote = customer("/payments/checkout/quote", "POST", target)
    if not quote.get("mockEnabled") or quote.get("stripeEnabled"):
        raise RuntimeError("Only mock checkout is allowed")
    if checkout:
        req = dict(target, channel="mock", expectedCents=quote["amountCents"])
        if quote.get("pricing"):
            req["quoteId"] = quote["pricing"]["quoteId"]
        paid = customer("/payments/checkout", "POST", req)
        assert paid["status"] == "success" and paid["channel"] == "mock"


def consultation():
    context = customer("/consultations/quote?masterId=M001")
    assert context["enabled"] and context["templeId"] == "T001"
    order = customer("/consultations", "POST", dict(
        requestId="apple-local-consult-M001", masterId="M001", question="预约前想了解一下现场流程。", manualPayment=True))
    payment("consultation", order["id"], True)
    current = customer("/consultations/" + order["id"])
    assert current["paymentStatus"] == "success" and current["masterId"] == "M001"


def appointment(name, days, master):
    day = (date.today() + timedelta(days=days)).isoformat()
    route = f"/bookings/availability?templeId=T001&masterId={master}&serviceId=S001&date={day}"
    slot = next(slot for slot in customer(route)["slots"] if slot["available"])
    body = dict(templeId="T001", masterId=master, serviceId="S001", bookingDate=day,
                slotCode=slot["slotCode"], timeSlot=slot["timeRange"], meritMoney=0,
                meritMoneyTier="随喜", manualPayment=True, requestId="apple-local-" + name + "-" + day,
                note="本机预约验收 · " + name)
    number = customer("/bookings", "POST", body)["id"]
    payment("booking", number, True)
    customer("/bookings/" + number + "/pay", "POST", {})
    detail = customer("/bookings/" + number)
    if master:
        other = request("master", "/admin/masters/bookings/" + number)
    else:
        other = request("temple", "/admin/bookings/" + number)
    assert detail["status"] == "pending" and detail["paymentStatus"] == "success"
    assert detail["masterId"] == master and other["id"] == number
    print("PASS paid appointment", name, number, day, flush=True)
    (WORK / (name + ".json")).write_text(json.dumps(dict(id=number, **body)))


def shop():
    address = customer("/users/addresses", "POST", dict(
        name="测试收件人", phone="13800000000", province="浙江省", city="杭州市", district="西湖区",
        detail="本机演示收货地址", isDefault=True))
    addr = address["id"]
    assert any(row["id"] == addr for row in customer("/users/addresses")["list"])
    product = customer("/products/2")
    sku = next((row for row in product.get("skus") or [] if row["stock"] > 0), {})
    line = dict(productId=product["id"], skuId=sku.get("id", 0), quantity=1, productName=product["name"],
                skuSpec=sku.get("specValue", ""), price=sku.get("price", product["price"]),
                image=product.get("mainImage", ""))
    session = json.loads((WORK / "customer.login").read_text())
    order = customer("/orders", "POST", dict(requestId="appleorder00000000001", addressId=addr,
                                             userId=str(session["userInfo"]["userId"]),
                                             note="本机模拟订单", items=[line]))
    detail = customer("/orders/" + str(order["id"]))
    assert detail["status"] == "pending_payment"
    payment("shop_order", order["orderNo"], False)
    print("PASS mock-only checkout available", order["orderNo"], flush=True)
    (WORK / "shop-ui.json").write_text(json.dumps(dict(orderId=order["id"], orderNo=order["orderNo"],
                                                        productId=product["id"], addressId=addr)))


def seed():
    consultation()
    for day, name in enumerate(["ui", "api", "temple-mgmt", "temple-ui"], 1):
        appointment(name, day, "M001" if day <= 2 else "")
    shop()
