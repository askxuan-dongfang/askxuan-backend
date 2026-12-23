-- 仅修正旧目录中海蓝宝的材质。crystal 纹理仍用于表现通透度。
SET NAMES utf8mb4;

UPDATE askxuan_diy.material
SET material_type = 'gemstone'
WHERE name = '海蓝宝' AND spec = '8mm' AND category = 'main_bead'
  AND material_type = 'crystal' AND texture_key = 'crystal';
