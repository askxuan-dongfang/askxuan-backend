"""Check role boundaries using only the dedicated local accounts and seeded shop order."""
import json
from lab import WORK, client

ROLES = ["rewardadmin", "shop", "reader", "empty", "mgmttemple", "master", "marketsample"]


def verify():
    order = json.loads((WORK / "shop-ui.json").read_text())
    expected = {
        "/admin/orders/" + str(order["orderId"]): {"rewardadmin", "shop"},
        "/admin/platform/regions": {"rewardadmin"},
        "/admin/platform/beliefs/directory-tags": {"rewardadmin"},
        "/admin/platform/temples": {"rewardadmin"},
        "/admin/orders": {"rewardadmin", "shop"},
        "/admin/orders/returns": {"rewardadmin", "shop"},
        "/admin/products": {"rewardadmin", "shop", "reader"},
        "/admin/finance/payout-sandbox": {"rewardadmin"},
        "/admin/marketing/coupons": {"rewardadmin"},
        "/admin/temples/services": {"mgmttemple"},
        "/admin/masters/profile": {"master"},
    }
    failed = []
    for path, allowed in expected.items():
        codes = {}
        for role in ROLES:
            status, result = client(role, path)
            code = result.get("code")
            codes[role] = code
            # Master profiles require a bound master ID. currentMasterCode returns 40101 for an
            # unbound superuser. Check the session separately before counting this expected refusal.
            if role == "rewardadmin" and path == "/admin/masters/profile":
                access = client(role, "/auth/access")
                correct = code == 40101 and access[0] == 200 and access[1].get("code") == 0
            else:
                correct = code == 0 if role in allowed else code in (40301, 40304)
            if status != 200 or not correct:
                failed.append((role, path, status, code))
        print("GET", path, codes, flush=True)
    path = "/orders/" + str(order["orderId"])
    for role in ("customer", "marketsample"):
        status, result = client(role, path)
        code = result.get("code")
        print("GET scoped order", role, status, code)
        if status != 200 or not (code == 0 if role == "customer" else code in (40301, 40304, 40401)):
            failed.append((role, "order", status, code))
    if failed:
        raise AssertionError(failed)
    print("PASS", len(ROLES) * len(expected) + 2, "role/owner reads")


if __name__ == "__main__":
    verify()
