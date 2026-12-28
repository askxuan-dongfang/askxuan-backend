"""Only the standalone payout simulator and the order under the API fixture are mutated."""
import json
import uuid
from lab import WORK, client, request

SANDBOX = "/admin/finance/payout-sandbox"


def verify_sandbox():
    body = dict(requestId=str(uuid.uuid4()), amountCents=1234)
    record = request("rewardadmin", SANDBOX, "POST", body)
    assert record["simulated"] and record["status"] == "pending_review"
    assert request("rewardadmin", SANDBOX, "POST", body)["id"] == record["id"]
    route = SANDBOX + "/" + record["id"]
    expected = [("approve", "", "approved"), ("submit", "unknown", "unknown"),
                ("resolve", "failed", "failed"), ("retry", "success", "success")]
    for action, outcome, status in expected:
        command = dict(requestId=str(uuid.uuid4()), action=action, version=record["version"], outcome=outcome)
        record = request("rewardadmin", route + "/actions", "POST", command)
        assert record["simulated"] and record["status"] == status
        replay = request("rewardadmin", route + "/actions", "POST", command)
        assert replay["version"] == record["version"]
        print("PASS sandbox", action, status, "replay")
        if status == "unknown":
            reply = client("rewardadmin", route + "/actions", "POST", dict(
                requestId=str(uuid.uuid4()), version=record["version"], action="retry", outcome="success"))
            assert reply[1]["code"] == 40973
            print("PASS no retry until unknown result resolved")
    details = request("rewardadmin", route)
    assert len(details["events"]) == 7 and details["record"]["attempt"] == 2
    print("PASS sandbox seven events with two attempts")


def verify_provider_payouts():
    # Called only after the API-only booking has been completed by the customer and master.
    fixture = json.loads((WORK / "api.json").read_text())
    no = fixture["id"]
    booking = request("customer", "/bookings/" + no)
    assert booking["status"] in ("completed", "reviewed") and booking["paymentStatus"] == "success"
    assert booking["masterId"] == fixture["masterId"] and booking["templeId"] == fixture["templeId"]
    for role, kind in [("master", "master"), ("mgmttemple", "temple")]:
        path = "/finance/records/" + kind
        demo = request(role, path + "?mode=demo&page=1")
        assert demo["recordMode"] == "demo" and demo["withdrawEnabled"]
        record = next(r for r in demo["settlements"] if r["sourceType"] == "booking" and r["sourceNo"] == no)
        assert record["status"] in ("pending", "confirmed")
        for _ in range(2):
            result = request(role, path + "/simulate-payout", "POST", dict(settlementId=record["id"]))
            assert result == dict(mode="demo", status="success")
        after = request(role, path + "?mode=demo&page=1")
        assert next(r for r in after["settlements"] if r["id"] == record["id"])["status"] == "paid"
        assert after["withdrawalTotal"] == demo["withdrawalTotal"] + 1
        print("PASS demo payout replay adds one withdrawal", kind)
        regular = request(role, path + "?mode=accounting_only&page=1")
        assert all(row["sourceNo"] != no for row in regular["settlements"])
        print("PASS mock payout absent from accounting ledger", kind)


if __name__ == "__main__":
    if not __debug__:
        raise SystemExit("Enable assertions")
    verify_sandbox()
    verify_provider_payouts()
