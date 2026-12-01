package model

import (
	"context"
	"github.com/askxuan/common"

	"fmt"
	"github.com/askxuan/master-service/internal/types"
	"regexp"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// ============ 法师状态常量 ============

// 法师上下架状态常量
const (
	MasterShelfStatusOnShelf  = "on_shelf"  // 上架（C端可见）
	MasterShelfStatusOffShelf = "off_shelf" // 下架（C端不可见）
)

func NormalizeBeliefCode(code, masterType, sect string) string {
	code = strings.TrimSpace(strings.ToLower(code))
	if code == "taoism" {
		return "daoism"
	}
	if code != "" {
		return code
	}
	if strings.Contains(masterType, "道") || strings.Contains(sect, "全真") || strings.Contains(sect, "正一") {
		return "daoism"
	}
	if strings.Contains(masterType, "藏") || strings.Contains(sect, "格鲁") || strings.Contains(sect, "藏") {
		return "tibetan_buddhism"
	}
	if strings.Contains(masterType, "民间") {
		return "folk"
	}
	return "han_buddhism"
}

func IsValidBeliefCode(code string) bool {
	return regexp.MustCompile(`^[a-z][a-z0-9_]{2,31}$`).MatchString(code)
}

// 法师平台状态常量
const (
	MasterPlatformStatusNormal = "normal" // 正常
	MasterPlatformStatusBanned = "banned" // 封禁
)

// 法师认证状态常量
const (
	MasterAuthStatusVerified = "已认证"
	MasterAuthStatusPending  = "待审核"
)

// 寺院编码常量（与 temple-service 对齐，用于关联）
const (
	T001 = "T001"
	T002 = "T002"
	T003 = "T003"
	T004 = "T004"
	T005 = "T005"
	T006 = "T006"
)

// Master 法师表（对应 askxuan.master）
type Master struct {
	TraditionCodes         string  `db:"tradition_codes"`
	RegionCode             string  `db:"region_code" json:"regionCode"`
	RegionName             string  `db:"region_name" json:"regionName"`
	RegionInherited        bool    `db:"region_inherited" json:"regionInherited"`
	Id                     int64   `db:"id" json:"id"`
	Code                   string  `db:"code" json:"code"` // 法师编码 M001~M010
	DharmaName             string  `db:"dharma_name" json:"dharmaName"`
	LayName                string  `db:"lay_name" json:"layName"`
	TempleCode             string  `db:"temple_code" json:"templeCode"`
	Position               string  `db:"position" json:"position"`
	BeliefCode             string  `db:"belief_code" json:"beliefCode"`
	Sect                   string  `db:"sect" json:"sect"`
	Type                   string  `db:"type" json:"type"` // 佛教/道教
	AuthStatus             string  `db:"auth_status" json:"authStatus"`
	ShelfStatus            string  `db:"shelf_status" json:"shelfStatus"`
	PlatformStatus         string  `db:"platform_status" json:"platformStatus"`
	ManageBy               string  `db:"manage_by" json:"manageBy"`      // temple=寺庙绑定 / platform=平台(野生)
	Specialties            string  `db:"specialties" json:"specialties"` // 逗号分隔
	Avatar                 string  `db:"avatar" json:"avatar"`
	Rating                 float64 `db:"rating" json:"rating"`
	ConsultEnabled         bool    `db:"consult_enabled" json:"consultEnabled"`
	ConsultFee             float64 `db:"consult_fee" json:"consultFee"`
	ConsultValidHours      int     `db:"consult_valid_hours" json:"consultValidHours"`
	ConsultResponseMinutes int     `db:"consult_response_minutes" json:"consultResponseMinutes"`
	CreateTime             string  `db:"create_time" json:"createTime"`
	UpdateTime             string  `db:"update_time" json:"updateTime"`
}

// MasterModel 法师模型接口
type BookingMaster struct {
	Id                     int64   `db:"id"`
	Code                   string  `db:"code"`
	DharmaName             string  `db:"dharma_name"`
	TempleCode             string  `db:"temple_code"`
	TempleName             string  `db:"temple_name"`
	ParentAllowed          bool    `db:"parent_allowed"`
	AuthStatus             string  `db:"auth_status"`
	ShelfStatus            string  `db:"shelf_status"`
	PlatformStatus         string  `db:"platform_status"`
	ConsultEnabled         bool    `db:"consult_enabled"`
	ConsultFee             float64 `db:"consult_fee"`
	ConsultValidHours      int32   `db:"consult_valid_hours"`
	ConsultResponseMinutes int32   `db:"consult_response_minutes"`
}

type MasterModel interface {
	FindBookingMaster(ctx context.Context, code string, id int64) (*BookingMaster, error)
	FindOne(ctx context.Context, id int64) (*Master, error)
	FindByCode(ctx context.Context, code string) (*Master, error)
	// FindList 寺院查询本寺院法师列表（按 templeCode + shelfStatus 筛选）
	FindList(ctx context.Context, templeCode, shelfStatus string, page, size int) ([]*Master, int64, error)
	// FindAll 平台查询所有法师（按 shelfStatus 筛选，空则全部）
	FindAll(ctx context.Context, shelfStatus string, page, size int) ([]*Master, int64, error)
	// FindPlatformList 平台查询全量法师，不应用 C 端可见性条件。
	FindPlatformList(ctx context.Context, beliefCode, sect, mtype, templeCode, authStatus, shelfStatus, platformStatus, regionCode, traditionCode string, page, size int) ([]*Master, int64, error)
	// FindCList C端公开列表（仅 on_shelf + normal），按 sect/type/templeCode/manageBy/serviceCode 筛选
	FindCList(ctx context.Context, beliefCode, sect, mtype, templeCode, manageBy, serviceCode, regionCode string, page, size int) ([]*Master, int64, error)
	ParentAllowsNewBusiness(ctx context.Context, templeCode string) (bool, error)
	FindTempleNameByCode(ctx context.Context, templeCode string) (string, error)
	Insert(ctx context.Context, data *Master) (int64, error)
	InsertWithAffiliation(ctx context.Context, data *Master, codes []string) (int64, error)
	Update(ctx context.Context, data *Master) error
	UpdateWorkspaceProfile(ctx context.Context, data *Master) error
	UpdateWithAffiliation(ctx context.Context, data *Master, codes []string) error
	UpdateShelfStatus(ctx context.Context, id int64, status string) error
	UpdatePlatformStatus(ctx context.Context, id int64, status string) error
	UpdateAuthStatus(ctx context.Context, code, status string) error
	UpdateConsultConfig(ctx context.Context, id int64, enabled bool, fee float64, validHours, responseMinutes int) error
	// NextCode 生成下一个法师编码（基于 MAX(id)+1，格式 M00x）
	NextCode(ctx context.Context) (string, error)
	// NextWildCode 生成下一个野生大师编码（格式 W00x）
	NextWildCode(ctx context.Context) (string, error)
	ListServiceTagsByMaster(ctx context.Context, masterCode string) ([]*MasterServiceTag, error)
	// ListServiceTagsByMasters 批量查询大师服务标签（按 master_code 分组）
	ListServiceTagsByMasters(ctx context.Context, masterCodes []string) (map[string][]*MasterServiceTag, error)
	ReplaceServiceTags(ctx context.Context, masterCode string, tags []types.MasterServiceTagItem) error
	// CountServiceType 校验服务编码存在于固定目录（跨库只读 askxuan_temple.service_type）
	CountServiceType(ctx context.Context, serviceCode string) (int64, error)
}

type masterModel struct {
	conn  sqlx.SqlConn
	table string
}

// NewMasterModel 构造法师模型
func NewMasterModel(conn sqlx.SqlConn) MasterModel {
	return &masterModel{conn: conn, table: "master"}
}

// Booking and chat need the current parent status, but never directory tags or region labels.
func (m *masterModel) FindBookingMaster(ctx context.Context, code string, id int64) (*BookingMaster, error) {
	where, value := "m.id=?", any(id)
	if code != "" {
		where, value = "m.code=?", code
	}
	query := `SELECT m.id,m.code,m.dharma_name,m.temple_code,COALESCE(t.name,'') AS temple_name,
		(m.temple_code='' OR COALESCE(t.auth_status='certified' AND t.platform_status='normal',0)) AS parent_allowed,
		m.auth_status,m.shelf_status,m.platform_status,m.consult_enabled,m.consult_fee,m.consult_valid_hours,m.consult_response_minutes
		FROM master m LEFT JOIN askxuan_temple.temple t ON t.code=m.temple_code WHERE ` + where
	var row BookingMaster
	if err := m.conn.QueryRowCtx(ctx, &row, query, value); err != nil {
		return nil, err
	}
	return &row, nil
}

func (m *masterModel) FindOne(ctx context.Context, id int64) (*Master, error) {
	var master Master
	query := fmt.Sprintf("SELECT %s FROM %s WHERE id = ?", masterRows, m.table)
	err := m.conn.QueryRowCtx(ctx, &master, query, id)
	if err != nil {
		return nil, err
	}
	return &master, nil
}

func (m *masterModel) FindByCode(ctx context.Context, code string) (*Master, error) {
	var master Master
	query := fmt.Sprintf("SELECT %s FROM %s WHERE code = ?", masterRows, m.table)
	err := m.conn.QueryRowCtx(ctx, &master, query, code)
	if err != nil {
		return nil, err
	}
	return &master, nil
}

func (m *masterModel) FindList(ctx context.Context, templeCode, shelfStatus string, page, size int) ([]*Master, int64, error) {
	where := "WHERE temple_code = ?"
	args := []interface{}{templeCode}
	if shelfStatus != "" {
		where += " AND shelf_status = ?"
		args = append(args, shelfStatus)
	}
	return m.queryPage(ctx, where, args, "ORDER BY id DESC", page, size)
}

func (m *masterModel) FindAll(ctx context.Context, shelfStatus string, page, size int) ([]*Master, int64, error) {
	where := ""
	args := []interface{}{}
	if shelfStatus != "" {
		where = "WHERE shelf_status = ?"
		args = append(args, shelfStatus)
	}
	return m.queryPage(ctx, where, args, "ORDER BY id DESC", page, size)
}

func (m *masterModel) FindPlatformList(ctx context.Context, beliefCode, sect, mtype, templeCode, authStatus, shelfStatus, platformStatus, regionCode, traditionCode string, page, size int) ([]*Master, int64, error) {
	where, args := buildPlatformMasterWhere(beliefCode, sect, mtype, templeCode, authStatus, shelfStatus, platformStatus, regionCode, traditionCode)
	return m.queryPage(ctx, where, args, "ORDER BY id DESC", page, size)
}

func buildPlatformMasterWhere(beliefCode, sect, mtype, templeCode, authStatus, shelfStatus, platformStatus, regionCode, traditionCode string) (string, []interface{}) {
	where := "WHERE 1 = 1"
	args := make([]interface{}, 0, 7)
	filters := []struct {
		column string
		value  string
	}{
		{"sect", sect},
		{"type", mtype},
		{"temple_code", templeCode},
		{"auth_status", authStatus},
		{"shelf_status", shelfStatus},
		{"platform_status", platformStatus},
	}
	if beliefCode == "daoism" || beliefCode == "taoism" {
		where += " AND belief_code IN (?,?)"
		args = append(args, "daoism", "taoism")
	} else if beliefCode != "" {
		where += " AND belief_code = ?"
		args = append(args, beliefCode)
	}
	for _, filter := range filters {
		if filter.value != "" {
			where += " AND " + filter.column + " = ?"
			args = append(args, filter.value)
		}
	}
	if regionCode != "" {
		where += " AND " + masterRegionCode + " = ?"
		args = append(args, regionCode)
	}
	if traditionCode != "" {
		where += " AND EXISTS (SELECT 1 FROM askxuan_temple.provider_directory_tag pdt WHERE pdt.provider_kind='master' AND pdt.provider_code=master.code AND pdt.tag_code=?)"
		args = append(args, traditionCode)
	}
	return where, args
}

func (m *masterModel) FindCList(ctx context.Context, beliefCode, sect, mtype, templeCode, manageBy, serviceCode, regionCode string, page, size int) ([]*Master, int64, error) {
	where := "WHERE shelf_status = ? AND platform_status = ? AND auth_status='已认证' AND " + masterParentNewBusinessSQL
	args := []interface{}{MasterShelfStatusOnShelf, MasterPlatformStatusNormal}
	if beliefCode != "" {
		if beliefCode == "daoism" || beliefCode == "taoism" {
			where += " AND belief_code IN (?,?)"
			args = append(args, "daoism", "taoism")
		} else {
			where += " AND belief_code = ?"
			args = append(args, beliefCode)
		}
	}
	if sect != "" {
		where += " AND sect = ?"
		args = append(args, sect)
	}
	if mtype != "" {
		where += " AND type = ?"
		args = append(args, mtype)
	}
	if templeCode != "" {
		where += " AND temple_code = ?"
		args = append(args, templeCode)
	}
	if manageBy != "" {
		where += " AND manage_by = ?"
		args = append(args, manageBy)
	}
	if serviceCode != "" {
		// 按可提供服务筛选：本人已开放的服务标签；目录推荐关系不代表可执行服务
		where += " AND EXISTS (SELECT 1 FROM " + masterServiceTagTable + " mst WHERE mst.master_code = " + m.table + ".code AND mst.service_code = ? AND mst.status = 'enabled')"
		args = append(args, serviceCode)
	}
	if regionCode != "" {
		where += " AND " + masterRegionCode + " = ?"
		args = append(args, regionCode)
	}
	return m.queryPage(ctx, where, args, "ORDER BY rating DESC, id DESC", page, size)
}

// A temple's display shelf affects its own directory/services. Certification or
// a platform ban also stops affiliated masters from accepting new business.
const masterParentNewBusinessSQL = `(master.temple_code='' OR EXISTS(SELECT 1 FROM askxuan_temple.temple parent_temple WHERE parent_temple.code=master.temple_code AND parent_temple.auth_status='certified' AND parent_temple.platform_status='normal'))`

func (m *masterModel) ParentAllowsNewBusiness(ctx context.Context, templeCode string) (bool, error) {
	if templeCode == "" {
		return true, nil
	}
	var n int64
	err := m.conn.QueryRowCtx(ctx, &n, `SELECT COUNT(*) FROM askxuan_temple.temple WHERE code=? AND auth_status='certified' AND platform_status='normal'`, templeCode)
	return n == 1, err
}

func (m *masterModel) FindTempleNameByCode(ctx context.Context, templeCode string) (string, error) {
	var name string
	err := m.conn.QueryRowCtx(ctx, &name, "SELECT name FROM askxuan_temple.temple WHERE code = ?", templeCode)
	return name, err
}

func (m *masterModel) queryPage(ctx context.Context, where string, args []interface{}, orderBy string, page, size int) ([]*Master, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	offset := (page - 1) * size

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(1) FROM %s %s", m.table, where)
	err := m.conn.QueryRowCtx(ctx, &total, countQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []*Master{}, 0, nil
	}

	var list []*Master
	listQuery := fmt.Sprintf("SELECT %s FROM %s %s %s LIMIT %d, %d", masterRows, m.table, where, orderBy, offset, size)
	err = m.conn.QueryRowsCtx(ctx, &list, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (m *masterModel) Insert(ctx context.Context, data *Master) (int64, error) {
	return insertMaster(ctx, m.conn, data)
}

func insertMaster(ctx context.Context, session sqlx.Session, data *Master) (int64, error) {
	query := "INSERT INTO master (code, dharma_name, lay_name, temple_code, position, belief_code, sect, type, auth_status, shelf_status, platform_status, manage_by, specialties, avatar, rating, consult_enabled, consult_fee, consult_valid_hours, consult_response_minutes) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"
	res, err := session.ExecCtx(ctx, query,
		data.Code, data.DharmaName, data.LayName, data.TempleCode, data.Position, data.BeliefCode,
		data.Sect, data.Type, data.AuthStatus, data.ShelfStatus, data.PlatformStatus, data.ManageBy,
		data.Specialties, data.Avatar, data.Rating, data.ConsultEnabled, data.ConsultFee,
		data.ConsultValidHours, data.ConsultResponseMinutes)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (m *masterModel) Update(ctx context.Context, data *Master) error {
	return updateMaster(ctx, m.conn, data)
}

// A self-service profile request may have read the entity before a concurrent
// administrator changed its affiliation. Only persist fields this surface owns.
func (m *masterModel) UpdateWorkspaceProfile(ctx context.Context, data *Master) error {
	_, err := m.conn.ExecCtx(ctx, "UPDATE master SET specialties=?,avatar=? WHERE id=? AND code=?", data.Specialties, data.Avatar, data.Id, data.Code)
	return err
}

func updateMaster(ctx context.Context, session sqlx.Session, data *Master) error {
	query := "UPDATE master SET dharma_name = ?, lay_name = ?, position = ?, belief_code = ?, sect = ?, type = ?, specialties = ?, avatar = ?, consult_enabled = ?, consult_fee = ?, consult_valid_hours = ?, consult_response_minutes = ? WHERE id = ?"
	_, err := session.ExecCtx(ctx, query,
		data.DharmaName, data.LayName, data.Position, data.BeliefCode, data.Sect, data.Type,
		data.Specialties, data.Avatar, data.ConsultEnabled, data.ConsultFee,
		data.ConsultValidHours, data.ConsultResponseMinutes, data.Id)
	return err
}

func (m *masterModel) UpdateShelfStatus(ctx context.Context, id int64, status string) error {
	query := fmt.Sprintf("UPDATE %s SET shelf_status = ? WHERE id = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, status, id)
	return err
}

func (m *masterModel) UpdatePlatformStatus(ctx context.Context, id int64, status string) error {
	if status != "normal" && status != "banned" {
		return common.ErrParamInvalid
	}
	return m.conn.TransactCtx(ctx, func(ctx context.Context, tx sqlx.Session) error {
		var previous struct {
			Code   string `db:"code"`
			Status string `db:"platform_status"`
		}
		if err := tx.QueryRowCtx(ctx, &previous, "SELECT code,platform_status FROM master WHERE id=? FOR UPDATE", id); err != nil {
			return err
		}
		if previous.Status == status {
			return nil
		}
		if _, err := tx.ExecCtx(ctx, "UPDATE master SET platform_status=?,shelf_status=IF(?='banned','off_shelf',shelf_status) WHERE id=?", status, status, id); err != nil {
			return err
		}
		_, err := tx.ExecCtx(ctx, "UPDATE askxuan_auth.admin_account SET authz_version=authz_version+1 WHERE master_id=?", previous.Code)
		return err
	})
}

func (m *masterModel) UpdateAuthStatus(ctx context.Context, code, status string) error {
	query := fmt.Sprintf("UPDATE %s SET auth_status = ? WHERE code = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, status, code)
	return err
}

func (m *masterModel) UpdateConsultConfig(ctx context.Context, id int64, enabled bool, fee float64, validHours, responseMinutes int) error {
	_, err := m.conn.ExecCtx(ctx, `UPDATE master SET consult_enabled=?,consult_fee=?,consult_valid_hours=?,consult_response_minutes=? WHERE id=?`, enabled, fee, validHours, responseMinutes, id)
	return err
}

func (m *masterModel) NextCode(ctx context.Context) (string, error) {
	var nextId int64
	query := fmt.Sprintf("SELECT IFNULL(MAX(id), 0) + 1 FROM %s", m.table)
	err := m.conn.QueryRowCtx(ctx, &nextId, query)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("M%03d", nextId), nil
}

func (m *masterModel) NextWildCode(ctx context.Context) (string, error) {
	var count int64
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE manage_by='platform'", m.table)
	if err := m.conn.QueryRowCtx(ctx, &count, query); err != nil {
		return "", err
	}
	return fmt.Sprintf("W%03d", count+1), nil
}

// masterRows 法师表查询字段
const masterOwnRegion = "(SELECT pr.region_code FROM askxuan_temple.provider_region pr WHERE pr.provider_kind='master' AND pr.provider_code=master.code)"
const masterRegionCode = "COALESCE(" + masterOwnRegion + ",(SELECT pr.region_code FROM askxuan_temple.provider_region pr WHERE pr.provider_kind='temple' AND pr.provider_code=master.temple_code AND master.manage_by='temple'),'')"
const masterRegionColumns = masterRegionCode + " AS region_code, COALESCE((SELECT rt.name FROM askxuan_temple.region_tag rt WHERE rt.code=" + masterRegionCode + "),'') AS region_name, (master.manage_by='temple' AND " + masterOwnRegion + " IS NULL) AS region_inherited"

var masterRows = common.DirectoryTagColumns("master", "master.code") + ", " + masterRegionColumns + ", " + "id, code, dharma_name, lay_name, temple_code, position, belief_code, sect, type, auth_status, shelf_status, platform_status, manage_by, specialties, avatar, rating, consult_enabled, consult_fee, consult_valid_hours, consult_response_minutes, create_time, update_time"
