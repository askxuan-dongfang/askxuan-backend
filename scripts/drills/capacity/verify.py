#!/usr/bin/env python3
"""Reconcile the named run against only the disposable compose database."""
import json
import os
import re
import subprocess
import sys
from pathlib import Path

folder = Path(sys.argv[1]).resolve()
if folder.parent != Path(os.environ["CAPACITY_BUILD_DIR"]).resolve():
    sys.exit("Choose a run in the isolated build directory")
run = json.loads((folder / "result.json").read_text())
run_id = run["run"]
if not re.fullmatch(r"[0-9]{13}", run_id):
    sys.exit("Invalid run ID")
compose = ["docker", "compose", "-p", "askxuan-capacity", "-f",
           str(Path(__file__).with_name("compose.yaml")), "exec", "-T",
           "-e", "MYSQL_PWD=capacity-local-only", "db", "mysql", "-uroot", "-NB"]

def query(sql):
    output = subprocess.check_output(compose + ["-e", sql], text=True).strip()
    return [int(n) for n in output.split("\t")]

checkout_keys, orders, matching_buyers = query(f"""
    SELECT COUNT(*),COUNT(DISTINCT o.id),COUNT(IF(o.user_id=r.user_id,1,NULL))
    FROM askxuan_diy.diy_checkout_request r
    LEFT JOIN askxuan_diy.diy_order o ON o.id=CAST(r.response->>'$.id' AS UNSIGNED)
    WHERE r.request_id LIKE 'capacity-{run_id}-%'""")
saved_messages, distinct_messages = query(f"""
    SELECT COUNT(*),COUNT(DISTINCT booking_id,client_message_id)
    FROM askxuan_booking.booking_chat_message WHERE client_message_id LIKE 'cap-{run_id}-%'""")
material_stock, sku_stock, reserved = query("""
    SELECT m.stock, s.stock, COALESCE((SELECT SUM(i.quantity) FROM askxuan_diy.diy_order_item i
    WHERE i.material_id=m.id),0) FROM askxuan_diy.material m
    JOIN askxuan_diy.material_sku s ON s.material_id=m.id AND s.spec='10mm' WHERE m.id=800001""")
# Count orders independently of the idempotency table so an extra unlinked order cannot disappear from the reconciliation.
unlinked_orders, = query("""
    SELECT COUNT(DISTINCT o.id) FROM askxuan_diy.diy_order o
    JOIN askxuan_diy.diy_order_item i ON i.order_id=o.id AND i.material_id=800001
    WHERE o.design_id BETWEEN 800001 AND 810000 AND o.user_id=CAST(o.design_id AS CHAR)
      AND NOT EXISTS (SELECT 1 FROM askxuan_diy.diy_checkout_request r WHERE r.user_id=o.user_id
          AND CAST(r.response->>'$.id' AS UNSIGNED)=o.id)""")
phase_counts = {}
complete = True
for phase in [1, 2] if run["nodeFailure"] else [1]:
    pairs, reads = query(f"""
        SELECT COUNT(*),COUNT(IF(c.through_id>=m.id,1,NULL))
        FROM askxuan_booking.booking_chat_message m
        JOIN askxuan_booking.booking_chat_message original ON original.booking_id=m.booking_id AND
             CONCAT(original.client_message_id,'-reply')=m.client_message_id
        LEFT JOIN askxuan_booking.chat_read_cursor c ON c.conversation_id=m.booking_id AND c.reader_id=m.receiver_id
        WHERE m.client_message_id LIKE 'cap-{run_id}-%-{phase}-reply' AND m.sender_type='master'""")
    purchases, = query(f"""SELECT COUNT(*) FROM askxuan_diy.diy_checkout_request
        WHERE request_id LIKE 'capacity-{run_id}-%-{phase}'""")
    phase_counts[phase] = {"chatPairs": pairs, "readThroughReply": reads, "orders": purchases}
    expected_orders = sum(n % 20 == 0 for n in range(run["users"] * 6 // 10 + 1, run["users"] + 1))
    complete &= pairs == reads == run["mix"]["chat"] and purchases == expected_orders
intact = (unlinked_orders == 0 and checkout_keys == orders == matching_buyers and saved_messages == distinct_messages
          and material_stock + reserved == sku_stock + reserved == 500000)
result = {"run": run_id, "checkoutKeys": checkout_keys, "distinctOrders": orders,
          "ordersForCorrectBuyer": matching_buyers, "messages": saved_messages,
          "distinctMessages": distinct_messages, "fixtureInitialStock": 500000,
          "remainingMaterial": material_stock, "remainingSKU": sku_stock, "reservedUnitsAllRuns": reserved,
          "unlinkedFixtureOrdersAllRuns": unlinked_orders, "phases": phase_counts, "integrityPassed": intact, "fullCoverage": complete}
(folder / "reconciliation.json").write_text(json.dumps(result, indent=2) + "\n")
print(json.dumps(result))
sys.exit(0 if intact and complete else 1)
