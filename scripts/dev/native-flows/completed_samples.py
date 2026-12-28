"""Complete only the local ui.json booking and shop-ui.json purchase for UI regression."""
import argparse
import hashlib
import json
from pathlib import Path
import urllib.request
import uuid

from flows import customer, payment
from lab import API, WORK, request, token


def complete_booking(data):
    if not data.startswith(b"\x89PNG\r\n\x1a\n"):
        raise ValueError("Supply a local test logo in PNG format")
    with (WORK / "ui.json").open() as f:
        sample = json.load(f)
    number = sample["id"]
    path = "/bookings/" + number
    provider = "/admin/masters/bookings/" + number
    initial = customer(path)
    assert initial["paymentStatus"] == "success" and initial["masterId"] == "M001"
    assert request("master", provider)["id"] == number
    state = customer(path + "/fulfillment")
    if state["status"] == "pending":
        assert request("master", provider + "/confirm", "PUT", {})["status"] == "confirmed"
        state = customer(path + "/fulfillment")
    if state["status"] == "confirmed":
        assert request("master", provider + "/start", "PUT", {})["status"] == "in_progress"
        state = customer(path + "/fulfillment")
    if state["status"] == "in_progress":
        boundary = "Local" + uuid.uuid4().hex
        payload = (f'--{boundary}\r\nContent-Disposition: form-data; name="file"; filename="logo.png"\r\n'
                   'Content-Type: image/png\r\n\r\n').encode() + data + f'\r\n--{boundary}--\r\n'.encode()
        headers = {"Authorization": "Bearer " + token("master"),
                   "Content-Type": "multipart/form-data; boundary=" + boundary}
        req = urllib.request.Request(API + path + "/receipt-files", data=payload, headers=headers)
        with urllib.request.urlopen(req, timeout=45) as response:
            body = json.load(response)
        assert body["code"] == 0
        asset = body["data"]
        assert asset["size"] == len(data) and asset["sha256"] == hashlib.sha256(data).hexdigest()
        request("master", path + "/receipts", "POST", dict(
            summary="本机流程已完成，附有本次验收图样。", fileIds=[asset["id"]]))
        state = customer(path + "/fulfillment")
        assert state["status"] == "pending_receipt"
    if state["status"] == "pending_receipt":
        customer(path + "/accept-receipt", "POST", {})
    completed = customer(path + "/fulfillment")
    assert completed["status"] == "completed" and len(completed["receipts"]) == 1
    file_id = completed["receipts"][0]["files"][0]["id"]
    req = urllib.request.Request(API + path + "/receipt-files/" + file_id,
                                 headers={"Authorization": "Bearer " + token("customer")})
    with urllib.request.urlopen(req, timeout=30) as response:
        assert response.read() == data
    print("PASS completed booking with matching receipt", number, len(data), "bytes")


def complete_order():
    sample = json.loads((WORK / "shop-ui.json").read_text())
    path = "/orders/" + str(sample["orderId"])
    item = customer(path)
    assert item["orderNo"] == sample["orderNo"]
    if item["status"] == "pending_payment":
        payment("shop_order", item["orderNo"], True)
        item = customer(path)
    if item["status"] == "paid":
        request("shop", "/admin" + path + "/ship", "PUT", dict(
            expressCompany="本机模拟配送", trackingNo="LOCAL-NATIVE-" + str(sample["orderId"])))
        item = customer(path)
        assert item["status"] == "shipped"
    if item["status"] == "shipped":
        customer(path + "/confirm", "PUT", {})
    final = customer(path)
    assert final["status"] == "completed" and final["logistics"]["shipTime"]
    confirmed = customer("/payments/checkout/quote", "POST", dict(
        orderType="shop_order", orderNo=sample["orderNo"]))["payment"]
    assert confirmed["channel"] == "mock" and confirmed["status"] == "success"
    print("PASS completed purchase", sample["orderId"], sample["orderNo"], "mock")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--logo", type=Path, required=True)
    args = parser.parse_args()
    if not __debug__ or not (WORK / "run.id").is_file():
        parser.error("Requires the disposable backend and enabled assertions")
    complete_booking(args.logo.read_bytes())
    complete_order()
    other = json.loads((WORK / "temple-ui.json").read_text())
    assert customer("/bookings/" + other["id"])["status"] == "pending"
    print("PASS original temple-ui appointment remains pending", other["id"])
