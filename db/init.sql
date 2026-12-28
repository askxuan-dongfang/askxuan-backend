-- ============================================================
-- 问玄东方 数据库初始化脚本
-- 依据《统一数据字典.md》建表与种子数据
-- 数据库：askxuan (MySQL 8.0)
-- 字符集：utf8mb4
-- 执行方式：docker exec -i askxuan-mysql mysql -uroot -proot123 askxuan < askXuan-backend/db/init.sql
-- ============================================================

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- 1. 寺院表 temple（数据字典第1节，10 寺院）
-- ----------------------------
DROP TABLE IF EXISTS `temple`;
CREATE TABLE `temple` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `code` VARCHAR(16) NOT NULL COMMENT '寺院编码 T001~T010',
  `name` VARCHAR(64) NOT NULL COMMENT '名称',
  `region` VARCHAR(64) NOT NULL COMMENT '地区',
  `type` VARCHAR(32) NOT NULL COMMENT '类型 汉传佛教/藏传佛教/南传佛教/道教道观/民间地方信仰',
  `belief_code` VARCHAR(32) NOT NULL DEFAULT 'han_buddhism' COMMENT '一级信仰流派编码',
  `sect` VARCHAR(32) NOT NULL COMMENT '宗派 禅宗/全真派/格鲁派/正一派',
  `status` VARCHAR(16) NOT NULL DEFAULT '正常' COMMENT '状态 正常/待审核',
  `auth_status` VARCHAR(24) NOT NULL DEFAULT 'pending',
  `platform_status` VARCHAR(16) NOT NULL DEFAULT 'normal',
  `shelf_status` VARCHAR(16) NOT NULL DEFAULT 'on_shelf',
  `recommended` TINYINT(1) NOT NULL DEFAULT 0,
  `state_version` BIGINT NOT NULL DEFAULT 0,
  `address` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '地址',
  `cover_image` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '封面图',
  `rating` DECIMAL(3,2) NOT NULL DEFAULT 0.00 COMMENT '评分',
  `description` VARCHAR(512) NOT NULL DEFAULT '' COMMENT '简介',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_belief_code` (`belief_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='寺院表';

INSERT INTO `temple` (`code`,`name`,`region`,`type`,`belief_code`,`sect`,`status`,`address`,`cover_image`,`rating`,`description`) VALUES
('T001','灵隐寺','浙江杭州','汉传佛教','han_buddhism','禅宗','正常','浙江省杭州市西湖区灵隐路法云弄1号','https://101.96.228.71/objects/askxuan/temp/20260813173807_T001.jpg',4.90,'灵隐寺创建于东晋咸和元年（326年），位于杭州西湖西面的飞来峰与北高峰之间，是杭州历史悠久的佛教寺院。'),
('T002','北京白云观','北京西城','道教','daoism','全真派','正常','北京市西城区白云观街9号','https://101.96.228.71/objects/askxuan/temp/20260813173756_T002.jpg',4.70,'北京白云观始建于唐代，是全真道重要祖庭和龙门派祖庭，也是北京现存规模较大的道教宫观。'),
('T003','嵩山少林寺','河南登封','汉传佛教','han_buddhism','禅宗','正常','河南省郑州市登封市嵩山少林景区','https://101.96.228.71/objects/askxuan/temp/20260813174105_T003.jpg',4.80,'嵩山少林寺始建于北魏太和十九年（495年），位于嵩山少室山五乳峰下，是中国佛教禅宗与少林文化的重要场所。'),
('T004','大昭寺','西藏拉萨','藏传佛教','tibetan_buddhism','各派共尊','正常','西藏自治区拉萨市城关区八廓西街2号','https://101.96.228.71/objects/askxuan/temp/20260813173802_T004.jpg',4.90,'大昭寺位于拉萨老城中心，始建于公元7世纪，是西藏现存重要古建筑和藏传佛教各教派共同尊崇的寺院。'),
('T005','普济禅寺','浙江舟山','汉传佛教','han_buddhism','禅宗','待审核','浙江省舟山市普陀区普陀山镇香华街','https://101.96.228.71/objects/askxuan/temp/20260813173810_T005.jpg',4.60,'普济禅寺位于普陀山白华顶南麓，是普陀山规模较大的寺院之一，也是普陀山佛教活动的重要场所。'),
('T006','武当山紫霄宫','湖北十堰','道教','daoism','武当道教','正常','湖北省十堰市丹江口市武当山特区紫霄村','https://101.96.228.71/objects/askxuan/temp/20260813173804_T006.jpg',4.70,'紫霄宫位于武当山展旗峰下，现存主体建筑形成于明代，是武当山古建筑群的重要组成部分。'),
('T007','九华山化城寺','安徽池州','汉传佛教','han_buddhism','地藏法门','正常','安徽省池州市青阳县九华山风景区九华街','https://101.96.228.71/objects/askxuan/temp/20260813173807_T007.jpg',4.80,'化城寺位于九华山九华街，是九华山历史悠久的开山寺院和当地佛教建筑群的重要组成部分。'),
('T008','雍和宫','北京东城','藏传佛教','tibetan_buddhism','格鲁派','正常','北京市东城区雍和宫大街12号','https://101.96.228.71/objects/askxuan/temp/20260813173803_T008.jpg',4.80,'雍和宫位于北京东城区，前身为清代皇家府邸，后改为藏传佛教寺院，是北京现存重要的藏传佛教建筑群。'),
('T009','青城山天师洞','四川都江堰','道教','daoism','正一派','正常','四川省成都市都江堰市青城山景区','https://101.96.228.71/objects/askxuan/temp/20260813174114_T009.jpg',4.70,'天师洞位于青城山前山，是青城山道教宫观与古建筑群的重要组成部分，现存建筑依山布局。'),
('T010','湄洲妈祖祖庙','福建莆田','民间信仰','folk','妈祖信俗','正常','福建省莆田市秀屿区湄洲北大道988号','https://101.96.228.71/objects/askxuan/temp/20260813173801_T010.jpg',4.90,'湄洲妈祖祖庙始建于北宋雍熙四年（987年），位于湄洲岛，是妈祖信俗的重要发祥地和传承场所。');

UPDATE temple SET auth_status=CASE WHEN status IN ('正常','推荐') THEN 'certified' WHEN status='封禁' THEN 'legacy_unknown' ELSE 'pending' END,platform_status=IF(status='封禁','banned','normal'),shelf_status=IF(status IN ('正常','推荐'),'on_shelf','off_shelf'),recommended=IF(status='推荐',1,0);

DROP TABLE IF EXISTS `belief_profile`;
CREATE TABLE `belief_profile` (
  `code` VARCHAR(32) NOT NULL,
  `name` VARCHAR(64) NOT NULL,
  `summary` VARCHAR(255) NOT NULL DEFAULT '',
  `description` TEXT NOT NULL,
  `cover_image` VARCHAR(500) NOT NULL DEFAULT '',
  `icon` VARCHAR(64) NOT NULL DEFAULT 'sparkles',
  `sort` INT NOT NULL DEFAULT 0,
  `status` VARCHAR(16) NOT NULL DEFAULT 'enabled',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='一级信仰流派运营资料';

INSERT INTO `belief_profile` (`code`,`name`,`summary`,`description`,`icon`,`sort`) VALUES
('han_buddhism','汉传佛教','慈悲与智慧并行','汉传佛教在中国长期发展，形成禅、净土、天台、华严等具体宗派。平台以一级流派聚合寺院和法师，同时保留具体宗派信息。','leaf.fill',10),
('tibetan_buddhism','藏传佛教','传承、修持与慈悲','藏传佛教具有清晰的传承体系，包含格鲁、宁玛、噶举、萨迦等具体宗派。','flame.fill',20),
('daoism','道教','道法自然，清静修持','道教是中国本土宗教传统，平台一级归类为道教，并保留全真、正一等具体宗派。','sparkles',30),
('folk','民间信仰','乡土传统与民俗传承','民间信仰承载地域性祭祀、祈愿和文化传统，相关内容须遵循平台审核与合规要求。','seal.fill',40);

-- ----------------------------
-- 2. 法师表 master（数据字典第2节，10 条展示资料）
-- ----------------------------
DROP TABLE IF EXISTS `master`;
CREATE TABLE `master` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(16) NOT NULL COMMENT '法师编码 M001~M010',
  `dharma_name` VARCHAR(64) NOT NULL COMMENT '法号',
  `lay_name` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '俗名',
  `temple_code` VARCHAR(16) NOT NULL COMMENT '所属寺院编码',
  `position` VARCHAR(32) NOT NULL COMMENT '职位',
  `belief_code` VARCHAR(32) NOT NULL DEFAULT 'han_buddhism' COMMENT '一级信仰流派编码',
  `sect` VARCHAR(32) NOT NULL COMMENT '宗派',
  `type` VARCHAR(16) NOT NULL COMMENT '类型 佛教/道教',
  `auth_status` VARCHAR(16) NOT NULL COMMENT '认证状态 已认证/待审核',
  `shelf_status` VARCHAR(16) NOT NULL DEFAULT 'off_shelf' COMMENT '上下架状态 on_shelf/off_shelf',
  `platform_status` VARCHAR(16) NOT NULL DEFAULT 'normal' COMMENT '平台状态 normal/banned',
  `manage_by` VARCHAR(16) NOT NULL DEFAULT 'temple' COMMENT '管理方 temple/platform',
  `specialties` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '专长，逗号分隔',
  `avatar` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像',
  `rating` DECIMAL(3,2) NOT NULL DEFAULT 0.00,
  `consult_enabled` TINYINT(1) NOT NULL DEFAULT 1 COMMENT '是否开放即时文字咨询',
  `consult_fee` DECIMAL(10,2) NOT NULL DEFAULT 39.00 COMMENT '单次即时咨询费',
  `consult_valid_hours` INT NOT NULL DEFAULT 72 COMMENT '支付后可发送消息时长',
  `consult_response_minutes` INT NOT NULL DEFAULT 30 COMMENT '承诺首响分钟数',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_temple_code` (`temple_code`),
  KEY `idx_belief_code` (`belief_code`),
  CONSTRAINT `fk_master_temple` FOREIGN KEY (`temple_code`) REFERENCES `temple` (`code`)
    ON UPDATE CASCADE ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='法师表';

INSERT INTO `master` (`code`,`dharma_name`,`lay_name`,`temple_code`,`position`,`belief_code`,`sect`,`type`,`auth_status`,`shelf_status`,`platform_status`,`specialties`,`avatar`,`rating`,`consult_enabled`,`consult_fee`,`consult_valid_hours`,`consult_response_minutes`) VALUES
('M001','明觉法师（演示）','林知远','T001','客堂法师','han_buddhism','禅宗','佛教','已认证','on_shelf','normal','禅修入门,佛教文化,祈愿礼仪','https://101.96.228.71/objects/askxuan/temp/20260813174243_M001.jpg',4.90,1,39.00,72,30),
('M002','玄和道长（演示）','赵清远','T002','经师','daoism','全真派','道教','已认证','on_shelf','normal','道教文化,科仪讲解,养生导引','https://101.96.228.71/objects/askxuan/temp/20260813174246_M002.jpg',4.80,1,49.00,72,30),
('M003','延澄法师（演示）','周安行','T003','禅修讲师','han_buddhism','禅宗','佛教','已认证','on_shelf','normal','禅修指导,少林文化,静心课程','https://101.96.228.71/objects/askxuan/temp/20260813174238_M003.jpg',4.80,1,39.00,72,30),
('M004','嘉措讲师（演示）','','T004','文化讲师','tibetan_buddhism','各派共尊','佛教','已认证','on_shelf','normal','藏传佛教文化,寺院历史,祈愿礼仪','https://101.96.228.71/objects/askxuan/temp/20260813174249_M004.jpg',4.90,1,59.00,72,45),
('M005','慧闻法师（演示）','孙明远','T005','客堂法师','han_buddhism','禅宗','佛教','待审核','off_shelf','normal','观音文化,佛教礼仪,静心交流','https://101.96.228.71/objects/askxuan/temp/20260813174250_M005.jpg',4.50,0,39.00,72,30),
('M006','守一道长（演示）','张云舟','T006','经师','daoism','武当道教','道教','已认证','on_shelf','normal','武当文化,太极养生,道教礼仪','https://101.96.228.71/objects/askxuan/temp/20260813174248_M006.jpg',4.70,1,49.00,72,30),
('M007','行愿法师（演示）','吴善行','T007','客堂法师','han_buddhism','地藏法门','佛教','已认证','on_shelf','normal','地藏文化,佛教礼仪,静心交流','https://101.96.228.71/objects/askxuan/temp/20260813173804_M007.png',4.70,1,39.00,72,30),
('M008','嘉木扬讲师（演示）','','T008','文化讲师','tibetan_buddhism','格鲁派','佛教','已认证','on_shelf','normal','藏传佛教文化,建筑讲解,祈愿礼仪','https://101.96.228.71/objects/askxuan/temp/20260813173803_M008.png',4.70,1,59.00,72,45),
('M009','静虚道长（演示）','陈守静','T009','经师','daoism','正一派','道教','已认证','on_shelf','normal','青城道教文化,养生导引,礼仪讲解','https://101.96.228.71/objects/askxuan/temp/20260813173803_M009.png',4.60,1,49.00,72,30),
('M010','林怀恩讲师（演示）','林怀恩','T010','文化讲师','folk','妈祖信俗','民间信仰','已认证','on_shelf','normal','妈祖文化,民俗礼仪,海洋文化','https://101.96.228.71/objects/askxuan/temp/20260813173807_M010.jpg',4.80,1,39.00,72,30);

-- ----------------------------
-- 3. 服务类型表 service_type（数据字典第3节，用户端服务）
-- ----------------------------
DROP TABLE IF EXISTS `service_type`;
CREATE TABLE `service_type` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(16) NOT NULL COMMENT '服务编码 S001~S013',
  `name` VARCHAR(64) NOT NULL COMMENT '服务名称',
  `type` VARCHAR(32) NOT NULL COMMENT '类型 法事/供养',
  `price_range` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '默认价格区间',
  `master_codes` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '关联法师编码，逗号分隔',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='服务类型表';

INSERT INTO `service_type` (`code`,`name`,`type`,`price_range`,`master_codes`) VALUES
('S001','祈福','法事','¥100-500','M001,M002,M004,M005'),
('S002','供灯','供养','¥50-300','M001,M003,M004'),
('S003','上香','供养','¥30-200','M001,M003,M004'),
('S004','还愿','法事','¥100-500','M001,M003,M004'),
('S005','超度','法事','¥300-1000','M001,M003,M004'),
('S006','开光','法事','¥168-500','M001,M003'),
('S007','化太岁','法事','¥200-800','M002,M006'),
('S008','求姻缘','祈愿','¥100-500','M001,M005'),
('S009','求财运','祈愿','¥100-800','M002,M006'),
('S010','求事业','祈愿','¥100-600','M003,M006'),
('S011','求风水','咨询','¥200-1000','M002,M006'),
('S012','求健康','祈愿','¥100-600','M001,M004'),
('S013','求学业','祈愿','¥100-500','M003,M005');

-- ----------------------------
-- 4. 加持服务表 extra_service（数据字典第4节，4 项加持，价格精确匹配）
-- ----------------------------
DROP TABLE IF EXISTS `extra_service`;
CREATE TABLE `extra_service` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(16) NOT NULL COMMENT '加持服务编码 E001~E004',
  `name` VARCHAR(64) NOT NULL COMMENT '服务名称',
  `temple_code` VARCHAR(16) NOT NULL COMMENT '寺院编码',
  `master_code` VARCHAR(16) NOT NULL COMMENT '法师编码',
  `price` DECIMAL(10,2) NOT NULL COMMENT '价格（精确匹配）',
  `description` VARCHAR(512) NOT NULL DEFAULT '',
  `status` VARCHAR(32) NOT NULL DEFAULT 'on_shelf' COMMENT 'on_shelf/off_shelf',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_extra_temple` (`temple_code`),
  KEY `idx_extra_master` (`master_code`),
  CONSTRAINT `fk_extra_service_temple` FOREIGN KEY (`temple_code`) REFERENCES `temple` (`code`)
    ON UPDATE CASCADE ON DELETE RESTRICT,
  CONSTRAINT `fk_extra_service_master` FOREIGN KEY (`master_code`) REFERENCES `master` (`code`)
    ON UPDATE CASCADE ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='DIY加持服务表';

INSERT INTO `extra_service` (`code`,`name`,`temple_code`,`master_code`,`price`,`description`) VALUES
('E001','灵隐寺·祈愿加持','T001','M001',168.00,'明觉法师（演示）提供线上祈愿礼仪服务'),
('E002','北京白云观·道教文化祈愿','T002','M002',128.00,'玄和道长（演示）提供道教文化与祈愿礼仪服务'),
('E003','嵩山少林寺·禅修祈愿','T003','M003',198.00,'延澄法师（演示）提供禅修文化与祈愿服务'),
('E004','大昭寺·文化祈愿','T004','M004',268.00,'嘉措讲师（演示）提供藏传佛教文化与祈愿礼仪讲解');

-- ----------------------------
-- 5. 材料表 material（东方材料目录；商城管理台统一维护）
-- ----------------------------
DROP TABLE IF EXISTS `material`;
CREATE TABLE `material` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(64) NOT NULL COMMENT '材料名称',
  `spec` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '规格',
  `unit_price` DECIMAL(10,2) NOT NULL COMMENT '单价',
  `unit` VARCHAR(16) NOT NULL DEFAULT '颗' COMMENT '单位',
  `category` VARCHAR(32) NOT NULL DEFAULT 'main_bead' COMMENT '材料分类',
  `five_elements` VARCHAR(16) NOT NULL DEFAULT '' COMMENT '五行属性',
  `material_type` VARCHAR(32) NOT NULL DEFAULT 'gemstone' COMMENT '材质大类',
  `shape` VARCHAR(32) NOT NULL DEFAULT 'round' COMMENT '珠型/配件造型',
  `diameter_mm` DECIMAL(5,2) NOT NULL DEFAULT 10.00 COMMENT '渲染直径毫米',
  `color_hex` VARCHAR(16) NOT NULL DEFAULT '#8A6E4A' COMMENT '渲染主色',
  `texture_key` VARCHAR(32) NOT NULL DEFAULT 'plain' COMMENT '纹理标识',
  `finish` VARCHAR(32) NOT NULL DEFAULT 'polished' COMMENT '表面工艺',
  `translucency` DECIMAL(4,3) NOT NULL DEFAULT 0.000 COMMENT '通透度0~1',
  `image` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '材料图片',
  `render_assets` TEXT NULL COMMENT 'DIY摄影裁切与PBR素材配置',
  `stock` INT NOT NULL DEFAULT 0 COMMENT '库存',
  `status` VARCHAR(32) NOT NULL DEFAULT 'on_shelf' COMMENT '状态：on_shelf/off_shelf',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_name_spec` (`name`,`spec`),
  KEY `idx_category_status` (`category`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='DIY手串材料表';

INSERT INTO `material` (`name`,`spec`,`unit_price`,`unit`,`category`,`five_elements`,`material_type`,`shape`,`diameter_mm`,`color_hex`,`texture_key`,`finish`,`translucency`,`image`,`stock`,`status`) VALUES
('小叶紫檀圆珠','10mm',28.00,'颗','main_bead','wood','wood','round',10,'#6B2727','wood_grain','polished',0.00,'/assets/materials/rosewood.jpg',500,'on_shelf'),
('星月菩提','10mm',18.00,'颗','main_bead','wood','seed','round',10,'#D8C99F','bodhi','natural',0.00,'/assets/materials/bodhi.jpg',500,'on_shelf'),
('凤眼菩提','10mm',22.00,'颗','main_bead','wood','seed','round',10,'#9C6B42','bodhi','natural',0.00,'/assets/materials/rudraksha.jpg',500,'on_shelf'),
('白玉','8mm',35.00,'颗','main_bead','earth','jade','round',8,'#E7E4D7','jade_cloud','polished',0.28,'/assets/materials/jade.jpg',300,'on_shelf'),
('青金石','10mm',25.00,'颗','main_bead','water','gemstone','round',10,'#234B91','lapis','polished',0.05,'/assets/materials/lapis.jpg',300,'on_shelf'),
('南红玛瑙','8mm',32.00,'颗','main_bead','fire','gemstone','round',8,'#B93631','agate','polished',0.22,'/assets/materials/agate.jpg',300,'on_shelf'),
('蜜蜡','10mm',45.00,'颗','main_bead','earth','organic','round',10,'#D99518','amber','polished',0.42,'/assets/materials/amber.jpg',260,'on_shelf'),
('黑曜石','10mm',12.00,'颗','main_bead','water','gemstone','round',10,'#202726','obsidian','polished',0.02,'/assets/materials/obsidian.jpg',500,'on_shelf'),
('藏银三通','10mm',48.00,'个','three_way','metal','metal','three_way',10,'#AEB8BA','metal','brushed',0.00,'/assets/materials/silver-three-way.jpg',120,'on_shelf'),
('蜜蜡佛头','12mm',68.00,'个','buddha_head','earth','organic','buddha_head',12,'#D99518','amber','carved',0.36,'/assets/materials/amber-head.jpg',120,'on_shelf'),
('花丝莲花吊坠','15mm',20.00,'个','pendant','metal','metal','pendant',15,'#C7A45A','metal','carved',0.00,'/assets/materials/lotus-pendant.jpg',200,'on_shelf'),
('白水晶隔片','6mm',2.50,'颗','spacer','water','crystal','disc',6,'#E8F1F4','crystal','faceted',0.82,'/assets/materials/crystal-spacer.jpg',1000,'on_shelf'),
('流苏配饰','',28.00,'个','tassel','fire','textile','tassel',14,'#A92F35','silk','woven',0.00,'/assets/materials/tassel.jpg',180,'on_shelf'),
('弹力绳','',2.00,'根','cord','wood','cord','cord',0,'#8B6B4A','cord','woven',0.00,'/assets/materials/cord.jpg',1000,'on_shelf'),
('东陵玉','8mm',6.00,'颗','main_bead','wood','jade','round',8,'#5D936C','jade_cloud','polished',0.24,'',600,'on_shelf'),
('和田青白玉','8mm',42.00,'颗','main_bead','metal','jade','round',8,'#DCE2D5','jade_cloud','polished',0.30,'',260,'on_shelf'),
('岫玉','10mm',8.00,'颗','main_bead','wood','jade','round',10,'#91AD75','jade_cloud','polished',0.32,'',500,'on_shelf'),
('紫水晶','8mm',12.00,'颗','main_bead','fire','crystal','round',8,'#79579E','crystal','faceted',0.58,'',500,'on_shelf'),
('茶晶','10mm',16.00,'颗','main_bead','earth','crystal','round',10,'#725546','crystal','polished',0.48,'',400,'on_shelf'),
('粉晶','8mm',10.00,'颗','main_bead','fire','crystal','round',8,'#D98FA1','crystal','polished',0.54,'',600,'on_shelf'),
('海蓝宝','8mm',38.00,'颗','main_bead','water','gemstone','faceted',8,'#77ACC4','crystal','faceted',0.66,'',220,'on_shelf'),
('黄水晶切面珠','8mm',22.00,'颗','main_bead','earth','crystal','faceted',8,'#D6A42C','crystal','faceted',0.62,'',320,'on_shelf'),
('虎眼石','10mm',9.00,'颗','main_bead','earth','gemstone','round',10,'#A36C22','tiger_eye','polished',0.08,'',500,'on_shelf'),
('绿松石工艺珠','10mm',35.00,'颗','main_bead','wood','gemstone','round',10,'#4B9B93','turquoise','polished',0.03,'',240,'on_shelf'),
('仿古工艺天珠','12x30mm',88.00,'颗','main_bead','earth','ceramic','barrel',12,'#5A3727','dzi','matte',0.00,'',120,'on_shelf'),
('朱砂工艺珠','8mm',10.00,'颗','main_bead','fire','ceramic','round',8,'#A92F35','cinnabar','matte',0.00,'',500,'on_shelf'),
('雷击枣木','10mm',18.00,'颗','main_bead','wood','wood','round',10,'#6E4429','wood_grain','natural',0.00,'',260,'on_shelf'),
('桃木','10mm',4.00,'颗','main_bead','wood','wood','round',10,'#B06E52','wood_grain','natural',0.00,'',800,'on_shelf'),
('崖柏','10mm',8.00,'颗','main_bead','wood','wood','round',10,'#9A6038','wood_grain','polished',0.00,'',500,'on_shelf'),
('沉香木','8mm',30.00,'颗','main_bead','wood','wood','round',8,'#4B3428','wood_grain','natural',0.00,'',180,'on_shelf'),
('金刚菩提','12mm',12.00,'颗','main_bead','wood','seed','round',12,'#74462D','seed','natural',0.00,'',400,'on_shelf'),
('椰蒂','8mm',5.00,'颗','main_bead','water','seed','disc',8,'#302722','seed','polished',0.00,'',700,'on_shelf'),
('青花瓷珠','10mm',15.00,'颗','main_bead','water','ceramic','round',10,'#E8E5DA','porcelain','glazed',0.04,'',360,'on_shelf'),
('景泰蓝掐丝珠','10mm',26.00,'颗','main_bead','metal','metal','round',10,'#276C79','cloisonne','polished',0.00,'',240,'on_shelf'),
('莲花琉璃珠','10mm',16.00,'颗','main_bead','fire','glass','round',10,'#A85672','glass','carved',0.55,'',360,'on_shelf'),
('铜鎏金隔片','6mm',3.00,'颗','spacer','metal','metal','disc',6,'#B98532','metal','brushed',0.00,'',800,'on_shelf'),
('祥云银色隔片','6mm',6.00,'颗','spacer','metal','metal','disc',6,'#B9C2C4','metal','carved',0.00,'',600,'on_shelf'),
('绿松石三通','14mm',78.00,'个','three_way','wood','gemstone','three_way',14,'#4B9B93','turquoise','carved',0.02,'',100,'on_shelf'),
('檀木佛头','12mm',28.00,'个','buddha_head','wood','wood','buddha_head',12,'#6B372B','wood_grain','carved',0.00,'',200,'on_shelf'),
('朱砂葫芦吊坠','18mm',38.00,'个','pendant','fire','ceramic','pendant',18,'#A92F35','cinnabar','carved',0.00,'',160,'on_shelf'),
('和田玉平安扣','18mm',120.00,'个','pendant','earth','jade','pendant',18,'#E0E3D4','jade_cloud','polished',0.28,'',80,'on_shelf'),
('木鱼小吊坠','15mm',18.00,'个','pendant','wood','wood','pendant',15,'#895436','wood_grain','carved',0.00,'',220,'on_shelf'),
('中国结流苏','',28.00,'个','tassel','fire','textile','tassel',14,'#B52F39','silk','woven',0.00,'',260,'on_shelf'),
('五色编绳','',5.00,'根','cord','earth','cord','cord',0,'#A35B43','cord','woven',0.00,'',900,'on_shelf'),
('玉线','',2.00,'根','cord','wood','cord','cord',0,'#DDD7C9','cord','woven',0.00,'',1200,'on_shelf');

-- ----------------------------
-- 6. 用户表 user
-- ----------------------------
DROP TABLE IF EXISTS `user`;
CREATE TABLE `user` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `mobile` VARCHAR(20) NOT NULL COMMENT '手机号',
  `password` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '密码（bcrypt）',
  `nickname` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '昵称',
  `avatar` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像',
  `gender` VARCHAR(16) NOT NULL DEFAULT 'unknown' COMMENT '性别',
  `birthday` DATE DEFAULT NULL COMMENT '生日',
  `region` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '所在地',
  `bio` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '简介',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '1正常 0禁用',
  `authz_version` BIGINT UNSIGNED NOT NULL DEFAULT 0,
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_mobile` (`mobile`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

-- mock 用户（密码明文 123456，联调阶段使用；生产环境应存 bcrypt）
INSERT INTO `user` (`mobile`,`password`,`nickname`,`avatar`,`gender`,`region`,`bio`) VALUES
('13800138000','123456','善信居士','','male','浙江杭州','心向菩提，常诵心经。'),
('13800138001','123456','明觉法师（演示）','https://101.96.228.71/objects/askxuan/temp/20260813174243_M001.jpg','male','浙江杭州','虚构演示人物，灵隐寺客堂法师。'),
('13800138002','123456','平台管理员','/assets/master-avatar-qingfeng.jpg','unknown','北京','');

-- ----------------------------
-- 7. 预约订单表 booking（数据字典第7节状态流转）
-- ----------------------------
DROP TABLE IF EXISTS `booking`;
CREATE TABLE `booking` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `booking_no` VARCHAR(32) NOT NULL COMMENT '预约单号 B20260630001',
	`request_id` VARCHAR(64) DEFAULT NULL COMMENT '客户端幂等请求号',
  `user_id` BIGINT NOT NULL COMMENT '用户ID',
  `temple_code` VARCHAR(16) NOT NULL COMMENT '寺院编码',
	`temple_name` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '寺院名称快照',
  `master_code` VARCHAR(16) NOT NULL COMMENT '法师编码',
	`master_name` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '法师名称快照',
  `service_code` VARCHAR(16) NOT NULL COMMENT '服务编码',
	`service_name` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '服务名称快照',
  `booking_date` DATE NOT NULL COMMENT '预约日期',
	`slot_code` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '结构化时段编码',
  `time_slot` VARCHAR(32) NOT NULL COMMENT '时段',
	`service_fee` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '服务端服务费快照',
  `merit_money` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '功德金',
  `merit_money_tier` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '功德金档位',
	`total_fee` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '服务费加功德金',
	`price_snapshot` JSON DEFAULT NULL COMMENT '不可变计价快照',
	`payment_no` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '支付单号',
	`payment_channel` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '支付渠道',
	`payment_status` VARCHAR(32) NOT NULL DEFAULT 'legacy' COMMENT 'legacy/pending/success/failed',
	`payment_expire_time` DATETIME DEFAULT NULL COMMENT '支付过期时间',
	`slot_reserved` TINYINT NOT NULL DEFAULT 0 COMMENT '时段是否仍占位',
	`status` VARCHAR(32) NOT NULL DEFAULT 'pending' COMMENT 'pending_payment/pending/confirmed/in_progress/completed/cancelled/reviewed',
  `note` VARCHAR(512) NOT NULL DEFAULT '' COMMENT '备注',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_booking_no` (`booking_no`),
	UNIQUE KEY `uk_booking_request` (`user_id`,`request_id`),
  KEY `idx_user` (`user_id`),
	KEY `idx_status` (`status`),
	KEY `idx_payment_status` (`payment_status`,`payment_expire_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='预约订单表';

INSERT INTO `booking` (`booking_no`,`user_id`,`temple_code`,`master_code`,`service_code`,`booking_date`,`time_slot`,`merit_money`,`merit_money_tier`,`status`,`note`,`create_time`) VALUES
('B20260630001',1,'T001','M001','S001','2026-07-05','09:00-10:00',200.00,'大额','pending','为家人祈求平安健康。','2026-06-30 08:30:00'),
('B20260628002',2,'T003','M003','S005','2026-07-02','14:00-15:30',500.00,'不限额','confirmed','为先人超度往生，请法师主持法事。','2026-06-28 16:20:00'),
('B20260615003',1,'T002','M002','S007','2026-06-20','10:00-11:00',100.00,'中额','completed','本命年化太岁，祈求流年顺利。','2026-06-15 19:45:00');

UPDATE `booking`
SET `total_fee` = `merit_money`, `payment_status` = 'legacy'
WHERE `payment_status` = 'legacy';

-- ----------------------------
-- 8. 站内消息表 message
-- ----------------------------
DROP TABLE IF EXISTS `message`;
CREATE TABLE `message` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` VARCHAR(32) NOT NULL COMMENT '接收用户ID',
  `title` VARCHAR(128) NOT NULL COMMENT '标题',
  `content` VARCHAR(512) NOT NULL COMMENT '内容',
  `biz_type` VARCHAR(32) NOT NULL DEFAULT 'booking' COMMENT '业务类型',
  `biz_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '关联业务ID',
  `is_read` TINYINT NOT NULL DEFAULT 0 COMMENT '0未读 1已读',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_user_read` (`user_id`,`is_read`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='站内消息表';

INSERT INTO `message` (`user_id`,`title`,`content`,`biz_type`,`biz_id`,`is_read`,`create_time`) VALUES
('1','预约已创建','您的预约（灵隐寺·祈福）已提交，请等待寺院确认。','booking','B20260630001',0,'2026-06-30 08:30:05'),
('2','预约已确认','您的预约（少林寺·超度）已被寺院确认，请按时到达。','booking','B20260628002',0,'2026-06-28 17:00:00'),
('1','预约已完成','您的预约（白云观·化太岁）已完成，感谢您的功德。','booking','B20260615003',1,'2026-06-20 11:30:00');

-- ----------------------------
-- 9. 功德金档位表 merit_money_tier（数据字典第6节）
-- ----------------------------
DROP TABLE IF EXISTS `merit_money_tier`;
CREATE TABLE `merit_money_tier` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `tier` VARCHAR(32) NOT NULL COMMENT '档位名称',
  `amount` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '金额（-1 表示不限额）',
  `description` VARCHAR(128) NOT NULL DEFAULT '',
  `sort` INT NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tier` (`tier`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='功德金档位表';

INSERT INTO `merit_money_tier` (`tier`,`amount`,`description`,`sort`) VALUES
('随喜',0.00,'随喜功德，不限金额',1),
('小额',50.00,'小额功德金',2),
('中额',100.00,'中额功德金',3),
('大额',200.00,'大额功德金',4),
('不限额',-1.00,'自定义输入金额',5);

-- ============================================================
-- 以下为各业务域分库表（依据 backend-overview.md §4 分库策略）
-- 现有 9 张 MVP-1 核心表保留在默认 askxuan 库；新增表按域独立建库。
-- 字段定义来源：各服务 internal/model/*.go Go 结构体
-- ============================================================

-- ============================================================
-- 一、认证域 askxuan_auth（admin_account/role/permission/role_permission）
-- ============================================================
CREATE DATABASE IF NOT EXISTS `askxuan_auth` DEFAULT CHARACTER SET utf8mb4;
USE `askxuan_auth`;

CREATE TABLE IF NOT EXISTS `admin_account` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `account` VARCHAR(64) NOT NULL COMMENT '登录账号',
  `password` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '密码（bcrypt）',
  `name` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '姓名',
  `role_id` BIGINT NOT NULL DEFAULT 0 COMMENT '角色ID',
  `temple_id` VARCHAR(16) NOT NULL DEFAULT '' COMMENT '所属寺院编码',
  `master_id` VARCHAR(16) NOT NULL DEFAULT '' COMMENT '所属法师编码',
  `shop_id` BIGINT NOT NULL DEFAULT 0 COMMENT '所属商铺ID',
  `status` VARCHAR(32) NOT NULL DEFAULT 'enabled' COMMENT 'enabled/disabled',
  `platform_disabled` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '平台独立停用，不被本人激活或寺院恢复覆盖',
  `last_login_time` DATETIME DEFAULT NULL COMMENT '最后登录时间',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_account` (`account`),
  KEY `idx_role` (`role_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='管理台账号';

INSERT INTO `admin_account` (`id`,`account`,`password`,`name`,`role_id`,`temple_id`,`master_id`,`status`,`create_time`) VALUES
(1,'admin','123456','平台超管',1,'','','enabled','2026-07-01 00:00:00'),
(2,'lingyin_admin','123456','灵隐寺管理员',2,'T001','','enabled','2026-07-01 00:00:00'),
(3,'zhihai','123456','明觉法师（演示）',3,'T001','M001','enabled','2026-07-01 00:00:00'),
(4,'baiyun_admin','123456','白云观管理员',2,'T002','','enabled','2026-07-01 00:00:00'),
(5,'shaolin_admin','123456','少林寺管理员',2,'T003','','enabled','2026-08-13 00:00:00'),
(6,'dazhao_admin','123456','大昭寺管理员',2,'T004','','enabled','2026-08-13 00:00:00'),
(7,'putuo_admin','123456','普济禅寺管理员',2,'T005','','disabled','2026-08-13 00:00:00'),
(8,'wudang_admin','123456','武当山紫霄宫管理员',2,'T006','','enabled','2026-08-13 00:00:00'),
(9,'jiuhua_admin','123456','九华山化城寺管理员',2,'T007','','enabled','2026-08-13 00:00:00'),
(10,'yonghe_admin','123456','雍和宫管理员',2,'T008','','enabled','2026-08-13 00:00:00'),
(11,'qingcheng_admin','123456','青城山天师洞管理员',2,'T009','','enabled','2026-08-13 00:00:00'),
(12,'mazu_admin','123456','湄洲妈祖祖庙管理员',2,'T010','','enabled','2026-08-13 00:00:00'),
(13,'xuanhe','123456','玄和道长（演示）',3,'T002','M002','enabled','2026-08-13 00:00:00'),
(14,'yancheng','123456','延澄法师（演示）',3,'T003','M003','enabled','2026-08-13 00:00:00'),
(15,'jiacuo','123456','嘉措讲师（演示）',3,'T004','M004','enabled','2026-08-13 00:00:00'),
(16,'huiwen','123456','慧闻法师（演示）',3,'T005','M005','disabled','2026-08-13 00:00:00'),
(17,'shouyi','123456','守一道长（演示）',3,'T006','M006','enabled','2026-08-13 00:00:00'),
(18,'xingyuan','123456','行愿法师（演示）',3,'T007','M007','enabled','2026-08-13 00:00:00'),
(19,'jiamuyang','123456','嘉木扬讲师（演示）',3,'T008','M008','enabled','2026-08-13 00:00:00'),
(20,'jingxu','123456','静虚道长（演示）',3,'T009','M009','enabled','2026-08-13 00:00:00'),
(21,'huaien','123456','林怀恩讲师（演示）',3,'T010','M010','enabled','2026-08-13 00:00:00');

CREATE TABLE IF NOT EXISTS `role` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(64) NOT NULL COMMENT '角色名称',
  `code` VARCHAR(64) NOT NULL COMMENT '角色编码',
  `description` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '描述',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='角色表';

INSERT INTO `role` (`id`,`name`,`code`,`description`,`create_time`) VALUES
(1,'平台超管','platform_super','全平台运营管理','2026-07-01 00:00:00'),
(2,'寺院管理员','temple_admin','管理本寺院信息/法师/服务/预约','2026-07-01 00:00:00'),
(3,'法师','master','管理个人日程/预约/加持任务','2026-07-01 00:00:00'),
(4,'商城运营','shop_admin','管理商品/DIY订单/材料库','2026-07-01 00:00:00'),
(5,'平台客服','platform_service','处理投诉/咨询/举报','2026-07-01 00:00:00');

CREATE TABLE IF NOT EXISTS `permission` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(64) NOT NULL COMMENT '权限编码',
  `name` VARCHAR(64) NOT NULL COMMENT '权限名称',
  `resource` VARCHAR(64) NOT NULL COMMENT '资源',
  `action` VARCHAR(32) NOT NULL COMMENT '动作',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='权限表';

INSERT INTO `permission` (`id`,`code`,`name`,`resource`,`action`) VALUES
(1,'temple:read','查看寺院','temple','read'),
(2,'temple:update','编辑寺院','temple','update'),
(3,'master:read','查看法师','master','read'),
(4,'master:create','添加法师','master','create'),
(5,'booking:read','查看预约','booking','read'),
(6,'booking:confirm','确认预约','booking','update'),
(7,'blessing:assign','分配加持任务','blessing','update'),
(8,'blessing:process','处理加持任务','blessing','update'),
(9,'user:ban','封禁用户','user','update'),
(10,'audit:review','审核操作','audit','update');

CREATE TABLE IF NOT EXISTS `role_permission` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `role_id` BIGINT NOT NULL,
  `permission_id` BIGINT NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_role_perm` (`role_id`,`permission_id`),
  KEY `idx_permission` (`permission_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='角色权限关联表';

INSERT INTO `role_permission` (`role_id`,`permission_id`) VALUES
(1,1),(1,2),(1,3),(1,4),(1,5),(1,6),(1,7),(1,8),(1,9),(1,10),
(2,1),(2,2),(2,3),(2,4),(2,5),(2,6),(2,7),
(3,8);

-- ============================================================
-- 二、用户域 askxuan_user（user/user_address/user_profile）
-- ============================================================
CREATE DATABASE IF NOT EXISTS `askxuan_user` DEFAULT CHARACTER SET utf8mb4;
USE `askxuan_user`;

CREATE TABLE IF NOT EXISTS `user` LIKE `askxuan`.`user`;
INSERT IGNORE INTO `user` SELECT * FROM `askxuan`.`user`;

CREATE TABLE IF NOT EXISTS `user_address` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT NOT NULL COMMENT '用户ID',
  `name` VARCHAR(64) NOT NULL COMMENT '收货人',
  `phone` VARCHAR(20) NOT NULL COMMENT '手机号',
  `province` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '省',
  `city` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '市',
  `district` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '区',
  `detail` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '详细地址',
  `is_default` TINYINT NOT NULL DEFAULT 0 COMMENT '0否 1是',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户收货地址';

INSERT INTO `user_address` (`user_id`,`name`,`phone`,`province`,`city`,`district`,`detail`,`is_default`,`create_time`) VALUES
(1,'善信居士','13800138000','浙江省','杭州市','西湖区','灵隐路法云弄1号',1,'2026-06-30 10:00:00');

CREATE TABLE IF NOT EXISTS `user_profile` (
  `user_id` BIGINT NOT NULL COMMENT '用户ID',
  `preference_tags` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '偏好标签，逗号分隔',
  `total_orders` INT NOT NULL DEFAULT 0 COMMENT '累计订单数',
  `total_spent` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '累计消费',
  `last_active_time` DATETIME DEFAULT NULL COMMENT '最后活跃时间',
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户画像';

INSERT INTO `user_profile` (`user_id`,`preference_tags`,`total_orders`,`total_spent`,`last_active_time`) VALUES
(1,'祈福,开光',3,600.00,'2026-06-30 18:00:00'),
(2,'',0,0.00,'2026-06-30 18:00:00'),
(3,'',0,0.00,'2026-06-30 18:00:00');

-- ============================================================
-- 三、寺院域 askxuan_temple（temple_image/temple_admin/temple_audit/temple_service/service_schedule）
-- ============================================================
CREATE DATABASE IF NOT EXISTS `askxuan_temple` DEFAULT CHARACTER SET utf8mb4;
USE `askxuan_temple`;

-- 核心寺院、服务类型与流派资料由默认库同步到寺院服务分库。
-- CREATE TABLE ... LIKE 不复制外键，避免分库初始化依赖默认库约束。
CREATE TABLE IF NOT EXISTS `temple` LIKE `askxuan`.`temple`;
INSERT IGNORE INTO `temple` (`id`,`code`,`name`,`region`,`type`,`sect`,`status`,`auth_status`,`platform_status`,`shelf_status`,`recommended`,`state_version`,`address`,`cover_image`,`rating`,`description`,`create_time`,`update_time`)
SELECT `id`,`code`,`name`,`region`,`type`,`sect`,`status`,`auth_status`,`platform_status`,`shelf_status`,`recommended`,`state_version`,`address`,`cover_image`,`rating`,`description`,`create_time`,`update_time` FROM `askxuan`.`temple`;
CREATE TABLE IF NOT EXISTS `service_type` LIKE `askxuan`.`service_type`;
INSERT IGNORE INTO `service_type` SELECT * FROM `askxuan`.`service_type`;
CREATE TABLE IF NOT EXISTS `belief_profile` LIKE `askxuan`.`belief_profile`;
INSERT IGNORE INTO `belief_profile` SELECT * FROM `askxuan`.`belief_profile`;

CREATE TABLE IF NOT EXISTS `temple_image` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `temple_code` VARCHAR(16) NOT NULL COMMENT '寺院编码',
  `url` VARCHAR(500) NOT NULL COMMENT '图片URL',
  `type` VARCHAR(32) NOT NULL DEFAULT 'detail' COMMENT 'cover/detail/hero',
  `sort` INT NOT NULL DEFAULT 0 COMMENT '排序',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_temple` (`temple_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='寺院图片';

INSERT INTO `temple_image` (`temple_code`,`url`,`type`,`sort`,`create_time`) VALUES
('T001','https://101.96.228.71/objects/askxuan/temp/20260813173807_T001.jpg','cover',0,'2026-08-13 10:00:00'),
('T002','https://101.96.228.71/objects/askxuan/temp/20260813173756_T002.jpg','cover',0,'2026-08-13 10:00:00'),
('T003','https://101.96.228.71/objects/askxuan/temp/20260813174105_T003.jpg','cover',0,'2026-08-13 10:00:00'),
('T004','https://101.96.228.71/objects/askxuan/temp/20260813173802_T004.jpg','cover',0,'2026-08-13 10:00:00'),
('T005','https://101.96.228.71/objects/askxuan/temp/20260813173810_T005.jpg','cover',0,'2026-08-13 10:00:00'),
('T006','https://101.96.228.71/objects/askxuan/temp/20260813173804_T006.jpg','cover',0,'2026-08-13 10:00:00'),
('T007','https://101.96.228.71/objects/askxuan/temp/20260813173807_T007.jpg','cover',0,'2026-08-13 10:00:00'),
('T008','https://101.96.228.71/objects/askxuan/temp/20260813173803_T008.jpg','cover',0,'2026-08-13 10:00:00'),
('T009','https://101.96.228.71/objects/askxuan/temp/20260813174114_T009.jpg','cover',0,'2026-08-13 10:00:00'),
('T010','https://101.96.228.71/objects/askxuan/temp/20260813173801_T010.jpg','cover',0,'2026-08-13 10:00:00');

CREATE TABLE IF NOT EXISTS `temple_cover_source` (
  `temple_code` VARCHAR(16) NOT NULL,
  `image_url` VARCHAR(500) NOT NULL,
  `source_url` VARCHAR(500) NOT NULL,
  `attribution` VARCHAR(255) NOT NULL DEFAULT '',
  `license_name` VARCHAR(64) NOT NULL DEFAULT '',
  `license_url` VARCHAR(500) NOT NULL DEFAULT '',
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`temple_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='寺院封面实景照片来源与许可';

INSERT INTO `temple_cover_source` (`temple_code`,`image_url`,`source_url`,`attribution`,`license_name`,`license_url`) VALUES
('T001','https://101.96.228.71/objects/askxuan/temp/20260813173807_T001.jpg','https://commons.wikimedia.org/wiki/File:Blubb_(10595970686).jpg','Ludger Heide','CC BY-SA 2.0','https://creativecommons.org/licenses/by-sa/2.0'),
('T002','https://101.96.228.71/objects/askxuan/temp/20260813173756_T002.jpg','https://commons.wikimedia.org/wiki/File:WhiteCloudpic1.jpg','Gene Zhang','CC BY 2.0','https://creativecommons.org/licenses/by/2.0'),
('T003','https://101.96.228.71/objects/askxuan/temp/20260813174105_T003.jpg','https://commons.wikimedia.org/wiki/File:20241103_Gate_of_Shaolin_Temple.jpg','Windmemories','CC BY-SA 4.0','https://creativecommons.org/licenses/by-sa/4.0'),
('T004','https://101.96.228.71/objects/askxuan/temp/20260813173802_T004.jpg','https://commons.wikimedia.org/wiki/File:Jokhang_Temple_Lhasa_Tibet_China_%E8%A5%BF%E8%97%8F_%E6%8B%89%E8%90%A8_%E5%A4%A7%E6%98%AD%E5%AF%BA_-_panoramio_(6).jpg','Hiroki Ogawa','CC BY 3.0','https://creativecommons.org/licenses/by/3.0'),
('T005','https://101.96.228.71/objects/askxuan/temp/20260813173810_T005.jpg','https://commons.wikimedia.org/wiki/File:Puji_Temple,_Putuo,_2019-05-11_20.jpg','Siyuwj','CC BY-SA 4.0','https://creativecommons.org/licenses/by-sa/4.0'),
('T006','https://101.96.228.71/objects/askxuan/temp/20260813173804_T006.jpg','https://commons.wikimedia.org/wiki/File:%E7%B4%AB%E9%9C%84%E5%AE%AB.jpg','gongfu_king','CC BY-SA 2.0','https://creativecommons.org/licenses/by-sa/2.0'),
('T007','https://101.96.228.71/objects/askxuan/temp/20260813173807_T007.jpg','https://commons.wikimedia.org/wiki/File:Huacheng_Temple_04.jpg','WQL','CC0','https://creativecommons.org/publicdomain/zero/1.0/'),
('T008','https://101.96.228.71/objects/askxuan/temp/20260813173803_T008.jpg','https://commons.wikimedia.org/wiki/File:Yonghe_Temple,_Beijing.JPG','Regina800809','CC BY-SA 3.0','https://creativecommons.org/licenses/by-sa/3.0'),
('T009','https://101.96.228.71/objects/askxuan/temp/20260813174114_T009.jpg','https://commons.wikimedia.org/wiki/File:%E9%9D%92%E5%9F%8E%E5%B1%B1%E5%A4%A9%E5%B8%88%E6%B4%9E-%E3%80%8C%E5%8F%A4%E5%B8%B8%E9%81%93%E8%A7%82%E3%80%8D%E9%97%A8%E6%A5%BC.jpg','Kcx36','CC BY-SA 4.0','https://creativecommons.org/licenses/by-sa/4.0'),
('T010','https://101.96.228.71/objects/askxuan/temp/20260813173801_T010.jpg','https://commons.wikimedia.org/wiki/File:%E7%A5%88%E5%B9%B4%E6%9C%9F%E9%97%B4%E7%9A%84%E6%B9%84%E6%B4%B2%E5%A6%88%E7%A5%96%E7%A5%96%E5%BA%993.jpg','向史公哲曰','CC BY-SA 4.0','https://creativecommons.org/licenses/by-sa/4.0');

CREATE TABLE IF NOT EXISTS `temple_admin` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `temple_code` VARCHAR(16) NOT NULL COMMENT '寺院编码',
  `account_id` BIGINT NOT NULL COMMENT '管理台账号ID',
  `role` VARCHAR(32) NOT NULL DEFAULT 'admin' COMMENT 'admin/editor',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_temple_account` (`temple_code`,`account_id`),
  KEY `idx_account` (`account_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='寺院管理员关联';

INSERT INTO `temple_admin` (`temple_code`,`account_id`,`role`,`create_time`) VALUES
('T001',2,'admin','2026-07-01 00:00:00'),
('T002',4,'admin','2026-07-01 00:00:00'),
('T003',5,'admin','2026-08-13 00:00:00'),
('T004',6,'admin','2026-08-13 00:00:00'),
('T005',7,'admin','2026-08-13 00:00:00'),
('T006',8,'admin','2026-08-13 00:00:00'),
('T007',9,'admin','2026-08-13 00:00:00'),
('T008',10,'admin','2026-08-13 00:00:00'),
('T009',11,'admin','2026-08-13 00:00:00'),
('T010',12,'admin','2026-08-13 00:00:00');

CREATE TABLE IF NOT EXISTS `temple_audit` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `temple_code` VARCHAR(16) NOT NULL COMMENT '寺院编码',
  `applicant_name` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '申请人名称',
  `contact_phone` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '联系电话',
  `cert_urls` TEXT COMMENT '资质图片URL，JSON数组',
  `status` VARCHAR(32) NOT NULL DEFAULT 'pending' COMMENT 'pending/first_pass/final_pass/rejected',
  `auditor_id` BIGINT NOT NULL DEFAULT 0 COMMENT '审核人ID',
  `audit_remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '审核备注',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_status` (`status`),
  KEY `idx_temple` (`temple_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='寺院入驻审核';

INSERT INTO `temple_audit` (`temple_code`,`applicant_name`,`contact_phone`,`cert_urls`,`status`,`create_time`) VALUES
('T005','普济禅寺演示运营方','0580-1234567','["/assets/cert-putuoshan-1.jpg"]','pending','2026-06-28 09:00:00');

CREATE TABLE IF NOT EXISTS `temple_service` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `temple_code` VARCHAR(16) NOT NULL COMMENT '寺院编码',
  `service_code` VARCHAR(16) NOT NULL COMMENT '服务类型编码',
  `service_name` VARCHAR(64) NOT NULL COMMENT '服务名称',
  `price` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '寺院定价',
  `time_slots` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '时段，JSON数组',
  `status` VARCHAR(32) NOT NULL DEFAULT 'on_shelf' COMMENT 'on_shelf/off_shelf',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_temple` (`temple_code`),
  KEY `idx_service_code` (`service_code`),
  KEY `idx_status` (`status`),
  UNIQUE KEY `uk_temple_service` (`temple_code`,`service_code`),
  CONSTRAINT `fk_temple_service_temple` FOREIGN KEY (`temple_code`) REFERENCES `temple` (`code`)
    ON UPDATE CASCADE ON DELETE RESTRICT,
  CONSTRAINT `fk_temple_service_type` FOREIGN KEY (`service_code`) REFERENCES `service_type` (`code`)
    ON UPDATE CASCADE ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='寺院自定义服务定价';

CREATE TABLE IF NOT EXISTS `temple_service_slot` (
	`id` BIGINT NOT NULL AUTO_INCREMENT,
	`temple_service_id` BIGINT NOT NULL,
	`slot_code` VARCHAR(32) NOT NULL,
	`label` VARCHAR(64) NOT NULL DEFAULT '',
	`start_time` VARCHAR(5) NOT NULL,
	`end_time` VARCHAR(5) NOT NULL,
	`capacity` INT NOT NULL DEFAULT 10,
	`status` VARCHAR(16) NOT NULL DEFAULT 'enabled',
	`sort` INT NOT NULL DEFAULT 0,
	`participation_mode` VARCHAR(16) NULL,
	`create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	`update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	PRIMARY KEY (`id`),
	UNIQUE KEY `uk_service_slot` (`temple_service_id`,`slot_code`),
	CONSTRAINT `fk_slot_temple_service` FOREIGN KEY (`temple_service_id`) REFERENCES `temple_service` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='寺院服务结构化预约时段';

CREATE TABLE IF NOT EXISTS `temple_service_intent_tag` (
  `temple_service_id` BIGINT NOT NULL COMMENT '寺院服务ID',
  `tag_code` VARCHAR(32) NOT NULL COMMENT '诉求标签编码',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`temple_service_id`,`tag_code`),
  KEY `idx_intent_tag_code` (`tag_code`),
  CONSTRAINT `fk_intent_temple_service` FOREIGN KEY (`temple_service_id`) REFERENCES `temple_service` (`id`)
    ON UPDATE CASCADE ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='寺院服务诉求标签映射';

INSERT INTO `temple_service` (`temple_code`,`service_code`,`service_name`,`price`,`time_slots`,`status`,`create_time`) VALUES
('T001','S001','祈福',200.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T001','S002','供灯',80.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T001','S006','开光',500.00,'["10:00-11:00"]','on_shelf','2026-06-01 10:00:00'),
('T001','S008','求姻缘',260.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T001','S012','求健康',260.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T002','S001','祈福',128.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T002','S003','上香',60.00,'["08:00-11:00","14:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T002','S007','化太岁',300.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T002','S009','求财运',300.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T002','S011','求风水',688.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T003','S001','祈福',200.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T003','S005','超度',500.00,'["14:00-15:30"]','on_shelf','2026-06-01 10:00:00'),
('T003','S006','开光',360.00,'["10:00-11:00"]','on_shelf','2026-06-01 10:00:00'),
('T003','S010','求事业',280.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T003','S013','求学业',220.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T004','S001','祈福',268.00,'["10:00-12:00","15:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T004','S002','供灯',120.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T004','S005','超度',600.00,'["14:00-16:00"]','on_shelf','2026-06-01 10:00:00'),
('T004','S012','求健康',360.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T005','S001','祈福',180.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T005','S002','供灯',80.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T005','S008','求姻缘',260.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T005','S013','求学业',220.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T006','S001','祈福',168.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T006','S003','上香',66.00,'["08:00-11:00","14:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T006','S007','化太岁',388.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T006','S010','求事业',280.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T006','S011','求风水',688.00,'["09:00-12:00","13:00-17:00"]','on_shelf','2026-06-01 10:00:00'),
('T007','S001','平安祈福（演示）',168.00,'["09:00-10:00","14:00-15:00"]','on_shelf','2026-08-13 10:00:00'),
('T007','S002','地藏供灯（演示）',88.00,'["10:00-11:00","15:00-16:00"]','on_shelf','2026-08-13 10:00:00'),
('T007','S005','追思回向（演示）',498.00,'["14:00-15:30"]','on_shelf','2026-08-13 10:00:00'),
('T008','S001','吉祥祈愿（演示）',268.00,'["10:00-11:00","15:00-16:00"]','on_shelf','2026-08-13 10:00:00'),
('T008','S002','长明灯供养（演示）',168.00,'["09:00-10:00","14:00-15:00"]','on_shelf','2026-08-13 10:00:00'),
('T008','S012','健康祈愿（演示）',368.00,'["10:00-11:00"]','on_shelf','2026-08-13 10:00:00'),
('T009','S001','平安祈福（演示）',188.00,'["09:00-10:00","14:00-15:00"]','on_shelf','2026-08-13 10:00:00'),
('T009','S007','顺星化太岁（演示）',388.00,'["10:00-11:30"]','on_shelf','2026-08-13 10:00:00'),
('T009','S011','居家环境咨询（演示）',688.00,'["14:00-15:00","15:30-16:30"]','on_shelf','2026-08-13 10:00:00'),
('T010','S001','妈祖平安祈愿（演示）',128.00,'["09:00-10:00","14:00-15:00"]','on_shelf','2026-08-13 10:00:00'),
('T010','S003','敬香礼仪服务（演示）',68.00,'["08:30-09:30","15:00-16:00"]','on_shelf','2026-08-13 10:00:00'),
('T010','S004','民俗还愿礼仪（演示）',268.00,'["10:00-11:00"]','on_shelf','2026-08-13 10:00:00');

INSERT IGNORE INTO `temple_service_slot`
	(`temple_service_id`,`slot_code`,`label`,`start_time`,`end_time`,`capacity`,`status`,`sort`)
SELECT ts.id,
	CONCAT('slot_', LPAD(j.ord, 2, '0')),
	j.time_range,
	SUBSTRING_INDEX(j.time_range, '-', 1),
	SUBSTRING_INDEX(j.time_range, '-', -1),
	10, 'enabled', j.ord
FROM `temple_service` ts
JOIN JSON_TABLE(ts.time_slots, '$[*]' COLUMNS (
	ord FOR ORDINALITY,
	time_range VARCHAR(32) PATH '$'
)) j
WHERE JSON_VALID(ts.time_slots);

INSERT IGNORE INTO `temple_service_intent_tag` (`temple_service_id`,`tag_code`)
SELECT id, CASE service_code
  WHEN 'S001' THEN 'peace' WHEN 'S002' THEN 'love' WHEN 'S003' THEN 'wealth'
  WHEN 'S005' THEN 'rite' WHEN 'S006' THEN 'career' WHEN 'S007' THEN 'taisui'
  WHEN 'S008' THEN 'love' WHEN 'S009' THEN 'wealth' WHEN 'S010' THEN 'career'
  WHEN 'S011' THEN 'career' WHEN 'S012' THEN 'peace' WHEN 'S013' THEN 'study'
END FROM `temple_service` WHERE service_code IN ('S001','S002','S003','S005','S006','S007','S008','S009','S010','S011','S012','S013');

CREATE TABLE IF NOT EXISTS `service_schedule` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `temple_code` VARCHAR(16) NOT NULL COMMENT '寺院编码',
  `service_id` BIGINT NOT NULL COMMENT '寺院服务ID（temple_service.id）',
  `schedule_date` DATE NOT NULL COMMENT '日期',
  `time_slot` VARCHAR(32) NOT NULL COMMENT '时段',
  `capacity` INT NOT NULL DEFAULT 1 COMMENT '可预约容量',
  `booked_count` INT NOT NULL DEFAULT 0 COMMENT '已预约数',
  `status` VARCHAR(32) NOT NULL DEFAULT 'available' COMMENT 'available/booked/off',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_temple_date` (`temple_code`,`schedule_date`),
  KEY `idx_service` (`service_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='服务时段';

CREATE TABLE IF NOT EXISTS `temple_favorite` (
  `user_id` BIGINT NOT NULL COMMENT '用户ID',
  `temple_code` VARCHAR(16) NOT NULL COMMENT '寺院编码',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`user_id`,`temple_code`),
  KEY `idx_user` (`user_id`,`create_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户收藏寺院';

-- ============================================================
-- 四、法师域 askxuan_master（master_credential/master_schedule/master_audit）
-- ============================================================
CREATE DATABASE IF NOT EXISTS `askxuan_master` DEFAULT CHARACTER SET utf8mb4;
USE `askxuan_master`;

-- 法师服务使用独立数据库，保留默认库数据作为向后兼容副本。
CREATE TABLE IF NOT EXISTS `master` LIKE `askxuan`.`master`;
INSERT IGNORE INTO `master` (`id`,`code`,`dharma_name`,`lay_name`,`temple_code`,`position`,`belief_code`,`sect`,`type`,`auth_status`,`shelf_status`,`platform_status`,`specialties`,`avatar`,`rating`,`consult_enabled`,`consult_fee`,`consult_valid_hours`,`consult_response_minutes`,`create_time`,`update_time`)
SELECT `id`,`code`,`dharma_name`,`lay_name`,`temple_code`,`position`,`belief_code`,`sect`,`type`,`auth_status`,`shelf_status`,`platform_status`,`specialties`,`avatar`,`rating`,`consult_enabled`,`consult_fee`,`consult_valid_hours`,`consult_response_minutes`,`create_time`,`update_time` FROM `askxuan`.`master`;

CREATE TABLE IF NOT EXISTS `master_credential` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `master_code` VARCHAR(16) NOT NULL COMMENT '法师编码',
  `cert_type` VARCHAR(32) NOT NULL COMMENT '证书类型 ordination/identity/title',
  `cert_url` VARCHAR(255) NOT NULL COMMENT '证书图片URL',
  `status` VARCHAR(32) NOT NULL DEFAULT 'pending' COMMENT 'pending/verified/rejected',
  `submit_time` DATETIME DEFAULT NULL COMMENT '提交时间',
  `audit_time` DATETIME DEFAULT NULL COMMENT '审核时间',
  PRIMARY KEY (`id`),
  KEY `idx_master` (`master_code`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='法师资质证书';

INSERT INTO `master_credential` (`master_code`,`cert_type`,`cert_url`,`status`,`submit_time`,`audit_time`) VALUES
('M001','ordination','/assets/cred-m001-1.jpg','verified','2026-06-01 10:00:00','2026-06-02 14:00:00'),
('M002','ordination','/assets/cred-m002-1.jpg','verified','2026-06-01 10:00:00','2026-06-02 14:00:00'),
('M005','ordination','/assets/cred-m005-1.jpg','pending','2026-06-28 09:00:00',NULL);

CREATE TABLE IF NOT EXISTS `master_schedule` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `master_code` VARCHAR(16) NOT NULL COMMENT '法师编码',
  `schedule_date` DATE NOT NULL COMMENT '日期',
  `time_slots` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '时段，JSON数组',
  `status` VARCHAR(32) NOT NULL DEFAULT 'available' COMMENT 'available/booked/off',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_master_date` (`master_code`,`schedule_date`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='法师排班';

INSERT INTO `master_schedule` (`master_code`,`schedule_date`,`time_slots`,`status`,`create_time`) VALUES
('M001','2026-07-05','["09:00-12:00","13:00-17:00"]','available','2026-06-30 10:00:00');

CREATE TABLE IF NOT EXISTS `master_audit` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `master_code` VARCHAR(16) NOT NULL COMMENT '法师编码',
  `temple_code` VARCHAR(16) NOT NULL COMMENT '寺院编码',
  `credential_urls` TEXT COMMENT '资质图片URL，JSON数组',
  `status` VARCHAR(32) NOT NULL DEFAULT 'pending' COMMENT 'pending/pass/rejected',
  `auditor_id` BIGINT NOT NULL DEFAULT 0 COMMENT '审核人ID',
  `audit_remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '审核备注',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_status` (`status`),
  KEY `idx_master` (`master_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='法师资质审核';

INSERT INTO `master_audit` (`master_code`,`temple_code`,`credential_urls`,`status`,`create_time`) VALUES
('M005','T005','["/assets/master-cert-m005-1.jpg"]','pending','2026-06-29 14:00:00');

CREATE TABLE IF NOT EXISTS `master_earning` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `source_type` VARCHAR(32) NOT NULL COMMENT 'booking/diy_blessing/consult',
  `source_id` VARCHAR(64) NOT NULL COMMENT '来源业务单号',
  `master_code` VARCHAR(16) NOT NULL,
  `earning_date` DATE NOT NULL,
  `service_type` VARCHAR(32) NOT NULL,
  `service_name` VARCHAR(128) NOT NULL DEFAULT '',
  `user_name` VARCHAR(64) NOT NULL DEFAULT '',
  `amount` DECIMAL(12,2) NOT NULL DEFAULT 0,
  `settle_status` VARCHAR(32) NOT NULL DEFAULT 'pending' COMMENT 'pending/settled/withdrew',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_source` (`source_type`,`source_id`),
  KEY `idx_master_date` (`master_code`,`earning_date`),
  KEY `idx_master_settle` (`master_code`,`settle_status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='法师收益明细';

CREATE TABLE IF NOT EXISTS `master_profile_ext` (
  `master_code` VARCHAR(16) NOT NULL,
  `bio` VARCHAR(512) NOT NULL DEFAULT '',
  `pricing` VARCHAR(512) NOT NULL DEFAULT '',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`master_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='法师工作台资料扩展';

CREATE TABLE IF NOT EXISTS `master_service_tag` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `master_code` VARCHAR(16) NOT NULL COMMENT '法师编码',
  `service_code` VARCHAR(16) NOT NULL COMMENT '固定服务编码 S001-S013',
  `price` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '大师服务价格',
  `status` VARCHAR(16) NOT NULL DEFAULT 'enabled' COMMENT 'enabled/disabled/pending_review',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_master_service` (`master_code`,`service_code`),
  KEY `idx_master_service_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='大师可提供的固定服务';

INSERT INTO `master_service_tag` (`master_code`,`service_code`,`price`,`status`) VALUES
('M001','S001',39.00,'enabled'),('M001','S002',39.00,'enabled'),
('M002','S007',49.00,'enabled'),('M002','S009',49.00,'enabled'),
('M003','S010',39.00,'enabled'),('M003','S013',39.00,'enabled'),
('M004','S001',59.00,'enabled'),('M004','S012',59.00,'enabled'),
('M006','S007',49.00,'enabled'),('M006','S011',49.00,'enabled'),
('M007','S005',39.00,'enabled'),('M008','S001',59.00,'enabled'),
('M009','S012',49.00,'enabled'),('M010','S002',39.00,'enabled')
ON DUPLICATE KEY UPDATE `price`=VALUES(`price`),`status`=VALUES(`status`);

INSERT INTO `master_profile_ext` (`master_code`,`bio`,`pricing`) VALUES
('M001','虚构演示人物。设定为禅宗文化与基础禅修讲师，负责线上文化讲解和预约沟通。','演示服务价格以寺院服务目录为准'),
('M002','虚构演示人物。设定为全真道文化经师，侧重经典文化、礼仪和养生导引讲解。','演示服务价格以寺院服务目录为准'),
('M003','虚构演示人物。设定为少林禅修文化讲师，提供静心课程与少林文化介绍。','演示服务价格以寺院服务目录为准'),
('M004','虚构演示人物，不使用活佛等真实宗教头衔。设定为藏传佛教文化讲师。','演示服务价格以寺院服务目录为准'),
('M005','虚构演示人物。设定为普济禅寺客堂法师，当前资料仍处于平台演示审核流程。','审核通过后按寺院服务目录展示'),
('M006','虚构演示人物。设定为武当文化经师，侧重太极养生与道教礼仪介绍。','演示服务价格以寺院服务目录为准'),
('M007','虚构演示人物。设定为九华山地藏文化与佛教礼仪讲师。','演示服务价格以寺院服务目录为准'),
('M008','虚构演示人物。设定为雍和宫建筑与藏传佛教文化讲师。','演示服务价格以寺院服务目录为准'),
('M009','虚构演示人物。设定为青城山道教文化与养生导引讲师。','演示服务价格以寺院服务目录为准'),
('M010','虚构演示人物。设定为妈祖信俗与海洋民俗文化讲师。','演示服务价格以寺院服务目录为准')
ON DUPLICATE KEY UPDATE bio=VALUES(bio),pricing=VALUES(pricing);

INSERT IGNORE INTO `master_earning`
(`source_type`,`source_id`,`master_code`,`earning_date`,`service_type`,`service_name`,`user_name`,`amount`,`settle_status`) VALUES
('booking','seed-booking-001','M001','2026-07-01','booking','祈福法会','U001',500.00,'settled'),
('diy_blessing','seed-blessing-001','M001','2026-07-01','diy_blessing','开光加持','U002',300.00,'pending'),
('consult','seed-consult-001','M001','2026-06-28','consult','线上咨询','U003',200.00,'withdrew');

-- ============================================================
-- 五、预约域 askxuan_booking（booking/booking_status_log/booking_review）
-- ============================================================
CREATE DATABASE IF NOT EXISTS `askxuan_booking` DEFAULT CHARACTER SET utf8mb4;
USE `askxuan_booking`;

CREATE TABLE IF NOT EXISTS `booking` LIKE `askxuan`.`booking`;
INSERT IGNORE INTO `booking` SELECT * FROM `askxuan`.`booking`;

CREATE TABLE IF NOT EXISTS `booking_slot_inventory` (
	`id` BIGINT NOT NULL AUTO_INCREMENT,
	`temple_code` VARCHAR(16) NOT NULL,
	`service_code` VARCHAR(16) NOT NULL,
	`booking_date` DATE NOT NULL,
	`slot_code` VARCHAR(32) NOT NULL,
	`time_slot` VARCHAR(32) NOT NULL,
	`capacity` INT NOT NULL,
	`reserved_count` INT NOT NULL DEFAULT 0,
	`create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	`update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	PRIMARY KEY (`id`),
	UNIQUE KEY `uk_booking_slot` (`temple_code`,`service_code`,`booking_date`,`slot_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='预约日期时段库存';

CREATE TABLE IF NOT EXISTS `booking_status_log` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `booking_id` VARCHAR(32) NOT NULL COMMENT '预约单号',
  `from_status` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '原状态',
  `to_status` VARCHAR(32) NOT NULL COMMENT '目标状态',
  `operator_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人ID',
  `operator_type` VARCHAR(32) NOT NULL DEFAULT '' COMMENT 'user/temple_admin/system',
  `remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_booking` (`booking_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='预约状态变更日志';

INSERT INTO `booking_status_log` (`booking_id`,`from_status`,`to_status`,`operator_id`,`operator_type`,`remark`,`create_time`) VALUES
('B20260630001','','pending','1','user','用户创建预约','2026-06-30 08:30:00');

CREATE TABLE IF NOT EXISTS `booking_review` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `booking_id` VARCHAR(32) NOT NULL COMMENT '预约单号',
  `user_id` VARCHAR(64) NOT NULL COMMENT '用户ID',
  `rating` INT NOT NULL DEFAULT 5 COMMENT '评分 1-5',
  `content` VARCHAR(512) NOT NULL DEFAULT '' COMMENT '评价内容',
  `images` TEXT COMMENT '评价图片URL，JSON数组',
  `master_reply` VARCHAR(512) NOT NULL DEFAULT '' COMMENT '法师回复',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_booking` (`booking_id`),
  KEY `idx_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='预约评价';

CREATE TABLE IF NOT EXISTS `booking_chat_message` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `booking_id` VARCHAR(32) NOT NULL COMMENT '已支付预约单号',
  `source_type` VARCHAR(32) NOT NULL DEFAULT 'booking' COMMENT 'booking/consultation',
  `client_message_id` VARCHAR(128) NOT NULL COMMENT '客户端幂等消息ID',
  `openim_server_msg_id` VARCHAR(128) NOT NULL DEFAULT '' COMMENT 'OpenIM服务端消息ID',
  `sender_type` VARCHAR(16) NOT NULL COMMENT 'customer/master',
  `sender_id` VARCHAR(64) NOT NULL COMMENT 'OpenIM发送方ID',
  `receiver_id` VARCHAR(64) NOT NULL COMMENT 'OpenIM接收方ID',
  `content` VARCHAR(2000) NOT NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'pending' COMMENT 'pending/sent/failed',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_booking_chat_client_msg` (`booking_id`,`client_message_id`),
  KEY `idx_booking_chat_history` (`booking_id`,`status`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='付费预约聊天消息';

CREATE TABLE IF NOT EXISTS `consultation_order` (
  `order_no` VARCHAR(32) NOT NULL,
  `request_id` VARCHAR(64) NOT NULL,
  `user_id` VARCHAR(64) NOT NULL,
  `master_code` VARCHAR(16) NOT NULL,
  `master_name` VARCHAR(64) NOT NULL,
  `temple_code` VARCHAR(16) NOT NULL DEFAULT '',
  `temple_name` VARCHAR(64) NOT NULL DEFAULT '',
  `consult_fee` DECIMAL(10,2) NOT NULL,
  `valid_hours` INT NOT NULL,
  `response_minutes` INT NOT NULL,
  `question` VARCHAR(500) NOT NULL DEFAULT '',
  `price_snapshot` JSON DEFAULT NULL,
  `payment_no` VARCHAR(64) NOT NULL DEFAULT '',
  `payment_channel` VARCHAR(32) NOT NULL DEFAULT '',
  `payment_status` VARCHAR(32) NOT NULL DEFAULT 'pending',
  `status` VARCHAR(32) NOT NULL DEFAULT 'pending_payment' COMMENT 'pending_payment/active/expired/closed/refunded',
  `valid_from` DATETIME DEFAULT NULL,
  `expires_at` DATETIME DEFAULT NULL,
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`order_no`),
  UNIQUE KEY `uk_consult_request` (`user_id`,`request_id`),
  KEY `idx_consult_user` (`user_id`,`status`,`create_time`),
  KEY `idx_consult_master` (`master_code`,`status`,`create_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='独立即时文字咨询订单';

INSERT INTO `booking_review` (`booking_id`,`user_id`,`rating`,`content`,`images`,`master_reply`,`create_time`) VALUES
('B20260615003','1',5,'北京白云观演示服务流程清晰，玄和道长讲解耐心。','["/assets/review-baimasi-1.jpg"]','感谢您的体验反馈。','2026-06-21 10:00:00');

-- ============================================================
-- 六、消息域 askxuan_message（message/message_template/push_log）
-- ============================================================
CREATE DATABASE IF NOT EXISTS `askxuan_message` DEFAULT CHARACTER SET utf8mb4;
USE `askxuan_message`;

CREATE TABLE IF NOT EXISTS `message` LIKE `askxuan`.`message`;
INSERT IGNORE INTO `message` SELECT * FROM `askxuan`.`message`;

CREATE TABLE IF NOT EXISTS `message_template` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(64) NOT NULL COMMENT '模板编码',
  `title_template` VARCHAR(128) NOT NULL COMMENT '标题模板',
  `content_template` VARCHAR(512) NOT NULL COMMENT '内容模板',
  `variables` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '变量，JSON数组',
  `type` VARCHAR(32) NOT NULL DEFAULT 'system' COMMENT 'booking/system/consult/income/audit',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_type` (`type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='消息模板';

INSERT INTO `message_template` (`code`,`title_template`,`content_template`,`variables`,`type`,`create_time`) VALUES
('BOOKING_CREATED','预约已创建','您的预约（单号 {bookingId}）已提交，请等待寺院确认。','["bookingId"]','booking','2026-06-28 10:00:00'),
('BOOKING_CONFIRMED','预约已确认','您的预约（单号 {bookingId}）已被寺院确认，请按时到达。','["bookingId"]','booking','2026-06-28 10:00:00'),
('WITHDRAWAL_RESULT','提现审核结果','您的提现申请（单号 {withdrawalId}）{result}。','["withdrawalId","result"]','income','2026-06-28 10:00:00');

CREATE TABLE IF NOT EXISTS `push_log` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` VARCHAR(64) NOT NULL COMMENT '接收用户ID',
  `push_type` VARCHAR(32) NOT NULL DEFAULT 'app_push' COMMENT 'app_push/sms',
  `title` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '标题',
  `content` VARCHAR(512) NOT NULL DEFAULT '' COMMENT '内容',
  `status` VARCHAR(32) NOT NULL DEFAULT 'pending' COMMENT 'pending/success/failed',
  `biz_type` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '业务类型',
  `biz_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '业务ID',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_user` (`user_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='推送日志';

CREATE TABLE IF NOT EXISTS `device_token` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` VARCHAR(64) NOT NULL COMMENT '用户ID',
  `client_type` VARCHAR(32) NOT NULL DEFAULT 'customer' COMMENT 'customer/master',
  `platform` VARCHAR(16) NOT NULL DEFAULT 'ios' COMMENT 'ios/android',
  `device_token` VARCHAR(255) NOT NULL COMMENT 'APNs/厂商推送 token',
  `chat_identity` VARCHAR(64) NOT NULL DEFAULT '',
  `apns_environment` VARCHAR(16) NOT NULL DEFAULT 'production',
  `bundle_id` VARCHAR(128) NOT NULL DEFAULT '' COMMENT 'iOS bundle id',
  `app_version` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '客户端版本',
  `status` VARCHAR(16) NOT NULL DEFAULT 'active' COMMENT 'active/inactive',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_device_token` (`device_token`),
  KEY `idx_device_chat` (`chat_identity`,`status`),
  KEY `idx_user_client` (`user_id`,`client_type`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='设备推送 token';

-- 系统公告表（通信模块 - 系统公告，IM 咨询对话由 OpenIM 独立服务承载）
CREATE TABLE IF NOT EXISTS `system_announcement` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `title` VARCHAR(128) NOT NULL COMMENT '公告标题',
  `content` TEXT NOT NULL COMMENT '公告内容',
  `type` VARCHAR(32) NOT NULL DEFAULT 'system' COMMENT 'system/activity/maintenance',
  `target_audience` VARCHAR(32) NOT NULL DEFAULT 'all' COMMENT 'all/customer/temple_admin/master',
  `status` VARCHAR(32) NOT NULL DEFAULT 'draft' COMMENT 'draft/published/offline',
  `publish_time` DATETIME DEFAULT NULL COMMENT '发布时间',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_status_type` (`status`, `type`),
  KEY `idx_publish_time` (`publish_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统公告';

INSERT INTO `system_announcement` (`title`,`content`,`type`,`target_audience`,`status`,`publish_time`) VALUES
('欢迎使用问玄东方平台', '连接信众与寺院/法师的一站式服务平台，预约祈福、AI问事、DIY手串。','system','all','published','2026-07-01 00:00:00');

-- ============================================================
-- 七、商品域 askxuan_product（product/product_sku/product_category/product_image/intent_tag）
-- ============================================================
CREATE DATABASE IF NOT EXISTS `askxuan_product` DEFAULT CHARACTER SET utf8mb4;
USE `askxuan_product`;

CREATE TABLE IF NOT EXISTS `product_category` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `parent_id` BIGINT NOT NULL DEFAULT 0 COMMENT '父分类ID',
  `name` VARCHAR(64) NOT NULL COMMENT '分类名称',
  `level` INT NOT NULL DEFAULT 1 COMMENT '层级',
  `sort` INT NOT NULL DEFAULT 0 COMMENT '排序',
  PRIMARY KEY (`id`),
  KEY `idx_parent` (`parent_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品分类';

INSERT INTO `product_category` (`id`,`parent_id`,`name`,`level`,`sort`) VALUES
(1,0,'佛珠手串',1,1),
(2,1,'小叶紫檀',2,1),
(3,1,'星月菩提',2,2),
(4,0,'法器供具',1,2);

CREATE TABLE IF NOT EXISTS `product` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `product_no` VARCHAR(32) NOT NULL COMMENT '商品编码',
  `name` VARCHAR(128) NOT NULL COMMENT '商品名称',
  `category_id` BIGINT NOT NULL DEFAULT 0 COMMENT '分类ID',
  `description` TEXT COMMENT '描述',
  `main_image` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '主图',
  `status` VARCHAR(32) NOT NULL DEFAULT 'draft' COMMENT 'draft/on_shelf/off_shelf',
  `is_experience` TINYINT(1) NOT NULL DEFAULT 0,
  `price` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '售价',
  `market_price` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '划线价',
  `stock` INT NOT NULL DEFAULT 0 COMMENT '库存',
  `tags` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '标签，逗号分隔',
  `freight_template_id` BIGINT NOT NULL DEFAULT 0 COMMENT '运费模板ID',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_product_no` (`product_no`),
  KEY `idx_category` (`category_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品';

INSERT INTO `product` (`product_no`,`name`,`category_id`,`description`,`main_image`,`status`,`price`,`market_price`,`stock`,`tags`,`freight_template_id`) VALUES
('P20260600001','小叶紫檀108颗佛珠',2,'精选印度小叶紫檀，手工打磨，108颗佛珠。','/assets/product-xiaoyezitan.jpg','on_shelf',388.00,588.00,100,'开光,禅修',1),
('P20260600002','星月菩提手串',3,'海南星月菩提，顺白高密，配蜜蜡佛头。','/assets/product-xingyueputi.jpg','on_shelf',198.00,298.00,80,'禅修,供养',1);

CREATE TABLE IF NOT EXISTS `product_sku` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `product_id` BIGINT NOT NULL COMMENT '商品ID',
  `spec_name` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '规格名',
  `spec_value` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '规格值',
  `price` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '价格',
  `stock` INT NOT NULL DEFAULT 0 COMMENT '库存',
  `sku_no` VARCHAR(32) NOT NULL DEFAULT '' COMMENT 'SKU编码',
  PRIMARY KEY (`id`),
  KEY `idx_product` (`product_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品SKU';

CREATE TABLE IF NOT EXISTS `product_stock_reservation` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `request_id` VARCHAR(64) NOT NULL COMMENT '客户端幂等请求ID',
  `status` VARCHAR(16) NOT NULL DEFAULT 'reserved' COMMENT 'reserved/released',
  `snapshot` JSON NOT NULL COMMENT '权威商品、价格与数量快照',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_request_id` (`request_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商城库存占位';

INSERT INTO `product_sku` (`product_id`,`spec_name`,`spec_value`,`price`,`stock`,`sku_no`) VALUES
(1,'尺寸','8mm',388.00,50,'SKU-P001-8'),
(1,'尺寸','10mm',428.00,50,'SKU-P001-10'),
(2,'尺寸','10mm',198.00,80,'SKU-P002-10');

CREATE TABLE IF NOT EXISTS `product_image` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `product_id` BIGINT NOT NULL COMMENT '商品ID',
  `image_url` VARCHAR(255) NOT NULL COMMENT '图片URL',
  `sort` INT NOT NULL DEFAULT 0 COMMENT '排序',
  `type` VARCHAR(32) NOT NULL DEFAULT 'detail' COMMENT 'main/detail',
  PRIMARY KEY (`id`),
  KEY `idx_product` (`product_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品图片';

CREATE TABLE IF NOT EXISTS `intent_tag` (
  `code` VARCHAR(32) NOT NULL,
  `name` VARCHAR(64) NOT NULL,
  `description` VARCHAR(255) NOT NULL DEFAULT '',
  `icon` VARCHAR(64) NOT NULL DEFAULT '',
  `landing_type` VARCHAR(16) NOT NULL DEFAULT 'aggregate' COMMENT 'aggregate/service/diy',
  `landing_value` VARCHAR(64) NOT NULL DEFAULT '',
  `action_title` VARCHAR(64) NOT NULL DEFAULT '',
  `sort` INT NOT NULL DEFAULT 0,
  `status` VARCHAR(16) NOT NULL DEFAULT 'enabled',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`code`),
  KEY `idx_intent_status_sort` (`status`,`sort`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='诉求标签';

CREATE TABLE IF NOT EXISTS `product_intent_tag` (
  `product_id` BIGINT NOT NULL,
  `tag_code` VARCHAR(32) NOT NULL,
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`product_id`,`tag_code`),
  KEY `idx_product_intent_code` (`tag_code`),
  CONSTRAINT `fk_intent_product` FOREIGN KEY (`product_id`) REFERENCES `product` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_product_intent_tag` FOREIGN KEY (`tag_code`) REFERENCES `intent_tag` (`code`) ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='历史商品诉求映射（已停用）';

INSERT INTO `intent_tag` (`code`,`name`,`description`,`icon`,`landing_type`,`landing_value`,`action_title`,`sort`) VALUES
('peace','求平安','祈福、护佑与健康相关寺院与大师服务','shield.lefthalf.filled','service','S001','办理平安祈福',10),
('wealth','求财运','财运、供养与事业助力相关寺院与大师服务','banknote.fill','service','S009','办理财运祈福',20),
('love','求姻缘','姻缘、人际与家庭相关寺院与大师服务','heart.fill','service','S008','办理姻缘祈愿',30),
('career','求事业','事业、风水与开光相关寺院与大师服务','briefcase.fill','service','S010','办理事业祈愿',40),
('study','求学业','学业、智慧与考试相关寺院与大师服务','book.fill','service','S013','办理学业祈愿',50),
('taisui','化太岁','本命年与化太岁相关服务','circle.hexagongrid.fill','service','S007','办理化太岁',60),
('diy','定手串','手串材料与定制服务','circle.grid.cross.fill','diy','','开始定制',70),
('rite','做法事','超度等法事服务','hands.sparkles.fill','service','S005','预约法事',80);

INSERT INTO `product_image` (`product_id`,`image_url`,`sort`,`type`) VALUES
(1,'/assets/product-xiaoyezitan.jpg',0,'main'),
(1,'/assets/product-xiaoyezitan-2.jpg',1,'detail'),
(2,'/assets/product-xingyueputi.jpg',0,'main');

CREATE TABLE IF NOT EXISTS `product_favorite` (
  `user_id` BIGINT NOT NULL COMMENT '用户ID',
  `product_id` BIGINT NOT NULL COMMENT '商品ID',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`user_id`,`product_id`),
  KEY `idx_user` (`user_id`,`create_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户收藏商品';

-- ============================================================
-- 八、DIY域 askxuan_diy（material_sku/diy_design/diy_order/diy_order_item/blessing_task）
-- 从默认兼容库同步材料与附加服务主数据
-- ============================================================
CREATE DATABASE IF NOT EXISTS `askxuan_diy` DEFAULT CHARACTER SET utf8mb4;
USE `askxuan_diy`;

CREATE TABLE IF NOT EXISTS `material` LIKE `askxuan`.`material`;
INSERT INTO `material` (`id`,`name`,`spec`,`unit_price`,`unit`,`category`,`five_elements`,`material_type`,`shape`,`diameter_mm`,`color_hex`,`texture_key`,`finish`,`translucency`,`image`,`stock`,`status`,`create_time`,`update_time`)
SELECT `id`,`name`,`spec`,`unit_price`,`unit`,`category`,`five_elements`,`material_type`,`shape`,`diameter_mm`,`color_hex`,`texture_key`,`finish`,`translucency`,`image`,`stock`,`status`,`create_time`,`update_time` FROM `askxuan`.`material`
ON DUPLICATE KEY UPDATE `name`=VALUES(`name`),`spec`=VALUES(`spec`),`unit_price`=VALUES(`unit_price`),`unit`=VALUES(`unit`),`category`=VALUES(`category`),`five_elements`=VALUES(`five_elements`),`material_type`=VALUES(`material_type`),`shape`=VALUES(`shape`),`diameter_mm`=VALUES(`diameter_mm`),`color_hex`=VALUES(`color_hex`),`texture_key`=VALUES(`texture_key`),`finish`=VALUES(`finish`),`translucency`=VALUES(`translucency`),`image`=VALUES(`image`),`stock`=VALUES(`stock`),`status`=VALUES(`status`);

CREATE TABLE IF NOT EXISTS `extra_service` LIKE `askxuan`.`extra_service`;
INSERT INTO `extra_service` (`id`,`code`,`name`,`temple_code`,`master_code`,`price`,`description`,`status`,`create_time`,`update_time`)
SELECT `id`,`code`,`name`,`temple_code`,`master_code`,`price`,`description`,`status`,`create_time`,`update_time` FROM `askxuan`.`extra_service`
ON DUPLICATE KEY UPDATE `name`=VALUES(`name`),`temple_code`=VALUES(`temple_code`),`master_code`=VALUES(`master_code`),`price`=VALUES(`price`),`description`=VALUES(`description`),`status`=VALUES(`status`);

CREATE TABLE IF NOT EXISTS `material_sku` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `material_id` BIGINT NOT NULL COMMENT '材料ID',
  `spec` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '规格',
  `price` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '价格',
  `stock` INT NOT NULL DEFAULT 0 COMMENT '库存',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_material_default` (`material_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='材料SKU';

INSERT INTO `material_sku` (`material_id`,`spec`,`price`,`stock`)
SELECT `id`,`spec`,`unit_price`,`stock` FROM `material`
ON DUPLICATE KEY UPDATE `spec`=VALUES(`spec`),`price`=VALUES(`price`),`stock`=VALUES(`stock`);

CREATE TABLE IF NOT EXISTS `diy_design` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `design_no` VARCHAR(32) NOT NULL COMMENT '设计编码',
  `user_id` VARCHAR(64) NOT NULL COMMENT '用户ID',
  `name` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '设计名称',
  `design_data` MEDIUMTEXT COMMENT '设计数据，JSON',
  `revision` BIGINT NOT NULL DEFAULT 1,
  `source_design_id` BIGINT NOT NULL DEFAULT 0,
  `description` VARCHAR(600) NOT NULL DEFAULT '',
  `total_price` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '总价',
  `status` VARCHAR(32) NOT NULL DEFAULT 'private' COMMENT 'private/public/pending_review/approved/rejected',
  `bless_service_code` VARCHAR(16) NOT NULL DEFAULT '' COMMENT '加持服务编码',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_design_no` (`design_no`),
  KEY `idx_user` (`user_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='DIY设计';

INSERT INTO `diy_design` (`design_no`,`user_id`,`name`,`design_data`,`total_price`,`status`,`bless_service_code`,`create_time`) VALUES
('DD20260628001','1','紫檀开光手串','{"name":"紫檀开光手串","materials":["小叶紫檀圆珠","蜜蜡佛头"]}',336.00,'pending_review','E001','2026-06-28 14:00:00');

CREATE TABLE IF NOT EXISTS `diy_order` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `order_no` VARCHAR(32) NOT NULL COMMENT '订单号',
  `user_id` VARCHAR(64) NOT NULL COMMENT '用户ID',
  `design_id` BIGINT NOT NULL DEFAULT 0 COMMENT '设计ID',
  `material_fee` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '材料费',
  `bless_fee` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '加持费',
  `total_fee` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '总价',
  `status` VARCHAR(32) NOT NULL DEFAULT 'pending_review' COMMENT 'pending_review/in_making/awaiting_blessing/blessing_in_progress/blessing_completed/awaiting_shipment/shipped/completed/cancelled/in_return',
  `payment_status` VARCHAR(16) NOT NULL DEFAULT 'pending' COMMENT 'pending/success/refunded',
  `address_id` BIGINT NOT NULL DEFAULT 0 COMMENT '收货地址ID',
  `source` VARCHAR(16) NOT NULL DEFAULT 'custom' COMMENT 'custom/design_square',
  `creator_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '设计作者ID快照',
  `creator_share_rate` DECIMAL(7,6) NOT NULL DEFAULT 0 COMMENT '作者分成比例快照',
  `original_material_fee` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '设计展示材料费快照',
  `price_changed` TINYINT NOT NULL DEFAULT 0 COMMENT '下单时价格是否变化',
  `design_snapshot` LONGTEXT COMMENT '不可变设计快照JSON',
  `pricing_snapshot` LONGTEXT COMMENT '不可变计价快照JSON',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_order_no` (`order_no`),
  KEY `idx_user` (`user_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='DIY订单';

INSERT INTO `diy_order` (`order_no`,`user_id`,`design_id`,`material_fee`,`bless_fee`,`total_fee`,`status`,`address_id`,`create_time`) VALUES
('DIY20260630001','1',1,348.00,168.00,516.00,'awaiting_blessing',1,'2026-06-30 10:00:00');

CREATE TABLE IF NOT EXISTS askxuan_diy.diy_checkout_request (
  user_id VARCHAR(64) NOT NULL,
  request_id VARCHAR(80) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  request_hash CHAR(64) CHARACTER SET ascii NOT NULL,
  response JSON DEFAULT NULL,
  PRIMARY KEY (user_id, request_id)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS `diy_order_item` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `order_id` BIGINT NOT NULL COMMENT 'DIY订单ID',
  `material_id` BIGINT NOT NULL COMMENT '材料ID',
  `sku_id` BIGINT NOT NULL DEFAULT 0 COMMENT '材料SKU ID，0表示基础规格',
  `material_name` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '材料名称',
  `spec` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '规格',
  `unit_price` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '单价',
  `quantity` INT NOT NULL DEFAULT 0 COMMENT '数量',
  `subtype` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '子类型',
  PRIMARY KEY (`id`),
  KEY `idx_order` (`order_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='DIY订单明细';

INSERT INTO `diy_order_item` (`order_id`,`material_id`,`material_name`,`spec`,`unit_price`,`quantity`,`subtype`) VALUES
(1,1,'小叶紫檀圆珠','10mm',28.00,10,'main_bead'),
(1,10,'蜜蜡佛头','12mm',68.00,1,'buddha_head');

CREATE TABLE IF NOT EXISTS `diy_config` (
  `config_key` VARCHAR(64) NOT NULL,
  `config_value` VARCHAR(255) NOT NULL DEFAULT '',
  `description` VARCHAR(255) NOT NULL DEFAULT '',
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`config_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='DIY业务配置';

INSERT INTO `diy_config` (`config_key`,`config_value`,`description`) VALUES
('diy_design_creator_share','0','设计广场作者分成比例，范围0-1，默认0')
ON DUPLICATE KEY UPDATE `description`=VALUES(`description`);

CREATE TABLE IF NOT EXISTS `diy_creator_earning` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `earning_no` VARCHAR(32) NOT NULL,
  `order_id` BIGINT NOT NULL,
  `order_no` VARCHAR(32) NOT NULL,
  `design_id` BIGINT NOT NULL,
  `creator_id` VARCHAR(64) NOT NULL,
  `payment_no` VARCHAR(32) NOT NULL DEFAULT '',
  `base_amount` DECIMAL(10,2) NOT NULL DEFAULT 0.00,
  `share_rate` DECIMAL(7,6) NOT NULL DEFAULT 0,
  `earning_amount` DECIMAL(10,2) NOT NULL DEFAULT 0.00,
  `status` VARCHAR(16) NOT NULL DEFAULT 'pending' COMMENT 'pending/settled/cancelled',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_earning_no` (`earning_no`),
  UNIQUE KEY `uk_order` (`order_id`),
  KEY `idx_creator_status` (`creator_id`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='设计广场作者收益';

CREATE TABLE IF NOT EXISTS `blessing_task` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `task_no` VARCHAR(32) NOT NULL COMMENT '任务编码',
  `diy_order_no` VARCHAR(32) NOT NULL COMMENT 'DIY订单号',
  `temple_code` VARCHAR(16) NOT NULL COMMENT '寺院编码',
  `master_code` VARCHAR(16) NOT NULL DEFAULT '' COMMENT '法师编码',
  `status` VARCHAR(32) NOT NULL DEFAULT 'dispatched' COMMENT 'dispatched/assigned/accepted/in_progress/completed/rejected',
  `certificate_urls` TEXT COMMENT '加持证书URL，JSON数组',
  `assign_time` DATETIME DEFAULT NULL COMMENT '分配时间',
  `complete_time` DATETIME DEFAULT NULL COMMENT '完成时间',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_task_no` (`task_no`),
  UNIQUE KEY `uk_diy_order_no` (`diy_order_no`),
  KEY `idx_temple` (`temple_code`),
  KEY `idx_master` (`master_code`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='加持任务';

INSERT INTO `blessing_task` (`task_no`,`diy_order_no`,`temple_code`,`master_code`,`status`,`create_time`) VALUES
('BT20260630001','DIY20260630001','T001','','dispatched','2026-06-30 10:00:00');

-- ============================================================
-- 九、订单域 askxuan_shop（shop_order/shop_order_item/shop_order_logistics/return_order）
-- ============================================================
CREATE DATABASE IF NOT EXISTS `askxuan_shop` DEFAULT CHARACTER SET utf8mb4;
USE `askxuan_shop`;

CREATE TABLE IF NOT EXISTS `shop_order` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `order_no` VARCHAR(32) NOT NULL COMMENT '订单号',
  `request_id` VARCHAR(64) NULL COMMENT '客户端幂等请求ID',
  `user_id` VARCHAR(64) NOT NULL COMMENT '用户ID',
  `total_amount` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '订单总额',
  `pay_amount` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '实付金额',
  `freight_amount` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '下单时冻结的运费',
  `payment_expire_time` DATETIME NULL COMMENT '待付款截止时间',
  `stock_release_pending` TINYINT NOT NULL DEFAULT 0 COMMENT '取消后待回补库存',
  `status` VARCHAR(32) NOT NULL DEFAULT 'pending_payment' COMMENT 'pending_payment/paid/shipped/completed/cancelled/in_return',
  `address_id` BIGINT NOT NULL DEFAULT 0 COMMENT '收货地址ID',
  `note` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_order_no` (`order_no`),
  UNIQUE KEY `uk_request_id` (`request_id`),
  KEY `idx_shop_order_expiry` (`status`,`payment_expire_time`),
  KEY `idx_shop_order_stock_release` (`stock_release_pending`,`id`),
  KEY `idx_user` (`user_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商城订单';

INSERT INTO `shop_order` (`order_no`,`user_id`,`total_amount`,`pay_amount`,`status`,`address_id`,`create_time`) VALUES
('SO20260620001','1',388.00,388.00,'shipped',1,'2026-06-20 09:00:00');

CREATE TABLE IF NOT EXISTS `shop_order_item` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `order_id` BIGINT NOT NULL COMMENT '订单ID',
  `product_id` BIGINT NOT NULL COMMENT '商品ID',
  `sku_id` BIGINT NOT NULL DEFAULT 0 COMMENT 'SKU ID',
  `product_name` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '商品名称',
  `sku_spec` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '规格',
  `price` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '单价',
  `quantity` INT NOT NULL DEFAULT 0 COMMENT '数量',
  `image` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '商品图片',
  PRIMARY KEY (`id`),
  KEY `idx_order` (`order_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商城订单明细';

INSERT INTO `shop_order_item` (`order_id`,`product_id`,`sku_id`,`product_name`,`sku_spec`,`price`,`quantity`,`image`) VALUES
(1,1,1,'小叶紫檀108颗佛珠','8mm',388.00,1,'/assets/product-xiaoyezitan.jpg');

CREATE TABLE IF NOT EXISTS `shop_order_logistics` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `order_id` BIGINT NOT NULL COMMENT '订单ID',
  `express_company` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '快递公司',
  `tracking_no` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '物流单号',
  `ship_time` DATETIME DEFAULT NULL COMMENT '发货时间',
  PRIMARY KEY (`id`),
  KEY `idx_order` (`order_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单物流';

INSERT INTO `shop_order_logistics` (`order_id`,`express_company`,`tracking_no`,`ship_time`) VALUES
(1,'顺丰速运','SF1234567890','2026-06-20 10:00:00');

CREATE TABLE IF NOT EXISTS `return_order` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `return_no` VARCHAR(32) NOT NULL COMMENT '退换货单号',
  `order_id` BIGINT NOT NULL COMMENT '订单ID',
  `type` VARCHAR(32) NOT NULL DEFAULT 'return' COMMENT 'return/exchange',
  `reason` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '原因',
  `status` VARCHAR(32) NOT NULL DEFAULT 'pending_review' COMMENT 'pending_review/approved/return_shipping/return_received/refunding/completed/rejected',
  `refund_amount` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '退款金额',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_return_no` (`return_no`),
  KEY `idx_order` (`order_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='退换货';

-- ============================================================
-- 十、支付域 askxuan_shop（payment/payment_log/refund）
-- ============================================================
USE `askxuan_shop`;

CREATE TABLE IF NOT EXISTS `payment` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `payment_no` VARCHAR(32) NOT NULL COMMENT '支付单号',
	`idempotency_key` VARCHAR(96) DEFAULT NULL COMMENT '业务支付幂等键',
  `user_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '用户ID',
  `order_type` VARCHAR(32) NOT NULL COMMENT 'booking/shop_order/diy_order',
  `order_no` VARCHAR(32) NOT NULL COMMENT '业务订单号',
  `amount` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '金额',
  `channel` VARCHAR(32) NOT NULL DEFAULT '' COMMENT 'wechat/alipay',
  `status` VARCHAR(32) NOT NULL DEFAULT 'pending' COMMENT 'pending/success/failed/refunding/refunded/closed',
  `trade_no` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '第三方交易号',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_payment_no` (`payment_no`),
	UNIQUE KEY `uk_payment_idempotency` (`idempotency_key`),
  KEY `idx_order` (`order_type`,`order_no`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='支付单';

INSERT INTO `payment` (`payment_no`,`user_id`,`order_type`,`order_no`,`amount`,`channel`,`status`,`trade_no`,`create_time`) VALUES
('PAY20260620001','1','shop_order','SO20260620001',388.00,'wechat','success','420000000020260620001','2026-06-20 09:05:00');

CREATE TABLE IF NOT EXISTS `payment_log` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `payment_id` BIGINT NOT NULL COMMENT '支付单ID',
  `action` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '动作 create/notify/refund',
  `request` TEXT COMMENT '请求报文',
  `response` TEXT COMMENT '响应报文',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_payment` (`payment_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='支付日志';

CREATE TABLE IF NOT EXISTS `refund` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `refund_no` VARCHAR(32) NOT NULL COMMENT '退款单号',
  `payment_id` BIGINT NOT NULL COMMENT '支付单ID',
  `amount` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '退款金额',
  `reason` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '退款原因',
  `status` VARCHAR(32) NOT NULL DEFAULT 'pending' COMMENT 'pending/processing/success/failed',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_refund_no` (`refund_no`),
  KEY `idx_payment` (`payment_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='退款';

-- 订单与支付服务已经使用独立 DSN，保留 askxuan_shop 仅用于旧环境兼容。
CREATE DATABASE IF NOT EXISTS `askxuan_order` DEFAULT CHARACTER SET utf8mb4;
CREATE TABLE IF NOT EXISTS `askxuan_order`.`shop_order` LIKE `askxuan_shop`.`shop_order`;
INSERT IGNORE INTO `askxuan_order`.`shop_order` SELECT * FROM `askxuan_shop`.`shop_order`;
CREATE TABLE IF NOT EXISTS `askxuan_order`.`shop_order_item` LIKE `askxuan_shop`.`shop_order_item`;
INSERT IGNORE INTO `askxuan_order`.`shop_order_item` SELECT * FROM `askxuan_shop`.`shop_order_item`;
CREATE TABLE IF NOT EXISTS `askxuan_order`.`shop_order_logistics` LIKE `askxuan_shop`.`shop_order_logistics`;
INSERT IGNORE INTO `askxuan_order`.`shop_order_logistics` SELECT * FROM `askxuan_shop`.`shop_order_logistics`;
CREATE TABLE IF NOT EXISTS `askxuan_order`.`return_order` LIKE `askxuan_shop`.`return_order`;
INSERT IGNORE INTO `askxuan_order`.`return_order` SELECT * FROM `askxuan_shop`.`return_order`;

-- 商城退款状态和退款请求在同一个订单库事务内提交。与 scripts/db/outbox.sql 保持一致。
CREATE TABLE IF NOT EXISTS `askxuan_order`.`outbox` (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `aggregate_id` VARCHAR(64) NOT NULL COMMENT '业务聚合 ID（如退货单号 return_no）',
    `message_type` VARCHAR(64) NOT NULL COMMENT '消息类型（如 refund.request）',
    `payload` TEXT NOT NULL COMMENT 'JSON 消息体',
    `status` VARCHAR(16) NOT NULL DEFAULT 'pending' COMMENT 'pending/sent/failed',
    `retry_count` INT NOT NULL DEFAULT 0 COMMENT '重试次数（达到 5 次后标记为 failed）',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    INDEX `idx_status` (`status`),
    INDEX `idx_aggregate` (`aggregate_id`),
    INDEX `idx_created` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='事务性发件箱（order-service 异步消息投递）';

CREATE DATABASE IF NOT EXISTS `askxuan_payment` DEFAULT CHARACTER SET utf8mb4;
CREATE TABLE IF NOT EXISTS `askxuan_payment`.`payment` LIKE `askxuan_shop`.`payment`;
INSERT IGNORE INTO `askxuan_payment`.`payment` SELECT * FROM `askxuan_shop`.`payment`;
CREATE TABLE IF NOT EXISTS `askxuan_payment`.`payment_log` LIKE `askxuan_shop`.`payment_log`;
INSERT IGNORE INTO `askxuan_payment`.`payment_log` SELECT * FROM `askxuan_shop`.`payment_log`;
CREATE TABLE IF NOT EXISTS `askxuan_payment`.`refund` LIKE `askxuan_shop`.`refund`;
INSERT IGNORE INTO `askxuan_payment`.`refund` SELECT * FROM `askxuan_shop`.`refund`;

-- ============================================================
-- 十一、财务域 askxuan_finance（settlement/withdrawal/commission_config/finance_log）
-- ============================================================
CREATE DATABASE IF NOT EXISTS `askxuan_finance` DEFAULT CHARACTER SET utf8mb4;
USE `askxuan_finance`;

CREATE TABLE IF NOT EXISTS `commission_config` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `biz_type` VARCHAR(32) NOT NULL COMMENT '业务类型 booking/consultation/diy_blessing/diy_material/shop_order',
  `rate` DECIMAL(5,4) NOT NULL DEFAULT 0.0000 COMMENT '抽成比例',
  `description` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '描述',
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_biz_type` (`biz_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='抽成配置';

INSERT INTO `commission_config` (`biz_type`,`rate`,`description`,`update_time`) VALUES
('booking',0.1500,'预约服务平台抽成15%','2026-07-01 00:00:00'),
('consultation',0.2000,'即时文字咨询平台抽成20%','2026-08-14 00:00:00'),
('diy_blessing',0.1500,'DIY加持费平台抽成15%','2026-07-01 00:00:00'),
('diy_material',0.1000,'DIY材料费平台抽成10%','2026-07-01 00:00:00'),
('shop_order',0.1000,'商城订单平台抽成10%','2026-07-01 00:00:00');

CREATE TABLE IF NOT EXISTS `settlement` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `settlement_no` VARCHAR(32) NOT NULL COMMENT '结算单号',
  `settle_type` VARCHAR(32) NOT NULL COMMENT 'temple/master/shop',
  `target_id` VARCHAR(32) NOT NULL COMMENT '结算对象编码',
  `target_name` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '结算对象名称',
  `period_start` DATETIME DEFAULT NULL COMMENT '周期开始',
  `period_end` DATETIME DEFAULT NULL COMMENT '周期结束',
  `order_count` INT NOT NULL DEFAULT 0 COMMENT '订单数',
  `total_amount` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '订单总额',
  `commission_rate` DECIMAL(5,4) NOT NULL DEFAULT 0.0000 COMMENT '抽成比例',
  `commission_amount` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '抽成金额',
  `settle_amount` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '应结金额',
  `status` VARCHAR(32) NOT NULL DEFAULT 'pending' COMMENT 'pending/confirmed/paid',
  `source_type` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '来源业务类型',
  `source_no` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '来源业务单号',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_settlement_no` (`settlement_no`),
  UNIQUE KEY `uk_settlement_source` (`source_type`,`source_no`,`settle_type`,`target_id`),
  KEY `idx_type_status` (`settle_type`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='结算单';

INSERT INTO `settlement` (`settlement_no`,`settle_type`,`target_id`,`target_name`,`period_start`,`period_end`,`order_count`,`total_amount`,`commission_rate`,`commission_amount`,`settle_amount`,`status`,`create_time`) VALUES
('SET2026060001','temple','T001','灵隐寺','2026-06-01 00:00:00','2026-06-30 23:59:59',15,3500.00,0.1500,525.00,2975.00,'confirmed','2026-07-01 02:00:00'),
('SET2026060002','master','M001','明觉法师（演示）','2026-06-01 00:00:00','2026-06-30 23:59:59',12,2800.00,0.1500,420.00,2380.00,'pending','2026-07-01 02:00:00'),
('SET2026060003','shop','SHOP001','东方商城','2026-06-01 00:00:00','2026-06-30 23:59:59',86,25600.00,0.1000,2560.00,23040.00,'paid','2026-07-01 02:00:00');

CREATE TABLE IF NOT EXISTS `withdrawal` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `withdrawal_no` VARCHAR(32) NOT NULL COMMENT '提现单号',
  `applicant_type` VARCHAR(32) NOT NULL COMMENT 'temple/master/shop',
  `applicant_id` VARCHAR(32) NOT NULL COMMENT '申请人编码',
  `amount` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '提现金额',
  `bank_card` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '银行卡号',
  `status` VARCHAR(32) NOT NULL DEFAULT 'pending' COMMENT 'pending/approved/processing/success/failed/rejected',
  `audit_time` DATETIME DEFAULT NULL COMMENT '审核时间',
  `process_time` DATETIME DEFAULT NULL COMMENT '打款时间',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_withdrawal_no` (`withdrawal_no`),
  KEY `idx_type_status` (`applicant_type`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='提现申请';

INSERT INTO `withdrawal` (`withdrawal_no`,`applicant_type`,`applicant_id`,`amount`,`bank_card`,`status`,`audit_time`,`process_time`,`create_time`) VALUES
('WD20260701001','temple','T001',2000.00,'6222021234567890','pending',NULL,NULL,'2026-07-01 09:00:00'),
('WD20260628002','master','M001',1500.00,'6222020987654321','success','2026-06-28 14:00:00','2026-06-29 10:00:00','2026-06-28 10:00:00');

CREATE TABLE IF NOT EXISTS `finance_log` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `settlement_id` BIGINT NOT NULL DEFAULT 0 COMMENT '结算单ID',
  `amount` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '金额',
  `type` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '类型 income/expense',
  `description` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '描述',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_settlement` (`settlement_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='财务日志';

CREATE TABLE IF NOT EXISTS `finance_transaction` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `transaction_no` VARCHAR(64) NOT NULL COMMENT '平台总账事务号',
  `source_type` VARCHAR(32) NOT NULL COMMENT 'booking/shop_order/diy_order',
  `source_no` VARCHAR(64) NOT NULL COMMENT '业务单号',
  `payment_no` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '支付单号',
  `event_type` VARCHAR(32) NOT NULL COMMENT 'payment_receipt/booking_settlement/refund',
  `total_amount` DECIMAL(12,2) NOT NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'posted',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_transaction_no` (`transaction_no`),
  UNIQUE KEY `uk_source_event` (`source_type`,`source_no`,`event_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='平台总账事务';

CREATE TABLE IF NOT EXISTS `finance_ledger_entry` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `transaction_id` BIGINT NOT NULL,
  `account_code` VARCHAR(48) NOT NULL COMMENT 'platform_cash/customer_funds_held/platform_commission/master_payable/temple_payable',
  `target_id` VARCHAR(32) NOT NULL DEFAULT '',
  `direction` VARCHAR(8) NOT NULL COMMENT 'debit/credit',
  `amount` DECIMAL(12,2) NOT NULL,
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_transaction_account` (`transaction_id`,`account_code`,`target_id`,`direction`),
  KEY `idx_account_target` (`account_code`,`target_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='平台总账借贷分录';

-- MQ 可靠投递表。业务服务写入本域 outbox，relay 异步发送并由补偿扫描重建漏项。
CREATE TABLE IF NOT EXISTS `askxuan_booking`.`event_outbox` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `event_key` VARCHAR(160) NOT NULL,
  `aggregate_type` VARCHAR(48) NOT NULL,
  `aggregate_id` VARCHAR(96) NOT NULL,
  `event_type` VARCHAR(64) NOT NULL,
  `exchange_name` VARCHAR(64) NOT NULL,
  `routing_key` VARCHAR(96) NOT NULL DEFAULT '',
  `payload` JSON NOT NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'pending',
  `retry_count` INT NOT NULL DEFAULT 0,
  `next_retry_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `locked_at` DATETIME NULL,
  `last_error` VARCHAR(500) NOT NULL DEFAULT '',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `sent_at` DATETIME NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_event_key` (`event_key`),
  KEY `idx_outbox_due` (`status`,`next_retry_at`),
  KEY `idx_outbox_aggregate` (`aggregate_type`,`aggregate_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='预约域事务发件箱';
CREATE TABLE IF NOT EXISTS `askxuan_payment`.`event_outbox` LIKE `askxuan_booking`.`event_outbox`;
CREATE TABLE IF NOT EXISTS `askxuan_diy`.`event_outbox` LIKE `askxuan_booking`.`event_outbox`;
CREATE TABLE IF NOT EXISTS `askxuan_message`.`event_outbox` LIKE `askxuan_booking`.`event_outbox`;

CREATE TABLE IF NOT EXISTS `askxuan_message`.`web_push_subscription` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` VARCHAR(32) NOT NULL,
  `audience` VARCHAR(16) NOT NULL,
  `endpoint_hash` BINARY(32) NOT NULL,
  `endpoint` VARCHAR(2048) NOT NULL,
  `p256dh` VARCHAR(128) NOT NULL,
  `auth` VARCHAR(32) NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_endpoint` (`endpoint_hash`),
  KEY `idx_web_push_user` (`user_id`),
  KEY `idx_web_push_audience` (`audience`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 初始化库中的演示历史事实仅登记为已发送基线，防止服务首次启动时重放旧通知。
INSERT IGNORE INTO `askxuan_booking`.`event_outbox`
  (`event_key`,`aggregate_type`,`aggregate_id`,`event_type`,`exchange_name`,`routing_key`,`payload`,`status`,`retry_count`,`next_retry_at`,`created_at`,`updated_at`,`sent_at`)
SELECT CONCAT('booking:',l.booking_id,':',IF(l.to_status='pending','created',l.to_status)),
       'booking',l.booking_id,CONCAT('booking.',IF(l.to_status='pending','created',l.to_status)),
       'booking.events','',JSON_OBJECT('baseline',TRUE),'sent',0,l.create_time,l.create_time,l.create_time,l.create_time
FROM `askxuan_booking`.`booking_status_log` l
WHERE l.to_status<>'pending_payment';
INSERT IGNORE INTO `askxuan_booking`.`event_outbox`
  (`event_key`,`aggregate_type`,`aggregate_id`,`event_type`,`exchange_name`,`routing_key`,`payload`,`status`,`retry_count`,`next_retry_at`,`created_at`,`updated_at`,`sent_at`)
SELECT CONCAT('consultation:',c.order_no,':paid'),'consultation',c.order_no,'consultation.paid',
       'consultation.events','',JSON_OBJECT('baseline',TRUE),'sent',0,c.valid_from,c.valid_from,c.valid_from,c.valid_from
FROM `askxuan_booking`.`consultation_order` c
WHERE c.payment_status='success' AND c.valid_from IS NOT NULL;
INSERT IGNORE INTO `askxuan_payment`.`event_outbox`
  (`event_key`,`aggregate_type`,`aggregate_id`,`event_type`,`exchange_name`,`routing_key`,`payload`,`status`,`retry_count`,`next_retry_at`,`created_at`,`updated_at`,`sent_at`)
SELECT CONCAT('payment:',p.payment_no,':',p.status),'payment',p.payment_no,CONCAT('payment.',p.status),
       'payment.events','',JSON_OBJECT('baseline',TRUE),'sent',0,p.update_time,p.create_time,p.update_time,p.update_time
FROM `askxuan_payment`.`payment` p
WHERE p.status IN ('success','failed','refunded');
INSERT IGNORE INTO `askxuan_diy`.`event_outbox`
  (`event_key`,`aggregate_type`,`aggregate_id`,`event_type`,`exchange_name`,`routing_key`,`payload`,`status`,`retry_count`,`next_retry_at`,`created_at`,`updated_at`,`sent_at`)
SELECT CONCAT('diy:blessing:',t.task_no,':dispatch'),'diy_blessing',t.task_no,'blessing.dispatch',
       'blessing.events','',JSON_OBJECT('baseline',TRUE),'sent',0,t.create_time,t.create_time,t.update_time,t.update_time
FROM `askxuan_diy`.`blessing_task` t
WHERE t.status='dispatched';
INSERT IGNORE INTO `askxuan_diy`.`event_outbox`
  (`event_key`,`aggregate_type`,`aggregate_id`,`event_type`,`exchange_name`,`routing_key`,`payload`,`status`,`retry_count`,`next_retry_at`,`created_at`,`updated_at`,`sent_at`)
SELECT CONCAT('diy:order:',o.order_no,':shipped'),'diy_order',o.order_no,'order.shipped',
       'order.events','',JSON_OBJECT('baseline',TRUE),'sent',0,o.update_time,o.create_time,o.update_time,o.update_time
FROM `askxuan_diy`.`diy_order` o
WHERE o.status='shipped';

-- ============================================================
-- 十二、评价域 askxuan_review（review/review_reply/review_report）
-- ============================================================
CREATE DATABASE IF NOT EXISTS `askxuan_review` DEFAULT CHARACTER SET utf8mb4;
USE `askxuan_review`;

-- Run with the existing review-service database account before deploying.
CREATE TABLE IF NOT EXISTS review_booking_context (
 booking_id VARCHAR(64) NOT NULL PRIMARY KEY,
 temple_code VARCHAR(64) NOT NULL DEFAULT '',
 temple_name VARCHAR(255) NOT NULL DEFAULT '',
 master_name VARCHAR(255) NOT NULL DEFAULT '',
 service_name VARCHAR(255) NOT NULL DEFAULT '',
 master_reply TEXT NOT NULL,
 INDEX idx_review_temple (temple_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;


CREATE TABLE IF NOT EXISTS `review` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `review_no` VARCHAR(32) NOT NULL COMMENT '评价单号',
  `user_id` VARCHAR(64) NOT NULL COMMENT '评价人ID',
  `target_type` VARCHAR(32) NOT NULL COMMENT 'booking/diy_order/shop_order',
  `target_id` VARCHAR(64) NOT NULL COMMENT '目标ID',
  `master_code` VARCHAR(16) NOT NULL DEFAULT '' COMMENT '关联法师编码（预约评价）',
  `rating` INT NOT NULL DEFAULT 5 COMMENT '评分 1-5',
  `content` VARCHAR(512) NOT NULL DEFAULT '' COMMENT '评价内容',
  `images` TEXT COMMENT '评价图片URL，JSON数组',
  `status` VARCHAR(32) NOT NULL DEFAULT 'normal' COMMENT 'normal/hidden',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_review_no` (`review_no`),
  UNIQUE KEY `uk_user_target` (`user_id`,`target_type`,`target_id`),
  KEY `idx_target` (`target_type`,`target_id`),
  KEY `idx_user` (`user_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='评价';

INSERT INTO `review` (`review_no`,`user_id`,`target_type`,`target_id`,`master_code`,`rating`,`content`,`images`,`status`,`create_time`) VALUES
('RV20260620001','1','booking','B20260615003','M002',5,'玄和道长（演示）的文化讲解清晰，整体体验安心。','["https://oss.askxuan.com/rv/1.jpg"]','normal','2026-06-20 18:00:00'),
('RV20260625002','2','booking','B20260628002','M003',4,'延澄法师（演示）的禅修讲解细致，整体体验不错。','[]','normal','2026-06-25 20:30:00'),
('RV20260628003','1','shop_order','SO20260620001','',5,'小叶紫檀手串品质很好，包装精美，非常满意！','["https://oss.askxuan.com/rv/2.jpg","https://oss.askxuan.com/rv/3.jpg"]','normal','2026-06-28 10:00:00');

CREATE TABLE IF NOT EXISTS `review_reply` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `review_id` BIGINT NOT NULL COMMENT '评价ID',
  `replier_type` VARCHAR(32) NOT NULL COMMENT 'temple_admin/master/platform',
  `replier_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '回复人ID',
  `content` VARCHAR(512) NOT NULL DEFAULT '' COMMENT '回复内容',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_review` (`review_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='评价回复';

INSERT INTO `review_reply` (`review_id`,`replier_type`,`replier_id`,`content`,`create_time`) VALUES
(1,'master','M002','感谢您的评价，愿福生无量。','2026-06-20 19:00:00');

CREATE TABLE IF NOT EXISTS `review_report` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `review_id` BIGINT NOT NULL COMMENT '评价ID',
  `reporter_id` VARCHAR(64) NOT NULL COMMENT '举报人ID',
  `reason` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '举报原因',
  `status` VARCHAR(32) NOT NULL DEFAULT 'pending' COMMENT 'pending/handled/rejected',
  `handle_result` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '处理结果',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_review` (`review_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='评价举报';

INSERT INTO `review_report` (`review_id`,`reporter_id`,`reason`,`status`,`create_time`) VALUES
(2,'T003','评价内容涉及不实信息','pending','2026-06-26 09:00:00');

-- ============================================================
-- 十三、审核域 askxuan_audit（audit_queue/audit_log/report/sensitive_word）
-- ============================================================
CREATE DATABASE IF NOT EXISTS `askxuan_audit` DEFAULT CHARACTER SET utf8mb4;
USE `askxuan_audit`;

CREATE TABLE IF NOT EXISTS `audit_queue` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `biz_type` VARCHAR(32) NOT NULL COMMENT 'design/temple/master/comment',
  `biz_id` VARCHAR(64) NOT NULL COMMENT '业务ID',
  `submitter_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '提交人ID',
  `content_snapshot` TEXT COMMENT '内容快照，JSON',
  `status` VARCHAR(32) NOT NULL DEFAULT 'pending' COMMENT 'pending/approved/rejected/first_pass/final_pass/pass',
  `auditor_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '审核人ID',
  `audit_time` DATETIME DEFAULT NULL COMMENT '审核时间',
  `audit_remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '审核备注',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_biz_type_id` (`biz_type`,`biz_id`),
  KEY `idx_biz` (`biz_type`,`biz_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='审核队列';

INSERT INTO `audit_queue` (`biz_type`,`biz_id`,`submitter_id`,`content_snapshot`,`status`,`create_time`) VALUES
('design','DD20260628001','1','{"name":"紫檀开光手串","materials":["小叶紫檀","蜜蜡佛头"]}','pending','2026-06-28 14:00:00'),
('temple','T005','T005','{"name":"普济禅寺","type":"汉传佛教","status":"待审核"}','pending','2026-06-29 10:00:00'),
('master','M005','T005','{"name":"慧闻法师（演示）","credential":"演示资质资料"}','pending','2026-06-29 11:00:00'),
('design','DD20260620002','2','{"name":"星月菩提手串","materials":["星月菩提","白水晶隔片"]}','approved','2026-06-20 15:00:00');

CREATE TABLE IF NOT EXISTS `audit_log` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `audit_id` BIGINT NOT NULL COMMENT '审核队列ID',
  `action` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '动作 approve/reject/submit',
  `operator_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人ID',
  `remark` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_audit` (`audit_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='审核日志';

INSERT INTO `audit_log` (`audit_id`,`action`,`operator_id`,`remark`,`create_time`) VALUES
(4,'approve','ADMIN001','设计审核通过','2026-06-20 16:00:00');

CREATE TABLE IF NOT EXISTS `report` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `reporter_id` VARCHAR(64) NOT NULL COMMENT '举报人ID',
  `target_type` VARCHAR(32) NOT NULL COMMENT 'design/comment/master/temple',
  `target_id` VARCHAR(64) NOT NULL COMMENT '目标ID',
  `reason` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '举报原因',
  `evidence_urls` TEXT COMMENT '证据图片URL，JSON数组',
  `status` VARCHAR(32) NOT NULL DEFAULT 'pending' COMMENT 'pending/handled/rejected',
  `handler_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '处理人ID',
  `handle_result` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '处理结果',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_target` (`target_type`,`target_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='举报';

INSERT INTO `report` (`reporter_id`,`target_type`,`target_id`,`reason`,`evidence_urls`,`status`,`handler_id`,`handle_result`,`create_time`) VALUES
('2','design','DD20260615001','设计涉及侵权','["https://oss.askxuan.com/report/1.jpg"]','pending','','','2026-06-26 09:00:00'),
('1','comment','RV20260610005','评论内容含不当言论','[]','handled','ADMIN001','已删除违规评论','2026-06-22 14:00:00');

CREATE TABLE IF NOT EXISTS `sensitive_word` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `word` VARCHAR(64) NOT NULL COMMENT '敏感词',
  `category` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '分类 religious/political/vulgar/advertising',
  `status` VARCHAR(32) NOT NULL DEFAULT 'enabled' COMMENT 'enabled/disabled',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_word` (`word`),
  KEY `idx_category_status` (`category`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='敏感词';

INSERT INTO `sensitive_word` (`word`,`category`,`status`,`create_time`) VALUES
('邪教','religious','enabled','2026-07-01 00:00:00'),
('反动','political','enabled','2026-07-01 00:00:00'),
('色情','vulgar','enabled','2026-07-01 00:00:00'),
('加微信','advertising','enabled','2026-07-01 00:00:00'),
('代购','advertising','disabled','2026-07-01 00:00:00');

-- ============================================================
-- 十四、物流域 askxuan_logistics（express_company/freight_template/logistics_track）
-- ============================================================
CREATE DATABASE IF NOT EXISTS `askxuan_logistics` DEFAULT CHARACTER SET utf8mb4;
USE `askxuan_logistics`;

CREATE TABLE IF NOT EXISTS `express_company` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(32) NOT NULL COMMENT '快递公司编码',
  `name` VARCHAR(64) NOT NULL COMMENT '名称',
  `logo_url` VARCHAR(255) NOT NULL DEFAULT '' COMMENT 'LOGO',
  `customer_service` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '客服电话',
  `sort` INT NOT NULL DEFAULT 0 COMMENT '排序',
  `status` VARCHAR(32) NOT NULL DEFAULT 'enabled' COMMENT 'enabled/disabled',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='快递公司';

INSERT INTO `express_company` (`code`,`name`,`logo_url`,`customer_service`,`sort`,`status`,`create_time`) VALUES
('SF','顺丰速运','https://oss.askxuan.com/express/sf.png','95338',1,'enabled','2026-07-01 00:00:00'),
('ZTO','中通快递','https://oss.askxuan.com/express/zto.png','95311',2,'enabled','2026-07-01 00:00:00'),
('YTO','圆通速递','https://oss.askxuan.com/express/yto.png','95554',3,'enabled','2026-07-01 00:00:00'),
('EMS','EMS','https://oss.askxuan.com/express/ems.png','11183',4,'enabled','2026-07-01 00:00:00');

CREATE TABLE IF NOT EXISTS `freight_template` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(64) NOT NULL COMMENT '模板名称',
  `type` VARCHAR(32) NOT NULL DEFAULT 'by_weight' COMMENT 'by_weight/by_piece',
  `free_shipping` TINYINT NOT NULL DEFAULT 0 COMMENT '0否 1包邮',
  `config` TEXT COMMENT '计费配置，JSON',
  `status` VARCHAR(32) NOT NULL DEFAULT 'enabled' COMMENT 'enabled/disabled',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='运费模板';

INSERT INTO `freight_template` (`name`,`type`,`free_shipping`,`config`,`status`,`create_time`) VALUES
('全国包邮','by_weight',1,'{"default":{"firstWeight":1,"firstFee":0,"continueWeight":1,"continueFee":0}}','enabled','2026-07-01 00:00:00'),
('偏远地区加价','by_weight',0,'{"default":{"firstWeight":1,"firstFee":8,"continueWeight":1,"continueFee":2},"remote":{"firstWeight":1,"firstFee":15,"continueWeight":1,"continueFee":5}}','enabled','2026-07-01 00:00:00');

CREATE TABLE IF NOT EXISTS `logistics_track` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `tracking_no` VARCHAR(64) NOT NULL COMMENT '物流单号',
  `express_code` VARCHAR(32) NOT NULL COMMENT '快递公司编码',
  `express_name` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '快递公司名称',
  `biz_type` VARCHAR(32) NOT NULL DEFAULT '' COMMENT 'order/diy',
  `biz_no` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '业务单号',
  `status` VARCHAR(32) NOT NULL DEFAULT 'pending' COMMENT 'pending/in_transit/delivered/signed',
  `traces` TEXT COMMENT '轨迹节点，JSON数组',
  `last_sync_time` DATETIME DEFAULT NULL COMMENT '最后同步时间',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tracking_no` (`tracking_no`),
  KEY `idx_biz` (`biz_type`,`biz_no`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='物流轨迹';

INSERT INTO `logistics_track` (`tracking_no`,`express_code`,`express_name`,`biz_type`,`biz_no`,`status`,`traces`,`last_sync_time`,`create_time`,`update_time`) VALUES
('SF1234567890','SF','顺丰速运','order','SO20260620001','in_transit','[{"time":"2026-06-20 10:00:00","desc":"顺丰已揽收"},{"time":"2026-06-20 18:00:00","desc":"快件已到达杭州转运中心"}]','2026-06-20 18:00:00','2026-06-20 10:00:00','2026-06-20 18:00:00'),
('ZTO9876543210','ZTO','中通快递','diy','DIY20260615005','signed','[{"time":"2026-06-15 09:00:00","desc":"中通已揽收"},{"time":"2026-06-16 12:00:00","desc":"快件已派送"},{"time":"2026-06-16 15:30:00","desc":"已签收，本人签收"}]','2026-06-16 15:30:00','2026-06-15 09:00:00','2026-06-16 15:30:00');

-- ============================================================
-- 十五、营销域 askxuan_marketing（coupon/coupon_record/activity/banner/recommend）
-- ============================================================
CREATE DATABASE IF NOT EXISTS `askxuan_marketing` DEFAULT CHARACTER SET utf8mb4;
USE `askxuan_marketing`;

CREATE TABLE IF NOT EXISTS `banner` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `title` VARCHAR(64) NOT NULL COMMENT '标题',
  `image_url` VARCHAR(255) NOT NULL COMMENT '图片URL',
  `link_type` VARCHAR(32) NOT NULL DEFAULT '' COMMENT 'temple/master/product/diy/ad_landing',
  `link_value` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '跳转目标',
  `sort` INT NOT NULL DEFAULT 0 COMMENT '排序',
  `status` VARCHAR(32) NOT NULL DEFAULT 'enabled' COMMENT 'enabled/disabled',
  `start_time` DATETIME DEFAULT NULL COMMENT '开始时间',
  `end_time` DATETIME DEFAULT NULL COMMENT '结束时间',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_status_sort` (`status`,`sort`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Banner';

INSERT INTO `banner` (`title`,`image_url`,`link_type`,`link_value`,`sort`,`status`,`start_time`,`end_time`,`create_time`) VALUES
('灵隐寺祈福法会','/banners/lingyin.jpg','temple','T001',1,'enabled','2026-07-01 00:00:00','2026-07-31 23:59:59','2026-06-28 10:00:00'),
('新人首单立减','/banners/newuser.jpg','ad_landing','/promo/newuser',2,'enabled','2026-07-01 00:00:00','2026-12-31 23:59:59','2026-06-28 10:05:00');

CREATE TABLE IF NOT EXISTS `recommend` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `type` VARCHAR(32) NOT NULL COMMENT 'temple/master/product',
  `target_id` VARCHAR(32) NOT NULL COMMENT '目标ID',
  `sort` INT NOT NULL DEFAULT 0 COMMENT '排序',
  `status` VARCHAR(32) NOT NULL DEFAULT 'enabled' COMMENT 'enabled/disabled',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_type_status` (`type`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='推荐位';

INSERT INTO `recommend` (`type`,`target_id`,`sort`,`status`,`create_time`) VALUES
('temple','T001',1,'enabled','2026-06-28 10:00:00'),
('temple','T003',2,'enabled','2026-06-28 10:00:00'),
('master','M001',1,'enabled','2026-06-28 10:00:00');

CREATE TABLE IF NOT EXISTS `activity` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(64) NOT NULL COMMENT '活动名称',
  `type` VARCHAR(32) NOT NULL COMMENT 'limited_discount/festival/temple_event',
  `start_time` DATETIME DEFAULT NULL COMMENT '开始时间',
  `end_time` DATETIME DEFAULT NULL COMMENT '结束时间',
  `config` TEXT COMMENT '活动配置，JSON',
  `status` VARCHAR(32) NOT NULL DEFAULT 'enabled' COMMENT 'enabled/disabled',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='营销活动';

INSERT INTO `activity` (`name`,`type`,`start_time`,`end_time`,`config`,`status`,`create_time`) VALUES
('中元节祈福活动','festival','2026-08-01 00:00:00','2026-08-15 23:59:59','{"discount":0.9}','enabled','2026-06-28 10:00:00'),
('灵隐寺盂兰盆法会','temple_event','2026-08-10 09:00:00','2026-08-10 17:00:00','{"templeId":"T001"}','enabled','2026-06-28 10:00:00');

CREATE TABLE IF NOT EXISTS `coupon` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `coupon_no` VARCHAR(32) NOT NULL COMMENT '优惠券编码',
  `name` VARCHAR(64) NOT NULL COMMENT '名称',
  `type` VARCHAR(32) NOT NULL COMMENT 'full_reduce/discount/new_user/category',
  `value` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '面额/折扣',
  `min_amount` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '使用门槛',
  `category_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '限定分类',
  `start_time` DATETIME DEFAULT NULL COMMENT '开始时间',
  `end_time` DATETIME DEFAULT NULL COMMENT '结束时间',
  `total_count` INT NOT NULL DEFAULT 0 COMMENT '发放总量',
  `received_count` INT NOT NULL DEFAULT 0 COMMENT '已领取数',
  `status` VARCHAR(32) NOT NULL DEFAULT 'enabled' COMMENT 'enabled/disabled',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_coupon_no` (`coupon_no`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='优惠券';

INSERT INTO `coupon` (`coupon_no`,`name`,`type`,`value`,`min_amount`,`start_time`,`end_time`,`total_count`,`received_count`,`status`,`create_time`) VALUES
('C20260700001','新人满100减20','new_user',20.00,100.00,'2026-07-01 00:00:00','2026-12-31 23:59:59',1000,12,'enabled','2026-06-28 10:00:00'),
('C20260700002','法事8折券','discount',0.80,0.00,'2026-07-01 00:00:00','2026-08-31 23:59:59',500,3,'enabled','2026-06-28 10:00:00');

CREATE TABLE IF NOT EXISTS `coupon_record` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `coupon_id` BIGINT NOT NULL COMMENT '优惠券ID',
  `coupon_no` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '优惠券编码',
  `user_id` VARCHAR(64) NOT NULL COMMENT '用户ID',
  `status` VARCHAR(32) NOT NULL DEFAULT 'unused' COMMENT 'unused/used/expired',
  `order_no` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '核销订单号',
  `use_time` DATETIME DEFAULT NULL COMMENT '核销时间',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_user_status` (`user_id`,`status`),
  KEY `idx_coupon` (`coupon_id`),
  UNIQUE KEY `uk_coupon_user` (`coupon_id`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='领券记录';

INSERT INTO `coupon_record` (`coupon_id`,`coupon_no`,`user_id`,`status`,`create_time`) VALUES
(1,'C20260700001','1','unused','2026-06-29 09:00:00');

-- ============================================================
-- 十六、AI域 askxuan_ai（ai_session/ai_message/ai_skill）
-- ============================================================
CREATE DATABASE IF NOT EXISTS `askxuan_ai` DEFAULT CHARACTER SET utf8mb4;
USE `askxuan_ai`;

CREATE TABLE IF NOT EXISTS askxuan_ai.catalog_translation (
 kind VARCHAR(32) NOT NULL,
 resource_id VARCHAR(32) NOT NULL,
 source_revision CHAR(64) NOT NULL,
 status VARCHAR(16) NOT NULL DEFAULT 'missing',
 version BIGINT NOT NULL DEFAULT 0,
 fields JSON NULL,
 published_fields JSON NULL,
 published_source_revision CHAR(64) NULL,
 published_source_fingerprints JSON NULL,
 editor_id BIGINT NULL,
 published_by BIGINT NULL,
 published_at DATETIME(6) NULL,
 lease_until DATETIME(6) NULL,
 updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
 PRIMARY KEY (kind,resource_id),
 KEY idx_catalog_translation_queue (status,lease_until,updated_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS askxuan_order.catalog_checkout_snapshot (
  id BIGINT NOT NULL PRIMARY KEY,
  payload JSON NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
CREATE TABLE IF NOT EXISTS askxuan_payment.catalog_checkout_snapshot LIKE askxuan_order.catalog_checkout_snapshot;
CREATE TABLE IF NOT EXISTS askxuan_marketing.catalog_checkout_snapshot LIKE askxuan_order.catalog_checkout_snapshot;

CREATE TABLE IF NOT EXISTS `ai_skill` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(32) NOT NULL COMMENT '技能编码',
  `category` VARCHAR(32) NOT NULL DEFAULT 'divination',
  `name` VARCHAR(64) NOT NULL COMMENT '技能名称',
  `version` VARCHAR(32) NOT NULL DEFAULT '1.0.0',
  `description` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '描述',
  `icon` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '图标',
  `source_type` VARCHAR(32) NOT NULL DEFAULT 'builtin',
  `source_ref` VARCHAR(255) NOT NULL DEFAULT '',
  `prompt_template` TEXT COMMENT '提示词模板',
  `input_schema` JSON NULL,
	`routing_keywords` JSON NULL,
  `capabilities` JSON NULL,
  `tool_config` JSON NULL,
  `risk_level` VARCHAR(16) NOT NULL DEFAULT 'medium',
  `sort_order` INT NOT NULL DEFAULT 0,
  `status` VARCHAR(32) NOT NULL DEFAULT 'enabled' COMMENT 'enabled/disabled',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='AI技能配置';

INSERT INTO `ai_skill` (`code`,`name`,`description`,`icon`,`prompt_template`,`status`,`create_time`) VALUES
('general','直接问事','不限定术数方向的日常问事入口','/icons/general.png','你是问玄东方的AI问事助手。请以审慎、尊重的方式回应，不把玄学内容表述为确定事实，也不替代医疗、法律或财务专业建议。','enabled','2026-07-13 10:00:00'),
('bazi','八字命理','依据生辰八字推演命格运势','/icons/bazi.png','你是一位精通八字命理的师傅，请根据用户八字解答...','enabled','2026-06-28 10:00:00'),
('marriage','姻缘测算','测算姻缘婚恋走势','/icons/marriage.png','你是一位姻缘测算师，请根据用户信息解答感情问题...','enabled','2026-06-28 10:00:00'),
('tarot','塔罗牌','塔罗牌占卜指引','/icons/tarot.png','你是一位塔罗牌占卜师，请为用户抽牌并解读...','enabled','2026-06-28 10:00:00'),
('fengshui','风水分析','居家风水布局建议','/icons/fengshui.png','你是一位风水师，请根据用户描述分析风水布局...','enabled','2026-06-28 10:00:00'),
('qimen','奇门遁甲','奇门遁甲预测决策','/icons/qimen.png','你是一位奇门遁甲大师，请根据用户问题起局预测...','enabled','2026-06-28 10:00:00'),
('ziwei','紫微斗数','紫微斗数命盘解析','/icons/ziwei.png','你是一位紫微斗数师傅，请根据用户命盘解析运势...','enabled','2026-06-28 10:00:00'),
('liuyao','六爻梅花','六爻梅花易数占断','/icons/liuyao.png','你是一位六爻梅花易数师傅，请根据用户问题起卦占断...','enabled','2026-06-28 10:00:00');

UPDATE `ai_skill` SET `category`='assistant',`source_ref`='askxuan/general',`input_schema`=JSON_OBJECT('fields',JSON_ARRAY()),`capabilities`=JSON_ARRAY('chat','stream'),`tool_config`=JSON_OBJECT('enabled',FALSE),`risk_level`='low',`sort_order`=0 WHERE `code`='general';
UPDATE `ai_skill` SET `source_type`='skill_repo',`source_ref`='ai-module-skills/bazi-skill@112a5d8',`input_schema`=JSON_OBJECT('fields',JSON_ARRAY(JSON_OBJECT('key','birthDate','label','出生日期','type','date','required',TRUE),JSON_OBJECT('key','birthTime','label','出生时间','type','time','required',FALSE),JSON_OBJECT('key','calendarType','label','历法','type','select','required',TRUE,'options',JSON_ARRAY(JSON_OBJECT('value','solar','label','公历'),JSON_OBJECT('value','lunar','label','农历'))),JSON_OBJECT('key','gender','label','性别','type','select','required',TRUE,'options',JSON_ARRAY(JSON_OBJECT('value','male','label','男'),JSON_OBJECT('value','female','label','女'),JSON_OBJECT('value','other','label','其他'))),JSON_OBJECT('key','birthplace','label','出生地','type','text','required',TRUE))),`capabilities`=JSON_ARRAY('chat','stream','structured_input','mcp'),`tool_config`=JSON_OBJECT('enabled',FALSE,'server','taibu','tool','bazi'),`sort_order`=10 WHERE `code`='bazi';
UPDATE `ai_skill` SET `source_type`='skill_repo',`source_ref`='ai-module-skills/yinyuan-skills@b091c88',`input_schema`=JSON_OBJECT('fields',JSON_ARRAY(JSON_OBJECT('key','mode','label','测算方式','type','select','required',TRUE,'options',JSON_ARRAY(JSON_OBJECT('value','personal','label','个人姻缘'),JSON_OBJECT('value','matching','label','双方合盘'))),JSON_OBJECT('key','birthDate','label','你的出生日期','type','date','required',FALSE),JSON_OBJECT('key','partnerBirthDate','label','对方出生日期','type','date','required',FALSE))),`capabilities`=JSON_ARRAY('chat','stream','structured_input'),`tool_config`=JSON_OBJECT('enabled',FALSE),`sort_order`=20 WHERE `code`='marriage';
UPDATE `ai_skill` SET `source_type`='skill_repo',`source_ref`='ai-module-skills/tarot-skill@2d15f52',`input_schema`=JSON_OBJECT('fields',JSON_ARRAY(JSON_OBJECT('key','spread','label','牌阵','type','select','required',TRUE,'options',JSON_ARRAY(JSON_OBJECT('value','single','label','单牌'),JSON_OBJECT('value','three','label','三牌阵'),JSON_OBJECT('value','love','label','爱情牌阵'))))),`capabilities`=JSON_ARRAY('chat','stream','structured_input','mcp'),`tool_config`=JSON_OBJECT('enabled',FALSE,'server','taibu','tool','tarot'),`sort_order`=30 WHERE `code`='tarot';
UPDATE `ai_skill` SET `source_type`='skill_repo',`source_ref`='ai-module-skills/fengshui.skill@dc6ffb4',`input_schema`=JSON_OBJECT('fields',JSON_ARRAY(JSON_OBJECT('key','scene','label','场景','type','select','required',TRUE,'options',JSON_ARRAY(JSON_OBJECT('value','home','label','住宅'),JSON_OBJECT('value','office','label','办公'),JSON_OBJECT('value','shop','label','商铺'))),JSON_OBJECT('key','location','label','地点','type','text','required',FALSE),JSON_OBJECT('key','orientation','label','朝向','type','text','required',FALSE))),`capabilities`=JSON_ARRAY('chat','stream','structured_input'),`tool_config`=JSON_OBJECT('enabled',FALSE),`sort_order`=40 WHERE `code`='fengshui';
UPDATE `ai_skill` SET `source_type`='skill_repo',`source_ref`='ai-module-skills/Numerologist_skills/qimen-dunjia@ea28c3f',`input_schema`=JSON_OBJECT('fields',JSON_ARRAY(JSON_OBJECT('key','eventTime','label','起局时间','type','datetime','required',TRUE),JSON_OBJECT('key','location','label','所在地','type','text','required',TRUE))),`capabilities`=JSON_ARRAY('chat','stream','structured_input','mcp'),`tool_config`=JSON_OBJECT('enabled',FALSE,'server','taibu','tool','qimen'),`sort_order`=50 WHERE `code`='qimen';
UPDATE `ai_skill` SET `source_type`='skill_repo',`source_ref`='ai-module-skills/Numerologist_skills/ziwei-doushu@ea28c3f',`input_schema`=JSON_OBJECT('fields',JSON_ARRAY(JSON_OBJECT('key','birthDate','label','出生日期','type','date','required',TRUE),JSON_OBJECT('key','birthTime','label','出生时间','type','time','required',TRUE),JSON_OBJECT('key','calendarType','label','历法','type','select','required',TRUE,'options',JSON_ARRAY(JSON_OBJECT('value','solar','label','公历'),JSON_OBJECT('value','lunar','label','农历'))),JSON_OBJECT('key','gender','label','性别','type','select','required',TRUE,'options',JSON_ARRAY(JSON_OBJECT('value','male','label','男'),JSON_OBJECT('value','female','label','女'))),JSON_OBJECT('key','birthplace','label','出生地','type','text','required',TRUE))),`capabilities`=JSON_ARRAY('chat','stream','structured_input','mcp'),`tool_config`=JSON_OBJECT('enabled',FALSE,'server','taibu','tool','ziwei'),`sort_order`=60 WHERE `code`='ziwei';
UPDATE `ai_skill` SET `source_type`='skill_repo',`source_ref`='ai-module-skills/taibu@4ef4d7a',`input_schema`=JSON_OBJECT('fields',JSON_ARRAY(JSON_OBJECT('key','method','label','起卦方式','type','select','required',TRUE,'options',JSON_ARRAY(JSON_OBJECT('value','time','label','时间起卦'),JSON_OBJECT('value','numbers','label','数字起卦'),JSON_OBJECT('value','manual','label','手动起卦'))))),`capabilities`=JSON_ARRAY('chat','stream','structured_input','mcp'),`tool_config`=JSON_OBJECT('enabled',FALSE,'server','taibu','tool','liuyao'),`sort_order`=70 WHERE `code`='liuyao';

CREATE TABLE IF NOT EXISTS `ai_session` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `session_no` VARCHAR(32) NOT NULL COMMENT '会话编码',
  `user_id` VARCHAR(64) NOT NULL COMMENT '用户ID',
  `skill_code` VARCHAR(32) NOT NULL COMMENT '技能编码',
	`selection_mode` VARCHAR(16) NOT NULL DEFAULT 'explicit',
	`skill_version` VARCHAR(32) NOT NULL DEFAULT '',
  `title` VARCHAR(100) NOT NULL DEFAULT '新对话' COMMENT '会话标题',
  `status` VARCHAR(32) NOT NULL DEFAULT 'active' COMMENT 'active/closed',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_session_no` (`session_no`),
  KEY `idx_user` (`user_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='AI会话';

INSERT INTO `ai_session` (`session_no`,`user_id`,`skill_code`,`title`,`status`,`create_time`,`update_time`) VALUES
('AI20260630001','1','bazi','今年的事业运势','active','2026-06-30 09:00:00','2026-06-30 09:00:00');

CREATE TABLE IF NOT EXISTS `ai_message` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `session_id` BIGINT NOT NULL COMMENT '会话ID',
  `role` VARCHAR(32) NOT NULL COMMENT 'user/assistant',
  `content` TEXT COMMENT '消息内容',
  `input_json` JSON NULL COMMENT '技能结构化输入快照',
	`attachments_json` JSON NULL COMMENT '图片附件快照',
	`run_id` BIGINT NOT NULL DEFAULT 0,
  `tokens` INT NOT NULL DEFAULT 0 COMMENT 'token消耗',
  `prompt_tokens` INT NOT NULL DEFAULT 0,
  `completion_tokens` INT NOT NULL DEFAULT 0,
  `provider` VARCHAR(32) NOT NULL DEFAULT '',
  `model` VARCHAR(128) NOT NULL DEFAULT '',
  `cost_micros` BIGINT NOT NULL DEFAULT 0,
  `finish_reason` VARCHAR(32) NOT NULL DEFAULT '',
  `status` VARCHAR(16) NOT NULL DEFAULT 'completed' COMMENT 'pending/completed/failed',
	`stage` VARCHAR(32) NOT NULL DEFAULT '',
  `error_message` VARCHAR(255) NOT NULL DEFAULT '' COMMENT 'Provider失败原因',
  `retry_count` INT NOT NULL DEFAULT 0 COMMENT '重试次数',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_session` (`session_id`),
  KEY `idx_message_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='AI消息';

CREATE TABLE IF NOT EXISTS `ai_run` (
	`id` BIGINT NOT NULL AUTO_INCREMENT,
	`run_no` VARCHAR(40) NOT NULL,
	`session_id` BIGINT NOT NULL,
	`message_id` BIGINT NOT NULL,
	`user_id` VARCHAR(64) NOT NULL,
	`skill_code` VARCHAR(32) NOT NULL,
	`skill_version` VARCHAR(32) NOT NULL DEFAULT '',
	`selection_mode` VARCHAR(16) NOT NULL DEFAULT 'explicit',
	`provider` VARCHAR(32) NOT NULL DEFAULT '',
	`model` VARCHAR(128) NOT NULL DEFAULT '',
	`status` VARCHAR(16) NOT NULL DEFAULT 'running',
	`stage` VARCHAR(32) NOT NULL DEFAULT 'accepted',
	`reasoning_tokens` INT NOT NULL DEFAULT 0,
	`error_message` VARCHAR(255) NOT NULL DEFAULT '',
	`started_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
	`completed_at` DATETIME(3) NULL,
	PRIMARY KEY (`id`), UNIQUE KEY `uk_run_no` (`run_no`), KEY `idx_message` (`message_id`),
	KEY `idx_user_started` (`user_id`,`started_at`), KEY `idx_session` (`session_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='AI智能体运行记录';

CREATE TABLE IF NOT EXISTS `ai_tool_call` (
	`id` BIGINT NOT NULL AUTO_INCREMENT,
	`run_id` BIGINT NOT NULL,
	`server_code` VARCHAR(32) NOT NULL,
	`tool_name` VARCHAR(64) NOT NULL,
	`arguments_summary` JSON NULL,
	`result_summary` TEXT,
	`status` VARCHAR(16) NOT NULL DEFAULT 'running',
	`latency_ms` INT NOT NULL DEFAULT 0,
	`error_message` VARCHAR(255) NOT NULL DEFAULT '',
	`create_time` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
	`complete_time` DATETIME(3) NULL,
	PRIMARY KEY (`id`), KEY `idx_run_tool` (`run_id`,`tool_name`), KEY `idx_status_time` (`status`,`create_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='AI受控工具调用轨迹';

INSERT INTO `ai_message` (`session_id`,`role`,`content`,`tokens`,`status`,`create_time`) VALUES
(1,'user','请帮我看看今年的事业运势',0,'completed','2026-06-30 09:01:00'),
(1,'assistant','好的，请问您的出生年月日时是？',0,'completed','2026-06-30 09:01:05');

CREATE TABLE IF NOT EXISTS `ai_usage_counter` (
  `user_id` VARCHAR(64) NOT NULL,
  `bucket_type` VARCHAR(16) NOT NULL COMMENT 'minute/day',
  `bucket_start` DATETIME NOT NULL,
  `request_count` INT NOT NULL DEFAULT 0,
  `total_tokens` BIGINT NOT NULL DEFAULT 0,
  `cost_micros` BIGINT NOT NULL DEFAULT 0,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`user_id`,`bucket_type`,`bucket_start`),
  KEY `idx_bucket` (`bucket_type`,`bucket_start`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='AI用户额度计数';

CREATE TABLE IF NOT EXISTS `ai_usage_log` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` VARCHAR(64) NOT NULL,
  `session_id` BIGINT NOT NULL,
  `message_id` BIGINT NOT NULL,
  `skill_code` VARCHAR(32) NOT NULL,
  `provider` VARCHAR(32) NOT NULL,
  `model` VARCHAR(128) NOT NULL DEFAULT '',
  `prompt_tokens` INT NOT NULL DEFAULT 0,
  `completion_tokens` INT NOT NULL DEFAULT 0,
  `total_tokens` INT NOT NULL DEFAULT 0,
  `cost_micros` BIGINT NOT NULL DEFAULT 0,
  `status` VARCHAR(16) NOT NULL,
  `latency_ms` INT NOT NULL DEFAULT 0,
  `error_message` VARCHAR(255) NOT NULL DEFAULT '',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_message` (`message_id`),
  KEY `idx_user_time` (`user_id`,`create_time`),
  KEY `idx_provider_time` (`provider`,`create_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='AI调用与成本明细';

-- ============================================================
-- 十七、媒体域 askxuan_media（media_asset/live_room）
-- ============================================================
CREATE DATABASE IF NOT EXISTS `askxuan_media` DEFAULT CHARACTER SET utf8mb4;
USE `askxuan_media`;

CREATE TABLE IF NOT EXISTS `media_asset` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `media_no` VARCHAR(32) NOT NULL,
  `owner_id` VARCHAR(64) NOT NULL,
  `media_type` VARCHAR(16) NOT NULL COMMENT 'image/video/audio',
  `content_type` VARCHAR(128) NOT NULL DEFAULT '',
  `file_name` VARCHAR(255) NOT NULL DEFAULT '',
  `object_name` VARCHAR(512) NOT NULL,
  `provider` VARCHAR(32) NOT NULL DEFAULT 'local_minio',
  `provider_task_id` VARCHAR(128) NOT NULL DEFAULT '',
  `status` VARCHAR(16) NOT NULL DEFAULT 'uploading' COMMENT 'uploading/uploaded/processing/ready/failed',
  `audit_status` VARCHAR(16) NOT NULL DEFAULT 'pending' COMMENT 'pending/approved/rejected',
  `playback_url` VARCHAR(1000) NOT NULL DEFAULT '',
  `cover_url` VARCHAR(1000) NOT NULL DEFAULT '',
  `cover_media_id` BIGINT NOT NULL DEFAULT 0,
  `duration` DECIMAL(10,3) NOT NULL DEFAULT 0,
  `file_size` BIGINT NOT NULL DEFAULT 0,
  `error_message` VARCHAR(500) NOT NULL DEFAULT '',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_media_no` (`media_no`),
  UNIQUE KEY `uk_object_name` (`object_name`),
  KEY `idx_owner_status` (`owner_id`,`status`),
  KEY `idx_audit_status` (`audit_status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='统一媒体资产';

CREATE TABLE IF NOT EXISTS `live_room` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `room_no` VARCHAR(32) NOT NULL,
  `owner_id` VARCHAR(64) NOT NULL,
  `master_id` VARCHAR(64) NOT NULL,
  `title` VARCHAR(120) NOT NULL,
  `cover_media_id` BIGINT NOT NULL DEFAULT 0,
  `provider` VARCHAR(32) NOT NULL DEFAULT 'disabled',
  `status` VARCHAR(16) NOT NULL DEFAULT 'created' COMMENT 'created/live/ended/failed',
  `openim_group_id` VARCHAR(128) NOT NULL DEFAULT '',
  `push_url` VARCHAR(1000) NOT NULL DEFAULT '',
  `watch_url` VARCHAR(1000) NOT NULL DEFAULT '',
  `provider_room_id` VARCHAR(128) NOT NULL DEFAULT '',
  `started_at` DATETIME NULL,
  `ended_at` DATETIME NULL,
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_room_no` (`room_no`),
  KEY `idx_master_status` (`master_id`,`status`),
  KEY `idx_openim_group` (`openim_group_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='直播房间';

-- ============================================================
-- 十八、社区域 askxuan_community（post/post_asset/post_like/post_comment/master_follow）
-- ============================================================
CREATE DATABASE IF NOT EXISTS `askxuan_community` DEFAULT CHARACTER SET utf8mb4;
USE `askxuan_community`;

CREATE TABLE IF NOT EXISTS `post` (
  `id` BIGINT NOT NULL AUTO_INCREMENT, `post_no` VARCHAR(32) NOT NULL, `master_id` VARCHAR(64) NOT NULL, `owner_id` VARCHAR(64) NOT NULL,
  `type` VARCHAR(16) NOT NULL, `title` VARCHAR(120) NOT NULL, `content` TEXT, `cover_media_id` BIGINT NOT NULL DEFAULT 0,
  `belief_code` VARCHAR(32) NOT NULL DEFAULT '', `status` VARCHAR(16) NOT NULL DEFAULT 'draft', `audit_id` BIGINT NOT NULL DEFAULT 0,
  `audit_remark` VARCHAR(255) NOT NULL DEFAULT '', `like_count` BIGINT NOT NULL DEFAULT 0, `comment_count` BIGINT NOT NULL DEFAULT 0,
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`), UNIQUE KEY `uk_post_no` (`post_no`), KEY `idx_feed` (`status`,`create_time`), KEY `idx_master_status` (`master_id`,`status`), KEY `idx_belief` (`belief_code`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='大师广场帖子';
CREATE TABLE IF NOT EXISTS `post_asset` (
  `id` BIGINT NOT NULL AUTO_INCREMENT, `post_no` VARCHAR(32) NOT NULL, `media_id` BIGINT NOT NULL, `asset_type` VARCHAR(16) NOT NULL, `sort` INT NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`), UNIQUE KEY `uk_post_media` (`post_no`,`media_id`), KEY `idx_post_sort` (`post_no`,`sort`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='帖子媒体引用';
CREATE TABLE IF NOT EXISTS `post_like` (`post_no` VARCHAR(32) NOT NULL, `user_id` VARCHAR(64) NOT NULL, `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, PRIMARY KEY (`post_no`,`user_id`), KEY `idx_user` (`user_id`,`create_time`)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='帖子点赞';
CREATE TABLE IF NOT EXISTS `post_comment` (
  `id` BIGINT NOT NULL AUTO_INCREMENT, `comment_no` VARCHAR(32) NOT NULL, `post_no` VARCHAR(32) NOT NULL, `user_id` VARCHAR(64) NOT NULL, `content` VARCHAR(500) NOT NULL,
  `status` VARCHAR(16) NOT NULL DEFAULT 'pending', `audit_id` BIGINT NOT NULL DEFAULT 0, `audit_remark` VARCHAR(255) NOT NULL DEFAULT '',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`), UNIQUE KEY `uk_comment_no` (`comment_no`), KEY `idx_post_status` (`post_no`,`status`,`create_time`), KEY `idx_audit` (`status`,`create_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='帖子评论';
CREATE TABLE IF NOT EXISTS `master_follow` (`master_id` VARCHAR(64) NOT NULL, `user_id` VARCHAR(64) NOT NULL, `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, PRIMARY KEY (`master_id`,`user_id`), KEY `idx_user` (`user_id`,`create_time`)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户关注大师';

-- ============================================================
-- 十九、系统域 askxuan_system（operation_log/dictionary/system_config）
-- ============================================================
CREATE DATABASE IF NOT EXISTS `askxuan_system` DEFAULT CHARACTER SET utf8mb4;
USE `askxuan_system`;

CREATE TABLE IF NOT EXISTS `operation_log` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `operator_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人ID',
  `operator_type` VARCHAR(32) NOT NULL DEFAULT '' COMMENT 'admin/user/system',
  `module` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '模块',
  `action` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '动作',
  `target_type` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '目标类型',
  `target_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '目标ID',
  `request` TEXT COMMENT '请求参数',
  `response` TEXT COMMENT '响应结果',
  `ip` VARCHAR(64) NOT NULL DEFAULT '' COMMENT 'IP地址',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_operator` (`operator_id`),
  KEY `idx_module` (`module`),
  KEY `idx_create_time` (`create_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='操作日志';

CREATE TABLE IF NOT EXISTS `dictionary` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `dict_code` VARCHAR(64) NOT NULL COMMENT '字典编码',
  `dict_name` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '字典名称',
  `item_key` VARCHAR(64) NOT NULL COMMENT '项键',
  `item_value` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '项值',
  `sort` INT NOT NULL DEFAULT 0 COMMENT '排序',
  `status` VARCHAR(32) NOT NULL DEFAULT 'enabled' COMMENT 'enabled/disabled',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_dict_code` (`dict_code`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='数据字典';

INSERT INTO `dictionary` (`dict_code`,`dict_name`,`item_key`,`item_value`,`sort`,`status`) VALUES
('booking_status','预约状态','pending','待确认',1,'enabled'),
('booking_status','预约状态','confirmed','已确认',2,'enabled'),
('booking_status','预约状态','in_progress','进行中',3,'enabled'),
('booking_status','预约状态','completed','已完成',4,'enabled'),
('booking_status','预约状态','cancelled','已取消',5,'enabled'),
('booking_status','预约状态','reviewed','已评价',6,'enabled'),
('temple_type','寺院类型','汉传佛教','汉传佛教',1,'enabled'),
('temple_type','寺院类型','道教','道教',2,'enabled'),
('temple_type','寺院类型','藏传佛教','藏传佛教',3,'enabled'),
('payment_channel','支付渠道','wechat','微信支付',1,'enabled'),
('payment_channel','支付渠道','alipay','支付宝',2,'enabled');

CREATE TABLE IF NOT EXISTS `system_config` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `config_key` VARCHAR(128) NOT NULL COMMENT '配置键',
  `config_value` TEXT COMMENT '配置值',
  `description` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '描述',
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_config_key` (`config_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统配置';

INSERT INTO `system_config` (`config_key`,`config_value`,`description`) VALUES
('site_name','问玄东方','站点名称'),
('booking_auto_cancel_minutes','30','预约未确认自动取消分钟数'),
('withdrawal_min_amount','100','最低提现金额'),
('review_auto_publish','1','评价是否自动发布 0否 1是'),
('diy_audit_enabled','1','DIY设计是否需要审核 0否 1是');

SET FOREIGN_KEY_CHECKS = 1;

-- ============================================================
-- 初始化完成
-- 默认库 askxuan：9 张 MVP-1 核心表（temple/master/service_type/extra_service/material/user/booking/message/merit_money_tier）
-- 业务域分库：askxuan_auth/askxuan_user/askxuan_temple/askxuan_master/askxuan_booking/askxuan_message/askxuan_shop/askxuan_diy/askxuan_finance/askxuan_review/askxuan_audit/askxuan_logistics/askxuan_marketing/askxuan_ai/askxuan_media/askxuan_community/askxuan_system
-- askxuan_message 库：3 张表（message_template/push_log/system_announcement）
-- 验证：
--   SELECT code,name,sect FROM askxuan.temple;            -- 应返回 6 行
--   SELECT code,dharma_name,sect FROM askxuan.master;     -- 应返回 6 行
--   SELECT code,name,price FROM askxuan.extra_service;    -- 应返回 4 行，价格 168/128/198/268
--   SELECT id,name,code FROM askxuan_auth.role;           -- 应返回 5 行
--   SELECT word,category FROM askxuan_audit.sensitive_word; -- 应返回 5 行
--   SELECT code,name FROM askxuan_ai.ai_skill;            -- 应返回 7 行
-- ============================================================


-- 积分由 payment-service 管理；独立商品、库存、订单，不进入现金商城报表。
-- 可重复执行；只对迁移后成功的支付发积分，不回填历史消费。
CREATE TABLE IF NOT EXISTS askxuan_payment.points_account (
 user_id VARCHAR(64) NOT NULL PRIMARY KEY,
 balance BIGINT NOT NULL DEFAULT 0,
 updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
CREATE TABLE IF NOT EXISTS askxuan_payment.points_ledger (
 id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
 user_id VARCHAR(64) NOT NULL,
 event_key VARCHAR(160) NOT NULL,
 kind VARCHAR(32) NOT NULL,
 delta BIGINT NOT NULL,
 balance_after BIGINT NOT NULL,
 reference_no VARCHAR(96) NOT NULL,
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
 UNIQUE KEY uk_event(event_key), KEY idx_user(user_id,id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
CREATE TABLE IF NOT EXISTS askxuan_payment.points_payment_award (
 payment_id BIGINT NOT NULL PRIMARY KEY,
 user_id VARCHAR(64) NOT NULL,
 awarded BIGINT NOT NULL,
 reversed BIGINT NOT NULL DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
CREATE TABLE IF NOT EXISTS askxuan_payment.points_product (
 id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
 name VARCHAR(120) NOT NULL,
 category VARCHAR(80) NOT NULL DEFAULT '',
 description TEXT NOT NULL,
 image VARCHAR(1000) NOT NULL DEFAULT '',
 points_price BIGINT NOT NULL,
 stock BIGINT NOT NULL DEFAULT 0,
 status VARCHAR(16) NOT NULL DEFAULT 'draft',
 version BIGINT NOT NULL DEFAULT 1,
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
 updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
 KEY idx_status(status,id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
CREATE TABLE IF NOT EXISTS askxuan_payment.points_order (
 id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
 order_no VARCHAR(64) NOT NULL,
 user_id VARCHAR(64) NOT NULL,
 request_key VARCHAR(80) NOT NULL,
 product_id BIGINT NOT NULL,
 product_name VARCHAR(120) NOT NULL,
 product_image VARCHAR(1000) NOT NULL DEFAULT '',
 quantity INT NOT NULL,
 points_total BIGINT NOT NULL,
 receiver VARCHAR(80) NOT NULL,
 mobile VARCHAR(32) NOT NULL,
 address VARCHAR(500) NOT NULL,
 status VARCHAR(16) NOT NULL DEFAULT 'pending',
 carrier VARCHAR(80) NOT NULL DEFAULT '',
 tracking_no VARCHAR(100) NOT NULL DEFAULT '',
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
 updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
 UNIQUE KEY uk_order(order_no), UNIQUE KEY uk_request(user_id,request_key),
 KEY idx_user(user_id,id), KEY idx_status(status,id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Commerce return fulfillment
USE askxuan_order;
CREATE TABLE IF NOT EXISTS return_fulfillment (
 return_id BIGINT NOT NULL PRIMARY KEY,
 previous_status VARCHAR(32) NOT NULL,
 carrier VARCHAR(80) NOT NULL DEFAULT '',
 tracking_no VARCHAR(100) NOT NULL DEFAULT '',
 review_note VARCHAR(500) NOT NULL DEFAULT '',
 updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

USE askxuan_diy;
CREATE TABLE IF NOT EXISTS diy_order_fulfillment (
 order_id BIGINT NOT NULL PRIMARY KEY,
 express_company VARCHAR(64) NOT NULL,
 tracking_no VARCHAR(64) NOT NULL,
 ship_time TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- AI topic reports (2026-09-09)
SET NAMES utf8mb4;
-- Report prices are initial configurable test prices; publish after operations review.
CREATE TABLE IF NOT EXISTS askxuan_ai.ai_report_product (
 code VARCHAR(32) PRIMARY KEY, title VARCHAR(80) NOT NULL, subtitle VARCHAR(240) NOT NULL,
 price_cents BIGINT NOT NULL DEFAULT 990, points_price BIGINT NOT NULL DEFAULT 0, price_revision BIGINT NOT NULL DEFAULT 1,
 chapters_json JSON NOT NULL, version VARCHAR(20) NOT NULL DEFAULT '1.0', enabled TINYINT NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS askxuan_ai.ai_report (
 id BIGINT PRIMARY KEY AUTO_INCREMENT, report_no VARCHAR(64) NOT NULL UNIQUE,
 user_id VARCHAR(64) NOT NULL, request_key VARCHAR(64) NOT NULL, skill_code VARCHAR(32) NOT NULL,
 title VARCHAR(80) NOT NULL, version VARCHAR(20) NOT NULL, question TEXT NOT NULL, inputs_json JSON NOT NULL,
 chapters_json JSON NOT NULL, price_cents BIGINT NOT NULL, points_price BIGINT NOT NULL,
 status VARCHAR(20) NOT NULL DEFAULT 'generating', summary TEXT NOT NULL, content MEDIUMTEXT NOT NULL,
 chat_session_id BIGINT NOT NULL DEFAULT 0, provider VARCHAR(64) NOT NULL DEFAULT '', model VARCHAR(100) NOT NULL DEFAULT '', prompt_tokens BIGINT NOT NULL DEFAULT 0, completion_tokens BIGINT NOT NULL DEFAULT 0, cost_micros BIGINT NOT NULL DEFAULT 0,
 error_message VARCHAR(240) NOT NULL DEFAULT '', points_paid TINYINT NOT NULL DEFAULT 0,
 created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
 UNIQUE KEY user_request(user_id,request_key), KEY user_history(user_id,id)
);
INSERT IGNORE INTO askxuan_ai.ai_report_product(code,title,subtitle,chapters_json) VALUES
('bazi','八字命理','从个人资料出发，理解性格与人生议题',JSON_ARRAY('资料与分析边界','性格与优势','事业与发展','关系与相处','行动与复盘')),
('ziwei','紫微斗数','以传统文化视角，梳理个人发展主题',JSON_ARRAY('资料与分析边界','个人特质','事业主题','关系主题','行动建议')),
('marriage','姻缘合盘','理解彼此差异，找到更好的相处方式',JSON_ARRAY('关系背景','双方需求','沟通与冲突','相处建议','共同计划')),
('fengshui','风水布局','结合空间信息，整理居住与办公建议',JSON_ARRAY('空间信息','使用与动线','光线与环境','布局建议','调整清单')),
('liuyao','六爻占卜','围绕一件具体的事，梳理思路与选择',JSON_ARRAY('问题与背景','分析依据','影响因素','方案比较','行动建议')),
('qimen','奇门遁甲','聚焦当下问题，探索不同选择',JSON_ARRAY('问题与时空资料','分析依据','局势与条件','选择与取舍','行动建议')),
('tarot','塔罗指引','借助象征与提问，探索内心关注',JSON_ARRAY('问题与牌阵','象征解读边界','当前关注','可能的选择','反思与行动'));


-- Platform-funded prizes with participation charged to the existing points ledger.
USE askxuan_marketing;
CREATE TABLE IF NOT EXISTS reward_campaign (
 id BIGINT PRIMARY KEY AUTO_INCREMENT,
 title VARCHAR(120) NOT NULL, kind VARCHAR(16) NOT NULL,
 prize_name VARCHAR(120) NOT NULL, image VARCHAR(1000) NOT NULL DEFAULT '',
 description TEXT NOT NULL, rules TEXT NOT NULL,
 prize_value BIGINT NOT NULL, budget BIGINT NOT NULL, points_cost BIGINT NOT NULL DEFAULT 0,
 prize_quantity INT NOT NULL, capacity INT NOT NULL,
 participant_count INT NOT NULL DEFAULT 0, awarded_count INT NOT NULL DEFAULT 0,
 starts_at BIGINT NOT NULL, ends_at BIGINT NOT NULL,
 status VARCHAR(16) NOT NULL DEFAULT 'draft', version INT NOT NULL DEFAULT 1,
 published_at BIGINT NOT NULL DEFAULT 0, drawn_at BIGINT NOT NULL DEFAULT 0, pool_digest VARCHAR(64) NOT NULL DEFAULT '',
 announcement TEXT NOT NULL, created_at BIGINT NOT NULL,
 INDEX idx_reward_due(status, ends_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
CREATE TABLE IF NOT EXISTS reward_entry (
 id BIGINT PRIMARY KEY AUTO_INCREMENT, campaign_id BIGINT NOT NULL,
 user_id VARCHAR(64) NOT NULL, code VARCHAR(48) NOT NULL,
 outcome VARCHAR(16) NOT NULL DEFAULT 'pending', created_at BIGINT NOT NULL, points_spent BIGINT NOT NULL DEFAULT 0,
 UNIQUE KEY uk_reward_user(campaign_id,user_id), UNIQUE KEY uk_reward_code(code),
 INDEX idx_reward_user(user_id,id),
 FOREIGN KEY(campaign_id) REFERENCES reward_campaign(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
CREATE TABLE IF NOT EXISTS reward_order (
 id BIGINT PRIMARY KEY AUTO_INCREMENT, campaign_id BIGINT NOT NULL,
 entry_id BIGINT NOT NULL, user_id VARCHAR(64) NOT NULL,
 prize_name VARCHAR(120) NOT NULL, code VARCHAR(48) NOT NULL,
 status VARCHAR(24) NOT NULL DEFAULT 'awaiting_address',
 receiver VARCHAR(80) NOT NULL DEFAULT '', mobile VARCHAR(32) NOT NULL DEFAULT '', address VARCHAR(600) NOT NULL DEFAULT '',
 carrier VARCHAR(80) NOT NULL DEFAULT '', tracking_no VARCHAR(100) NOT NULL DEFAULT '',
 created_at BIGINT NOT NULL, claimed_at BIGINT NOT NULL DEFAULT 0,
 shipped_at BIGINT NOT NULL DEFAULT 0, completed_at BIGINT NOT NULL DEFAULT 0,
 UNIQUE KEY uk_reward_order_entry(entry_id), INDEX idx_reward_order_user(user_id,id),
 FOREIGN KEY(entry_id) REFERENCES reward_entry(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
CREATE TABLE IF NOT EXISTS reward_audit (
 id BIGINT PRIMARY KEY AUTO_INCREMENT, campaign_id BIGINT NOT NULL, order_id BIGINT NOT NULL DEFAULT 0,
 actor VARCHAR(64) NOT NULL, action VARCHAR(32) NOT NULL, detail TEXT NOT NULL, created_at BIGINT NOT NULL,
 INDEX idx_reward_audit_campaign(campaign_id,id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Block old free-participation binaries after rollback without changing historical rows.
DROP TRIGGER IF EXISTS reward_entry_require_points;
CREATE TRIGGER reward_entry_require_points BEFORE INSERT ON reward_entry FOR EACH ROW SET NEW.points_spent = IF(NEW.points_spent > 0 AND NEW.points_spent = (SELECT points_cost FROM reward_campaign WHERE id=NEW.campaign_id), NEW.points_spent, NULL);

-- Service fulfillment receipts
-- Additive only: existing completed orders remain historical records without fabricated receipts.
USE askxuan_booking;
CREATE TABLE IF NOT EXISTS booking_receipt (
 sequence BIGINT NOT NULL AUTO_INCREMENT UNIQUE,
 id VARCHAR(36) PRIMARY KEY, booking_no VARCHAR(64) NOT NULL,
 summary TEXT NOT NULL, operator_id VARCHAR(64) NOT NULL, operator_type VARCHAR(32) NOT NULL,
 digest CHAR(64) NOT NULL, create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
 INDEX booking_receipts(booking_no,create_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
CREATE TABLE IF NOT EXISTS booking_receipt_file (
 id VARCHAR(36) PRIMARY KEY, booking_no VARCHAR(64) NOT NULL, owner_id VARCHAR(64) NOT NULL,
 receipt_id VARCHAR(36) NOT NULL DEFAULT '', name VARCHAR(255) NOT NULL,
 content_type VARCHAR(64) NOT NULL, file_size BIGINT NOT NULL, sha256 CHAR(64) NOT NULL,
 create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
 INDEX receipt_files(booking_no,receipt_id), INDEX owner_files(owner_id,create_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
-- Additive service progress records; no existing booking or receipt is rewritten.
USE askxuan_booking;
CREATE TABLE IF NOT EXISTS booking_progress (
 sequence BIGINT NOT NULL AUTO_INCREMENT UNIQUE,
 id VARCHAR(36) PRIMARY KEY,
 booking_no VARCHAR(64) NOT NULL,
 kind VARCHAR(16) NOT NULL,
 content TEXT NOT NULL,
 operator_id VARCHAR(64) NOT NULL,
 operator_type VARCHAR(32) NOT NULL,
 create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
 INDEX booking_progress_order(booking_no,sequence)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
CREATE TABLE IF NOT EXISTS booking_progress_file (
 progress_id VARCHAR(36) NOT NULL,
 file_id VARCHAR(36) NOT NULL UNIQUE,
 PRIMARY KEY(progress_id,file_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
SET NAMES utf8mb4;
-- Additive: rollback code without dropping private notes.
CREATE TABLE IF NOT EXISTS askxuan_ai.ai_experience_note (
 id BIGINT PRIMARY KEY AUTO_INCREMENT, user_id VARCHAR(64) NOT NULL,
 request_key VARCHAR(64) NOT NULL, skill VARCHAR(32) NOT NULL, version VARCHAR(32) NOT NULL,
 payload JSON NOT NULL, created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
 UNIQUE KEY user_request(user_id,request_key), KEY user_history(user_id,id)
);

-- Fixed directory tags (2026-10-14). Demo fixtures are deliberately separate.
-- Additive shared dictionary. Existing city, sect, position and specialties remain intact.
CREATE TABLE IF NOT EXISTS askxuan_temple.directory_tag (
 code VARCHAR(32) NOT NULL PRIMARY KEY,
 tag_group VARCHAR(16) NOT NULL,
 name VARCHAR(32) NOT NULL,
 value VARCHAR(64) NOT NULL,
 sort INT NOT NULL DEFAULT 0,
 status VARCHAR(16) NOT NULL DEFAULT 'enabled',
 UNIQUE KEY uk_directory_value(tag_group,value)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
CREATE TABLE IF NOT EXISTS askxuan_temple.provider_directory_tag (
 provider_kind VARCHAR(16) NOT NULL,
 provider_code VARCHAR(64) NOT NULL,
 tag_code VARCHAR(32) NOT NULL,
 PRIMARY KEY(provider_kind,provider_code,tag_code),
 KEY idx_directory_provider(tag_code,provider_kind,provider_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- Service/wish inheritance and guarded demo galleries (2026-10-14).

-- Default rules match the existing live service/wish mappings. Preserve custom bindings.
SET NAMES utf8mb4;
CREATE TABLE IF NOT EXISTS askxuan_product.intention_migration (version VARCHAR(64) PRIMARY KEY);
CREATE TABLE IF NOT EXISTS askxuan_product.master_service_intention (
 master_code VARCHAR(32) NOT NULL, service_code VARCHAR(32) NOT NULL, tag_code VARCHAR(32) NOT NULL,
 PRIMARY KEY(master_code,service_code,tag_code)
);
CREATE TABLE IF NOT EXISTS askxuan_product.service_intention_rule (
 service_code VARCHAR(32) NOT NULL, tag_code VARCHAR(32) NOT NULL,
 PRIMARY KEY(service_code,tag_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
SET @q=IF((SELECT COUNT(*) FROM information_schema.columns WHERE table_schema='askxuan_temple' AND table_name='temple_service' AND column_name='intent_mode')=0,
 'ALTER TABLE askxuan_temple.temple_service ADD COLUMN intent_mode VARCHAR(16) NOT NULL DEFAULT ''inherit''','SELECT 1');
PREPARE s FROM @q; EXECUTE s; DEALLOCATE PREPARE s;
SET @q=IF((SELECT COUNT(*) FROM information_schema.columns WHERE table_schema='askxuan_master' AND table_name='master_service_tag' AND column_name='intent_mode')=0,
 'ALTER TABLE askxuan_master.master_service_tag ADD COLUMN intent_mode VARCHAR(16) NOT NULL DEFAULT ''inherit''','SELECT 1');
PREPARE s FROM @q; EXECUTE s; DEALLOCATE PREPARE s;
START TRANSACTION;
INSERT IGNORE INTO askxuan_product.service_intention_rule(service_code,tag_code)
SELECT service_code,tag_code FROM (
 SELECT 'S001' service_code,'peace' tag_code UNION ALL
 SELECT 'S002','peace' UNION ALL SELECT 'S002','love' UNION ALL
 SELECT 'S003','peace' UNION ALL SELECT 'S003','wealth' UNION ALL
 SELECT 'S004','rite' UNION ALL SELECT 'S005','rite' UNION ALL
 SELECT 'S006','career' UNION ALL SELECT 'S007','taisui' UNION ALL
 SELECT 'S008','love' UNION ALL SELECT 'S009','wealth' UNION ALL
 SELECT 'S010','career' UNION ALL SELECT 'S011','career' UNION ALL
 SELECT 'S012','peace' UNION ALL SELECT 'S013','study'
) defaults_seed
WHERE NOT EXISTS(SELECT 1 FROM askxuan_product.intention_migration WHERE version='20261014-defaults');
UPDATE askxuan_temple.temple_service s SET s.intent_mode='custom'
WHERE EXISTS(SELECT 1 FROM askxuan_temple.temple_service_intent_tag t WHERE t.temple_service_id=s.id)
AND NOT EXISTS(SELECT 1 FROM askxuan_product.intention_migration WHERE version='20261014-defaults');
UPDATE askxuan_master.master_service_tag s SET s.intent_mode='custom'
WHERE EXISTS(SELECT 1 FROM askxuan_product.master_service_intention t WHERE t.master_code=s.master_code AND t.service_code=s.service_code)
AND NOT EXISTS(SELECT 1 FROM askxuan_product.intention_migration WHERE version='20261014-defaults');
INSERT IGNORE INTO askxuan_product.intention_migration VALUES('20261014-defaults');
COMMIT;

SET NAMES utf8mb4;
CREATE TABLE IF NOT EXISTS askxuan_master.master_image (
 master_code VARCHAR(32) NOT NULL, url VARCHAR(500) NOT NULL,
 caption VARCHAR(255) NOT NULL DEFAULT '',kind VARCHAR(32) NOT NULL DEFAULT '',sort INT NOT NULL DEFAULT 0,
 name_guard VARCHAR(255) NOT NULL, avatar_guard VARCHAR(500) NOT NULL,
 PRIMARY KEY(master_code,url)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
SET @q=IF((SELECT COUNT(*) FROM information_schema.columns WHERE table_schema='askxuan_temple' AND table_name='temple_image' AND column_name='caption')=0, 'ALTER TABLE askxuan_temple.temple_image ADD COLUMN caption VARCHAR(255) NOT NULL DEFAULT ''''','SELECT 1');
PREPARE s FROM @q; EXECUTE s; DEALLOCATE PREPARE s;
SET @q=IF((SELECT COUNT(*) FROM information_schema.columns WHERE table_schema='askxuan_temple' AND table_name='temple_image' AND column_name='kind')=0, 'ALTER TABLE askxuan_temple.temple_image ADD COLUMN kind VARCHAR(32) NOT NULL DEFAULT ''''','SELECT 1');
PREPARE s FROM @q; EXECUTE s; DEALLOCATE PREPARE s;
SET @q=IF((SELECT COUNT(*) FROM information_schema.columns WHERE table_schema='askxuan_temple' AND table_name='temple_image' AND column_name='name_guard')=0, 'ALTER TABLE askxuan_temple.temple_image ADD COLUMN name_guard VARCHAR(255) NOT NULL DEFAULT ''''','SELECT 1');
PREPARE s FROM @q; EXECUTE s; DEALLOCATE PREPARE s;
SET @q=IF((SELECT COUNT(*) FROM information_schema.columns WHERE table_schema='askxuan_temple' AND table_name='temple_image' AND column_name='cover_guard')=0, 'ALTER TABLE askxuan_temple.temple_image ADD COLUMN cover_guard VARCHAR(500) NOT NULL DEFAULT ''''','SELECT 1');
PREPARE s FROM @q; EXECUTE s; DEALLOCATE PREPARE s;

-- growth-v1: independent account, immutable cash pricing and bounded benefits
-- Additive growth-v1 migration. No historical payments, mock balances or merit
-- placeholders are converted. Item participation and monetary budgets start OFF.
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_settings (
 id TINYINT PRIMARY KEY, enabled TINYINT NOT NULL DEFAULT 1,
 discounts_enabled TINYINT NOT NULL DEFAULT 0, revision BIGINT NOT NULL DEFAULT 1,
 rule_version VARCHAR(32) NOT NULL DEFAULT 'growth-v1', started_at BIGINT NOT NULL,
 updated_by VARCHAR(64) NOT NULL DEFAULT '', updated_at BIGINT NOT NULL
) ENGINE=InnoDB;
INSERT IGNORE INTO askxuan_payment.growth_settings(id,started_at,updated_at) VALUES(1,UNIX_TIMESTAMP(),UNIX_TIMESTAMP());
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_account (
 user_id VARCHAR(64) PRIMARY KEY, total BIGINT NOT NULL DEFAULT 0,
 revision BIGINT NOT NULL DEFAULT 0, badge_visible TINYINT NOT NULL DEFAULT 1,
 updated_at BIGINT NOT NULL, CONSTRAINT growth_total_nonnegative CHECK(total>=0)
) ENGINE=InnoDB;
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_event (
 id BIGINT PRIMARY KEY AUTO_INCREMENT, event_key VARCHAR(160) NOT NULL UNIQUE,
 user_id VARCHAR(64) NOT NULL, kind VARCHAR(32) NOT NULL, reference_no VARCHAR(96) NOT NULL,
 original_award BIGINT NOT NULL DEFAULT 0, current_award BIGINT NOT NULL DEFAULT 0,
 applied BIGINT NOT NULL DEFAULT 0, state VARCHAR(24) NOT NULL DEFAULT 'pending',
 reason VARCHAR(64) NOT NULL DEFAULT '', eligible_at BIGINT NOT NULL DEFAULT 0,
 business_day CHAR(10) NOT NULL, business_month CHAR(7) NOT NULL,
 rule_version VARCHAR(32) NOT NULL, created_at BIGINT NOT NULL, updated_at BIGINT NOT NULL,
 KEY growth_event_user(user_id,id), KEY growth_event_due(state,eligible_at,id),
 KEY growth_event_month(user_id,business_month,kind),
 CHECK(original_award>=0 AND current_award>=0 AND applied>=0)
) ENGINE=InnoDB;
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_ledger (
 id BIGINT PRIMARY KEY AUTO_INCREMENT, event_key VARCHAR(192) NOT NULL UNIQUE,
 user_id VARCHAR(64) NOT NULL, source_id BIGINT NOT NULL, kind VARCHAR(32) NOT NULL,
 reference_no VARCHAR(96) NOT NULL, delta BIGINT NOT NULL, total_after BIGINT NOT NULL,
 rule_version VARCHAR(32) NOT NULL, created_at BIGINT NOT NULL,
 KEY growth_ledger_user(user_id,id), CHECK(total_after>=0)
) ENGINE=InnoDB;
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_note (
 user_id VARCHAR(64) NOT NULL, business_day CHAR(10) NOT NULL,
 action VARCHAR(120) NOT NULL, body TEXT NOT NULL, deleted TINYINT NOT NULL DEFAULT 0,
 updated_at BIGINT NOT NULL, PRIMARY KEY(user_id,business_day)
) ENGINE=InnoDB;
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_content (
 id BIGINT PRIMARY KEY AUTO_INCREMENT, title VARCHAR(120) NOT NULL,
 kind VARCHAR(16) NOT NULL DEFAULT 'article', body MEDIUMTEXT NOT NULL,
 media_url VARCHAR(1000) NOT NULL DEFAULT '', duration_seconds INT NOT NULL DEFAULT 0,
 enabled TINYINT NOT NULL DEFAULT 0, revision BIGINT NOT NULL DEFAULT 1,
 updated_by VARCHAR(64) NOT NULL, created_at BIGINT NOT NULL, updated_at BIGINT NOT NULL
) ENGINE=InnoDB;
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_learning_session (
 session_id CHAR(32) PRIMARY KEY, user_id VARCHAR(64) NOT NULL, content_id BIGINT NOT NULL,
 content_revision BIGINT NOT NULL, elapsed_seconds INT NOT NULL DEFAULT 0,
 last_seen BIGINT NOT NULL, expires_at BIGINT NOT NULL, completed TINYINT NOT NULL DEFAULT 0,
 KEY growth_learning_user(user_id,content_id)
) ENGINE=InnoDB;
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_activity (
 id BIGINT PRIMARY KEY AUTO_INCREMENT, title VARCHAR(120) NOT NULL, description TEXT NOT NULL,
 starts_at BIGINT NOT NULL, ends_at BIGINT NOT NULL, enabled TINYINT NOT NULL DEFAULT 0,
 created_by VARCHAR(64) NOT NULL, created_at BIGINT NOT NULL
) ENGINE=InnoDB;
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_attendance (
 activity_id BIGINT NOT NULL, user_id VARCHAR(64) NOT NULL,
 registered_at BIGINT NOT NULL, verified_at BIGINT NOT NULL DEFAULT 0,
 verified_by VARCHAR(64) NOT NULL DEFAULT '', evidence VARCHAR(255) NOT NULL DEFAULT '',
 PRIMARY KEY(activity_id,user_id)
) ENGINE=InnoDB;
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_budget (
 kind VARCHAR(16) PRIMARY KEY, total_cents BIGINT NOT NULL DEFAULT 0,
 held_cents BIGINT NOT NULL DEFAULT 0, spent_cents BIGINT NOT NULL DEFAULT 0,
 revision BIGINT NOT NULL DEFAULT 1,
 CHECK(total_cents>=0 AND held_cents>=0 AND spent_cents>=0 AND total_cents>=held_cents+spent_cents)
) ENGINE=InnoDB;
INSERT IGNORE INTO askxuan_payment.growth_budget(kind) VALUES('level'),('coupon');
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_item_policy (
 item_type VARCHAR(24) NOT NULL, item_id VARCHAR(96) NOT NULL,
 title VARCHAR(120) NOT NULL, owner_type VARCHAR(16) NOT NULL DEFAULT 'platform',
 owner_id VARCHAR(64) NOT NULL DEFAULT '', enabled TINYINT NOT NULL DEFAULT 0,
 consent TINYINT NOT NULL DEFAULT 0, cost_cents BIGINT NOT NULL,
 minimum_contribution_cents BIGINT NOT NULL, subsidy_cap_cents BIGINT NOT NULL,
 revision BIGINT NOT NULL DEFAULT 1, updated_at BIGINT NOT NULL,
 PRIMARY KEY(item_type,item_id), KEY growth_policy_owner(owner_type,owner_id),
 CHECK(cost_cents>=0 AND minimum_contribution_cents>=0 AND subsidy_cap_cents>=0)
) ENGINE=InnoDB;
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_coupon (
 id BIGINT PRIMARY KEY AUTO_INCREMENT, user_id VARCHAR(64) NOT NULL,
 level TINYINT NOT NULL, minimum_cents BIGINT NOT NULL, value_cents BIGINT NOT NULL,
 status VARCHAR(24) NOT NULL DEFAULT 'pending_budget', expires_at BIGINT NOT NULL DEFAULT 0,
 quote_id CHAR(32) NOT NULL DEFAULT '', issued_at BIGINT NOT NULL DEFAULT 0,
 UNIQUE KEY growth_coupon_lifetime(user_id,level), KEY growth_coupon_status(status,expires_at)
) ENGINE=InnoDB;
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_month_usage (
 user_id VARCHAR(64) NOT NULL, business_month CHAR(7) NOT NULL,
 held_cents BIGINT NOT NULL DEFAULT 0, spent_cents BIGINT NOT NULL DEFAULT 0,
 PRIMARY KEY(user_id,business_month),
 CHECK(held_cents>=0 AND spent_cents>=0 AND held_cents+spent_cents<=30000)
) ENGINE=InnoDB;
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_quote (
 quote_id CHAR(32) PRIMARY KEY, user_id VARCHAR(64) NOT NULL,
 order_type VARCHAR(24) NOT NULL, order_no VARCHAR(64) NOT NULL,
 root_checkout_id VARCHAR(96) NOT NULL, rule_version VARCHAR(32) NOT NULL,
 level TINYINT NOT NULL, status VARCHAR(24) NOT NULL DEFAULT 'held',
 selected_kind VARCHAR(16) NOT NULL, coupon_id BIGINT NOT NULL DEFAULT 0,
 gross_cents BIGINT NOT NULL, discount_cents BIGINT NOT NULL, payable_cents BIGINT NOT NULL,
 growth_base_cents BIGINT NOT NULL, goods_net_cents BIGINT NOT NULL,
 business_month CHAR(7) NOT NULL, snapshot_json MEDIUMTEXT NOT NULL,
 expires_at BIGINT NOT NULL, created_at BIGINT NOT NULL, payment_no VARCHAR(64) NOT NULL DEFAULT '',
 refunded_cents BIGINT NOT NULL DEFAULT 0,
 KEY growth_quote_order(order_type,order_no,status), KEY growth_quote_due(status,expires_at),
 CHECK(gross_cents=discount_cents+payable_cents AND discount_cents>=0 AND payable_cents>0)
) ENGINE=InnoDB;
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_transaction (
 payment_id BIGINT PRIMARY KEY, user_id VARCHAR(64) NOT NULL,
 order_type VARCHAR(24) NOT NULL, order_no VARCHAR(64) NOT NULL,
 gross_cents BIGINT NOT NULL, paid_cents BIGINT NOT NULL, growth_base_cents BIGINT NOT NULL,
 quote_id CHAR(32) NOT NULL DEFAULT '', completion_at BIGINT NOT NULL DEFAULT 0,
 refund_cents BIGINT NOT NULL DEFAULT 0, next_check_at BIGINT NOT NULL,
 created_at BIGINT NOT NULL, KEY growth_transaction_scan(next_check_at,payment_id)
) ENGINE=InnoDB;
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_proposal (
 id BIGINT PRIMARY KEY AUTO_INCREMENT, kind VARCHAR(24) NOT NULL,
 payload_json MEDIUMTEXT NOT NULL, reason VARCHAR(500) NOT NULL,
 status VARCHAR(16) NOT NULL DEFAULT 'draft', created_by VARCHAR(64) NOT NULL,
 approved_by VARCHAR(64) NOT NULL DEFAULT '', created_at BIGINT NOT NULL,
 approved_at BIGINT NOT NULL DEFAULT 0, KEY growth_proposal_status(status,id)
) ENGINE=InnoDB;
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_audit (
 id BIGINT PRIMARY KEY AUTO_INCREMENT, operator_id VARCHAR(64) NOT NULL,
 action VARCHAR(40) NOT NULL, reference_no VARCHAR(96) NOT NULL,
 detail_json MEDIUMTEXT NOT NULL, created_at BIGINT NOT NULL,
 KEY growth_audit_ref(reference_no,id)
) ENGINE=InnoDB;
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_support (
 id BIGINT PRIMARY KEY AUTO_INCREMENT, user_id VARCHAR(64) NOT NULL,
 request_id VARCHAR(64) NOT NULL, category VARCHAR(24) NOT NULL,
 body TEXT NOT NULL, level TINYINT NOT NULL, urgency TINYINT NOT NULL,
 status VARCHAR(24) NOT NULL DEFAULT 'queued', reply TEXT NOT NULL,
 created_at BIGINT NOT NULL, updated_at BIGINT NOT NULL,
 UNIQUE KEY growth_support_request(user_id,request_id), KEY growth_support_queue(status,urgency,level,created_at)
) ENGINE=InnoDB;

-- Immutable growth rule history and cross-device upgrade delivery. No balances or switches change.
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_rule_release (
 version VARCHAR(32) PRIMARY KEY, effective_at BIGINT NOT NULL,
 summary VARCHAR(2000) NOT NULL, config_json JSON NOT NULL,
 status VARCHAR(16) NOT NULL DEFAULT 'published', created_at BIGINT NOT NULL,
 approved_by VARCHAR(64) NOT NULL DEFAULT '', KEY growth_rule_effective(status,effective_at)
) ENGINE=InnoDB;
INSERT IGNORE INTO askxuan_payment.growth_rule_release(version,effective_at,summary,config_json,created_at)
VALUES('growth-v1',0,'五级成长规则首版：有效消费与非消费任务，权益按已开放范围执行。','{"levels":[{"code":1,"name":"初识","threshold":0,"goodsRateBps":10000,"serviceRateBps":10000,"couponMinimumCents":0,"couponValueCents":0,"benefit":"成长档案"},{"code":2,"name":"同行","threshold":200,"goodsRateBps":9800,"serviceRateBps":10000,"couponMinimumCents":10000,"couponValueCents":500,"benefit":"等级徽章"},{"code":3,"name":"笃行","threshold":1000,"goodsRateBps":9700,"serviceRateBps":9900,"couponMinimumCents":20000,"couponValueCents":1000,"benefit":"月度成长回顾"},{"code":4,"name":"致远","threshold":3000,"goodsRateBps":9500,"serviceRateBps":9800,"couponMinimumCents":30000,"couponValueCents":2000,"benefit":"平台客服优先分流"},{"code":5,"name":"恒久","threshold":8000,"goodsRateBps":9200,"serviceRateBps":9500,"couponMinimumCents":50000,"couponValueCents":5000,"benefit":"年度数字成长纪念卡"}],"tasks":[{"kind":"profile","award":20,"limit":1,"period":"lifetime","used":0,"available":false},{"kind":"learning","award":3,"limit":1,"period":"day","used":0,"available":false},{"kind":"note","award":2,"limit":1,"period":"day","used":0,"available":false},{"kind":"activity","award":20,"limit":2,"period":"month","used":0,"available":false},{"kind":"review","award":5,"limit":4,"period":"month","used":0,"available":false}],"monthlyGrowthLimit":200,"monthlyDiscountLimitCents":30000,"goodsDiscountCapCents":10000,"serviceDiscountCapCents":5000,"observationDays":7,"couponDays":30}',UNIX_TIMESTAMP());
CREATE TABLE IF NOT EXISTS askxuan_payment.growth_level_notice (
 user_id VARCHAR(64) PRIMARY KEY, level TINYINT NOT NULL DEFAULT 1, updated_at BIGINT NOT NULL
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS askxuan_payment.growth_account_rule (user_id VARCHAR(64) PRIMARY KEY, version VARCHAR(32) NOT NULL) ENGINE=InnoDB;

-- AI chat limits use separate counters from deterministic chart calculations.
-- Budget prices are internal RMB estimates per million tokens, not invoice rates.
CREATE TABLE IF NOT EXISTS askxuan_ai.ai_quota_policy (
 id TINYINT PRIMARY KEY, revision BIGINT NOT NULL DEFAULT 1,
 free_daily INT NOT NULL DEFAULT 5, point_price INT NOT NULL DEFAULT 1,
 report_gift INT NOT NULL DEFAULT 5, chat_minute INT NOT NULL DEFAULT 12,
 chart_minute INT NOT NULL DEFAULT 12, budget_cents BIGINT NOT NULL DEFAULT 0,
 warning_percent INT NOT NULL DEFAULT 80, scope_filter TINYINT NOT NULL DEFAULT 1,
 input_rate DECIMAL(12,4) NOT NULL DEFAULT 1, output_rate DECIMAL(12,4) NOT NULL DEFAULT 2,
 updated_by VARCHAR(64) NOT NULL DEFAULT '', updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
INSERT IGNORE INTO askxuan_ai.ai_quota_policy(id) VALUES(1);
CREATE TABLE IF NOT EXISTS askxuan_ai.ai_question_credit (
 id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
 user_id VARCHAR(64) NOT NULL,
 request_key CHAR(36) NOT NULL,
 reference_no VARCHAR(64) NOT NULL,
 points INT NOT NULL,
 message_id BIGINT NULL,
 created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
 used_at TIMESTAMP NULL,
 UNIQUE KEY uq_redemption (user_id,request_key),
 UNIQUE KEY uq_reference (reference_no),
 UNIQUE KEY uq_message (message_id),
 KEY available (user_id,message_id,id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
CREATE TABLE IF NOT EXISTS askxuan_ai.ai_quota_spend (
 day_key INT NOT NULL, user_id VARCHAR(64) NOT NULL, purpose VARCHAR(16) NOT NULL, model VARCHAR(128) NOT NULL,
 attempts BIGINT NOT NULL DEFAULT 0, prompt_tokens BIGINT NOT NULL DEFAULT 0, completion_tokens BIGINT NOT NULL DEFAULT 0,
 cost_micros BIGINT NOT NULL DEFAULT 0, unmetered BIGINT NOT NULL DEFAULT 0,
 PRIMARY KEY(day_key,user_id,purpose,model)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- No conversation text or private input snapshots are copied into this queue.
CREATE TABLE IF NOT EXISTS askxuan_ai.ai_assistant_feedback (
 id BIGINT AUTO_INCREMENT PRIMARY KEY,
 message_id BIGINT NULL,
 run_id BIGINT NOT NULL DEFAULT 0,
 debug_id VARCHAR(36) NOT NULL DEFAULT '',
 skill_code VARCHAR(64) NOT NULL DEFAULT '',
 category VARCHAR(24) NOT NULL,
 note VARCHAR(600) NOT NULL DEFAULT '',
 status VARCHAR(16) NOT NULL DEFAULT 'open',
 resolution VARCHAR(600) NOT NULL DEFAULT '',
 handled_by VARCHAR(64) NOT NULL DEFAULT '',
 created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
 updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
 UNIQUE KEY feedback_message(message_id),
 KEY feedback_status(status,id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Stripe Checkout, single-currency order payments
CREATE TABLE IF NOT EXISTS askxuan_payment.stripe_checkout (
  payment_id BIGINT NOT NULL PRIMARY KEY,
  live_mode TINYINT NOT NULL,
  session_id VARCHAR(255) CHARACTER SET ascii COLLATE ascii_bin NULL UNIQUE,
  gross_cents BIGINT NOT NULL,
  quote_id VARCHAR(64) NOT NULL DEFAULT '',
  deadline DATETIME NOT NULL,
  next_check_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  refund_id VARCHAR(255) CHARACTER SET ascii COLLATE ascii_bin NULL UNIQUE,
  dispute_status VARCHAR(48) NOT NULL DEFAULT '',
  checked_at DATETIME NULL,
  KEY idx_stripe_check (next_check_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Separate simulated receipts and settlements. The historical ledger is read only for existing reports.
CREATE TABLE IF NOT EXISTS askxuan_finance.demo_finance_transaction LIKE askxuan_finance.finance_transaction;
CREATE TABLE IF NOT EXISTS askxuan_finance.demo_finance_ledger_entry LIKE askxuan_finance.finance_ledger_entry;
CREATE TABLE IF NOT EXISTS askxuan_finance.demo_finance_log LIKE askxuan_finance.finance_log;
CREATE TABLE IF NOT EXISTS askxuan_finance.demo_settlement LIKE askxuan_finance.settlement;
CREATE TABLE IF NOT EXISTS askxuan_finance.demo_withdrawal LIKE askxuan_finance.withdrawal;
CREATE TABLE IF NOT EXISTS askxuan_payment.demo_wallet_ledger (
 id BIGINT PRIMARY KEY AUTO_INCREMENT,
 user_id VARCHAR(64) NOT NULL,
 event_key VARCHAR(128) NOT NULL UNIQUE,
 kind VARCHAR(32) NOT NULL,
 reference_no VARCHAR(64) NOT NULL,
 available_delta BIGINT NOT NULL,
 held_delta BIGINT NOT NULL DEFAULT 0,
 available_after BIGINT NOT NULL,
 held_after BIGINT NOT NULL,
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
 KEY demo_wallet_user_time(user_id,id)
) ENGINE=InnoDB;

-- Private, platform-only simulator products. All amounts are integer CNY fen.
CREATE TABLE IF NOT EXISTS askxuan_payment.garden_order (
  id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
  order_no VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL UNIQUE,
  user_id VARCHAR(64) NOT NULL,
  request_id VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  site SMALLINT UNSIGNED NOT NULL,
  hall SMALLINT UNSIGNED NOT NULL,
  sku VARCHAR(40) NOT NULL,
  title VARCHAR(64) NOT NULL,
  category VARCHAR(24) NOT NULL,
  amount_cents INT UNSIGNED NOT NULL,
  days INT UNSIGNED NOT NULL,
  details JSON NOT NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'pending',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  paid_at DATETIME NULL,
  valid_until DATETIME NULL,
  equipped TINYINT NOT NULL DEFAULT 0,
  owned_sku VARCHAR(40) GENERATED ALWAYS AS
    (IF(category IN ('outfit','beads','wood') AND status IN ('pending','paid'),sku,NULL)) STORED,
  UNIQUE KEY garden_request(user_id,request_id),
  UNIQUE KEY garden_ownership(user_id,owned_sku),
  KEY garden_history(user_id,id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- New garden orders carry their own channel and sharing preferences.
-- No existing order is enrolled, shared, or converted to a card purchase.
CREATE TABLE IF NOT EXISTS askxuan_payment.garden_exhibit (
  order_no VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL PRIMARY KEY,
  public_id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL UNIQUE,
  mode VARCHAR(16) CHARACTER SET ascii NOT NULL,
  site SMALLINT UNSIGNED NOT NULL,
  visibility VARCHAR(10) CHARACTER SET ascii NOT NULL DEFAULT 'private',
  reminders TINYINT NOT NULL DEFAULT 0,
  KEY garden_by_site(site,mode,visibility,order_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS askxuan_payment.garden_incense (
  order_no VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  visitor VARCHAR(64) NOT NULL,
  visited_on DATE NOT NULL,
  PRIMARY KEY (order_no,visitor,visited_on)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Explicitly linked customer identities only. No linkage by matching legacy emails.
CREATE TABLE IF NOT EXISTS askxuan_auth.google_customer_identity (
  subject VARCHAR(255) CHARACTER SET ascii COLLATE ascii_bin NOT NULL PRIMARY KEY,
  user_id BIGINT NOT NULL UNIQUE,
  linked_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- New mock checkouts only. No historical backfill or link to spendable accounts.
CREATE TABLE IF NOT EXISTS askxuan_payment.demo_purchase_reward (
  payment_id BIGINT NOT NULL PRIMARY KEY,
  buyer_id VARCHAR(64) NOT NULL,
  paid_cents BIGINT NOT NULL,
  points_every_cents BIGINT NOT NULL,
  points BIGINT NOT NULL,
  creator_id VARCHAR(64) NOT NULL DEFAULT '',
  design_id BIGINT NOT NULL DEFAULT 0,
  publication_id BIGINT NOT NULL DEFAULT 0,
  material_cents BIGINT NOT NULL DEFAULT 0,
  reward_cents BIGINT NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  KEY idx_demo_buyer (buyer_id, payment_id),
  KEY idx_demo_creator (creator_id, design_id, payment_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
