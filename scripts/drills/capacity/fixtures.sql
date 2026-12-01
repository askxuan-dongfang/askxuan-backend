-- Only used by prepare.py inside the dedicated capacity compose project.
SET SESSION cte_max_recursion_depth=11000;
CREATE TEMPORARY TABLE capacity_ids (i INT PRIMARY KEY);
INSERT INTO capacity_ids WITH RECURSIVE seq AS (SELECT 1 i UNION ALL SELECT i+1 FROM seq WHERE i<10000) SELECT i FROM seq;
INSERT IGNORE INTO askxuan_user.user(id,mobile,password,nickname,avatar,gender,status)
SELECT 800000+i,CONCAT('19980', LPAD(i,6,'0')),'disabled-capacity-fixture','Capacity','','unknown',1 FROM capacity_ids;

INSERT INTO askxuan_marketing.activity(id,name,type,start_time,end_time,config,status)
VALUES(800001,'Capacity','festival',NOW()-INTERVAL 1 DAY,NOW()+INTERVAL 3 DAY,'{}','enabled')
ON DUPLICATE KEY UPDATE end_time=VALUES(end_time);
INSERT INTO askxuan_diy.material(id,name,spec,unit_price,stock,status) VALUES(800001,'Capacity bead','10mm',2,500000,'on_shelf')
ON DUPLICATE KEY UPDATE name=VALUES(name);
INSERT INTO askxuan_diy.material_sku(material_id,spec,price,stock) VALUES(800001,'10mm',2,500000)
ON DUPLICATE KEY UPDATE spec=VALUES(spec);
INSERT IGNORE INTO askxuan_diy.diy_design(id,design_no,user_id,name,design_data,total_price,status)
SELECT 800000+i,CONCAT('CAP',i),CAST(800000+i AS CHAR),'Capacity','[{"materialId":800001,"spec":"10mm","quantity":1,"unitPrice":2}]',2,'private' FROM capacity_ids;
INSERT INTO askxuan_booking.consultation_order(order_no,request_id,user_id,master_code,master_name,consult_fee,valid_hours,response_minutes,payment_status,status,valid_from,expires_at)
SELECT CONCAT('CAP',i),CONCAT('capacity-',i),CAST(800000+i AS CHAR),'M001','Capacity master',1,168,5,'success','active',NOW(),NOW()+INTERVAL 3 DAY FROM capacity_ids
ON DUPLICATE KEY UPDATE expires_at=VALUES(expires_at);
