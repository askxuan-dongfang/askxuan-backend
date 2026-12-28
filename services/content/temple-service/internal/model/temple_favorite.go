package model

import (
	"context"
	"fmt"
	"strconv"

	"github.com/askxuan/common"
	"github.com/askxuan/temple-service/internal/types"
)

// templeFavoriteTable 寺院收藏表（位于 askxuan_temple 库）
const templeFavoriteTable = "temple_favorite"

// SetTempleFavorite 收藏/取消收藏寺院，返回操作后的收藏状态
func (m *defaultTempleModel) SetTempleFavorite(ctx context.Context, userId int64, templeCode string, favorited bool) (bool, error) {
	if favorited {
		_, err := m.conn.ExecCtx(ctx, "INSERT IGNORE INTO "+templeFavoriteTable+"(user_id,temple_code) VALUES(?,?)", userId, templeCode)
		return true, err
	}
	_, err := m.conn.ExecCtx(ctx, "DELETE FROM "+templeFavoriteTable+" WHERE user_id=? AND temple_code=?", userId, templeCode)
	return false, err
}

// ListFavoriteTemples 查询用户收藏的寺院列表（收藏时间倒序，上限 50）
func (m *defaultTempleModel) ListFavoriteTemples(ctx context.Context, userId int64) ([]types.Temple, error) {
	var rows []Temple
	query := fmt.Sprintf(`SELECT t.id, t.code, t.name, t.region, t.type, t.belief_code, t.sect, t.status,t.auth_status,t.platform_status,t.shelf_status,t.recommended,t.state_version, t.address, t.cover_image, t.rating, t.description, t.create_time, t.update_time, `+templeRegionColumns("t.code")+", "+common.DirectoryTagColumns("temple", "t.code")+` FROM %s t JOIN %s f ON f.temple_code = t.code WHERE f.user_id = ? AND t.auth_status='certified' AND t.platform_status='normal' AND t.shelf_status='on_shelf' ORDER BY f.create_time DESC, f.temple_code DESC LIMIT 50 OFFSET ?`, templeTable, templeFavoriteTable)
	if err := m.conn.QueryRowsCtx(ctx, &rows, query, userId, favoriteOffset(ctx)); err != nil {
		return nil, err
	}
	list := make([]types.Temple, 0, len(rows))
	for i := range rows {
		list = append(list, types.Temple{
			AuthStatus: rows[i].AuthStatus, PlatformStatus: rows[i].PlatformStatus, ShelfStatus: rows[i].ShelfStatus, Recommended: rows[i].Recommended, StateVersion: rows[i].StateVersion,
			Id:         rows[i].Code,
			Name:       rows[i].Name,
			Region:     rows[i].Region,
			RegionCode: rows[i].RegionCode, RegionName: rows[i].RegionName,
			Type:           rows[i].Type,
			BeliefCode:     rows[i].BeliefCode,
			TraditionCodes: common.SplitDirectoryTags(rows[i].TraditionCodes),
			Sect:           rows[i].Sect,
			Status:         rows[i].Status,
			Address:        rows[i].Address,
			CoverImage:     rows[i].CoverImage,
			Rating:         rows[i].Rating,
			Description:    rows[i].Description,
			ServiceCodes:   []string{},
			ServiceTags:    []string{},
		})
	}
	return list, nil
}

type favoritePageKey struct{}

func WithFavoritePage(ctx context.Context, page string) context.Context {
	n, _ := strconv.Atoi(page)
	if n < 1 {
		n = 1
	}
	if n > 10000 {
		n = 10000
	}
	return context.WithValue(ctx, favoritePageKey{}, (n-1)*50)
}
func favoriteOffset(ctx context.Context) int { n, _ := ctx.Value(favoritePageKey{}).(int); return n }
