-- Test DB users only. The service and gateway perform their usual authorization.
GRANT INSERT,UPDATE(password) ON askxuan_user.user TO 'auth_user'@'%';
GRANT INSERT ON askxuan_user.user_profile TO 'auth_user'@'%';
GRANT INSERT(code,dharma_name,lay_name,temple_code,position,belief_code,sect,type,auth_status,shelf_status,platform_status,manage_by,specialties,avatar,rating,consult_enabled,consult_fee,consult_valid_hours,consult_response_minutes) ON askxuan_master.master TO 'auth_user'@'%';
GRANT INSERT(master_code,bio,pricing) ON askxuan_master.master_profile_ext TO 'auth_user'@'%';
GRANT INSERT(code,name,region,type,belief_code,sect,status,auth_status,platform_status,shelf_status,address,description) ON askxuan_temple.temple TO 'auth_user'@'%';
