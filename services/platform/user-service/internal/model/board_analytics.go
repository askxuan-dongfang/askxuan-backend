package model

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var boardTime = time.FixedZone("Asia/Shanghai", 8*60*60)

const boardDate = "2006-01-02"
const boardDateTime = "2006-01-02 15:04:05.000000"
const sqlActivityTime = "'%Y-%m-%d %H:%i:%s.%f'"

var boards = []struct {
	name, keyAction string
	steps           []string
}{
	{"wish", "request", []string{"visit", "request", "paid", "fulfilled"}},
	{"diy", "save", []string{"visit", "design", "save", "paid"}},
	{"shop", "cart", []string{"visit", "product", "cart", "paid"}},
	{"ai", "ask", []string{"visit", "ask", "paid"}},
	{"points", "participate", []string{"visit", "participate"}},
}

var placements = []string{"home", "banner", "navigation"}

type BoardEventBatch struct {
	Client  string       `json:"client"`
	Visitor string       `json:"visitor"`
	Events  []BoardEvent `json:"events"`
}

type BoardEvent struct {
	ID         string `json:"id"`
	Board      string `json:"board"`
	Action     string `json:"action"`
	Placement  string `json:"placement"`
	At         int64  `json:"at"`
	DurationMS int    `json:"durationMs"`
}

func (batch BoardEventBatch) Valid(userID int64, now time.Time) bool {
	if (batch.Client != "h5" && batch.Client != "ios") || len(batch.Events) == 0 || len(batch.Events) > 20 ||
		(userID == 0 && (len(batch.Visitor) != 36 || uuid.Validate(batch.Visitor) != nil)) {
		return false
	}
	for _, event := range batch.Events {
		if len(event.ID) != 36 || uuid.Validate(event.ID) != nil || event.At < now.Add(-25*time.Hour).UnixMilli() ||
			event.At > now.Add(time.Minute).UnixMilli() || event.DurationMS < 0 || event.DurationMS > 86_400_000 {
			return false
		}
		validBoard := event.Board == "platform"
		for _, board := range boards {
			validBoard = validBoard || event.Board == board.name
		}
		if !validBoard || (event.Board == "platform" && (event.Action != "visit" || event.DurationMS != 0)) ||
			(event.Action != "visit" && event.DurationMS != 0) {
			return false
		}
		if event.Action == "show" || event.Action == "click" {
			if event.Placement != placements[0] && event.Placement != placements[1] && event.Placement != placements[2] {
				return false
			}
			continue
		}
		if event.Placement != "" {
			return false
		}
		switch event.Action {
		case "visit":
		case "design", "save":
			if event.Board != "diy" {
				return false
			}
		case "product", "cart":
			if event.Board != "shop" {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func WriteBoardEvents(ctx context.Context, db sqlx.SqlConn, batch BoardEventBatch, userID int64) error {
	actor := "g:" + batch.Client + ":" + strings.ToLower(batch.Visitor)
	if userID > 0 {
		actor = fmt.Sprintf("u:%d", userID)
	}
	values := make([]string, 0, len(batch.Events))
	args := make([]any, 0, len(batch.Events)*8)
	for _, event := range batch.Events {
		values = append(values, "(?,?,?,?,?,?,?,?)")
		args = append(args, actor, batch.Client, strings.ToLower(event.ID), event.Board, event.Action, event.Placement,
			time.UnixMilli(event.At).In(boardTime).Format(boardDateTime), event.DurationMS)
	}
	_, err := db.ExecCtx(ctx, `INSERT INTO board_activity (actor,client,id,board,action,placement,occurred_at,duration_ms) VALUES `+
		strings.Join(values, ",")+` ON DUPLICATE KEY UPDATE duration_ms=
		IF(board=VALUES(board) AND action='visit' AND VALUES(action)='visit',GREATEST(duration_ms,VALUES(duration_ms)),duration_ms)`, args...)
	return err
}

type BoardRate struct {
	Total   int `json:"total" db:"total"`
	Matched int `json:"matched" db:"matched"`
}

type BoardDay struct {
	Date     string `json:"date"`
	Users    int    `json:"users"`
	Visitors int    `json:"visitors"`
}

type BoardUsage struct {
	Users    int `json:"users"`
	Visitors int `json:"visitors"`
	MultiDay int `json:"multiDay"`
}

type BoardStep struct {
	Action string `json:"action"`
	Users  int    `json:"users"`
}

type BoardEntry struct {
	Placement string `json:"placement"`
	BoardRate
}

type BoardSummary struct {
	Board          string       `json:"board"`
	Trend          []BoardDay   `json:"trend"`
	Usage          BoardUsage   `json:"usage"`
	Visits         int          `json:"visits"`
	DwellSamples   int          `json:"dwellSamples"`
	Entry          BoardRate    `json:"entry"`
	Placements     []BoardEntry `json:"placements"`
	DwellMS        *int         `json:"dwellMs"`
	KeyUsers       int          `json:"keyUsers"`
	Funnel         []BoardStep  `json:"funnel"`
	Revisit        BoardRate    `json:"revisit"`
	Repurchase     *BoardRate   `json:"repurchase"`
	AskAgain       *BoardRate   `json:"askAgain,omitempty"`
	AILatencyMS    *int         `json:"aiLatencyMs,omitempty"`
	CampaignRepeat *BoardRate   `json:"campaignRepeat,omitempty"`
}

type BoardReport struct {
	CoverageStart string         `json:"coverageStart"`
	RevisitFrom   string         `json:"revisitFrom"`
	RevisitTo     string         `json:"revisitTo"`
	PurchaseFrom  string         `json:"purchaseFrom"`
	PurchaseTo    string         `json:"purchaseTo"`
	Trend         []BoardDay     `json:"trend"`
	Usage         BoardUsage     `json:"usage"`
	Business      BoardBusiness  `json:"business"`
	Boards        []BoardSummary `json:"boards"`
}

type reportEvent struct {
	Actor      string `db:"actor"`
	Client     string `db:"client"`
	Board      string `db:"board"`
	Action     string `db:"action"`
	Placement  string `db:"placement"`
	Time       string `db:"event_time"`
	DurationMS int    `db:"duration_ms"`
	Campaign   int64  `db:"campaign"`
}

func ReadBoardReport(ctx context.Context, db sqlx.SqlConn, days int, client string, now time.Time) (*BoardReport, error) {
	today := boardMidnight(now)
	start, end := today.AddDate(0, 0, 1-days), today.AddDate(0, 0, 1)
	revisitEnd, purchaseEnd := today.AddDate(0, 0, -7), today.AddDate(0, 0, -30)
	revisitStart, purchaseStart := revisitEnd.AddDate(0, 0, -days), purchaseEnd.AddDate(0, 0, -days)

	resp := &BoardReport{
		RevisitFrom: revisitStart.Format(boardDate), RevisitTo: revisitEnd.AddDate(0, 0, -1).Format(boardDate),
		PurchaseFrom: purchaseStart.Format(boardDate), PurchaseTo: purchaseEnd.AddDate(0, 0, -1).Format(boardDate),
	}
	if err := db.QueryRowCtx(ctx, &resp.CoverageStart, `SELECT COALESCE(DATE_FORMAT(MIN(occurred_at),'%Y-%m-%d'),'')
		FROM board_activity WHERE action='visit' AND (?='' OR client=?)`, client, client); err != nil {
		return nil, err
	}
	var events []reportEvent
	if err := db.QueryRowsPartialCtx(ctx, &events, `SELECT actor,client,board,action,placement,
		DATE_FORMAT(occurred_at,`+sqlActivityTime+`) AS event_time,duration_ms
		FROM board_activity WHERE occurred_at>=? AND occurred_at<? AND (?='' OR client=?)`,
		start.Format(boardDateTime), end.Format(boardDateTime), client, client); err != nil {
		return nil, err
	}
	business, err := boardBusinessEvents(ctx, db, start, end)
	if err != nil {
		return nil, err
	}
	summarizeBoardEvents(resp, events, business, start, days, client)

	resp.Business, err = readBoardBusiness(ctx, db, today.AddDate(0, 0, -89), end)
	if err != nil {
		return nil, err
	}
	revisits, err := boardRevisits(ctx, db, client, revisitStart, revisitEnd)
	if err != nil {
		return nil, err
	}
	purchases, err := boardRepurchases(ctx, db, purchaseStart, purchaseEnd)
	if err != nil {
		return nil, err
	}
	asks, err := boardAskAgain(ctx, db, revisitStart, revisitEnd)
	if err != nil {
		return nil, err
	}
	for i := range resp.Boards {
		row := &resp.Boards[i]
		row.Revisit = revisits[row.Board]
		if row.Board != "points" {
			rate := purchases[row.Board]
			row.Repurchase = &rate
		}
		if row.Board == "ai" {
			row.AskAgain = &asks
		}
	}
	return resp, nil
}

func boardMidnight(t time.Time) time.Time {
	y, m, d := t.In(boardTime).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, boardTime)
}

func boardRevisits(ctx context.Context, db sqlx.SqlConn, client string, start, end time.Time) (map[string]BoardRate, error) {
	var rows []struct {
		Board string `db:"board"`
		BoardRate
	}
	err := db.QueryRowsCtx(ctx, &rows, `WITH first_visit AS (
		SELECT actor,board,DATE(MIN(occurred_at)) AS first_day
		FROM board_activity
		WHERE action='visit' AND board<>'platform' AND occurred_at<? AND (?='' OR client=?)
		GROUP BY actor,board HAVING first_day>=?
	) SELECT board,COUNT(*) total,SUM(EXISTS (
		SELECT 1 FROM board_activity a WHERE a.actor=f.actor AND a.board=f.board AND a.action='visit'
		AND a.occurred_at>=f.first_day+INTERVAL 1 DAY AND a.occurred_at<f.first_day+INTERVAL 8 DAY
		AND (?='' OR a.client=?)
	)) matched FROM first_visit f GROUP BY board`, end.Format(boardDateTime), client, client, start.Format(boardDate), client, client)
	out := make(map[string]BoardRate, len(rows))
	for _, row := range rows {
		out[row.Board] = row.BoardRate
	}
	return out, err
}

func summarizeBoardEvents(out *BoardReport, events, business []reportEvent, start time.Time, days int, client string) {
	daily := make(map[string]map[string]map[string]struct{})
	for _, event := range events {
		if event.Action != "visit" {
			continue
		}
		for _, scope := range []string{"platform", event.Board} {
			if daily[scope] == nil {
				daily[scope] = make(map[string]map[string]struct{})
			}
			day := event.Time[:10]
			if daily[scope][day] == nil {
				daily[scope][day] = make(map[string]struct{})
			}
			daily[scope][day][event.Actor] = struct{}{}
		}
	}
	visitSummary := func(scope string) ([]BoardDay, BoardUsage) {
		trend := make([]BoardDay, days)
		activeDays := make(map[string]int)
		for i := range trend {
			day := start.AddDate(0, 0, i).Format(boardDate)
			trend[i].Date = day
			for actor := range daily[scope][day] {
				activeDays[actor]++
				if strings.HasPrefix(actor, "u:") {
					trend[i].Users++
				} else {
					trend[i].Visitors++
				}
			}
		}
		var usage BoardUsage
		for actor, count := range activeDays {
			if strings.HasPrefix(actor, "u:") {
				usage.Users++
			} else {
				usage.Visitors++
			}
			if count >= 2 {
				usage.MultiDay++
			}
		}
		return trend, usage
	}
	out.Trend, out.Usage = visitSummary("platform")
	all := append(events, business...)
	order := map[string]int{"show": 0, "click": 1, "visit": 2, "request": 3, "design": 3, "product": 3, "ask": 3, "participate": 3, "save": 4, "cart": 4, "paid": 5, "fulfilled": 6}
	sort.SliceStable(all, func(i, j int) bool {
		// Business clocks have second precision, so steps within that second use funnel order.
		if all[i].Time[:19] == all[j].Time[:19] {
			return order[all[i].Action] < order[all[j].Action]
		}
		return all[i].Time < all[j].Time
	})
	for _, board := range boards {
		trend, usage := visitSummary(board.name)
		row := BoardSummary{Board: board.name, Trend: trend, Usage: usage, Placements: make([]BoardEntry, 0, len(placements))}
		for _, step := range board.steps {
			row.Funnel = append(row.Funnel, BoardStep{Action: step})
		}
		stage := make(map[string]int)
		seen := make(map[[3]string]bool)
		shownUsers, clickedUsers := make(map[string]struct{}), make(map[string]struct{})
		keyUsers := make(map[string]struct{})
		campaigns := make(map[string]int64)
		var dwell, latency []int
		for _, event := range all {
			if event.Board != board.name {
				continue
			}
			if event.Action == "show" || event.Action == "click" {
				entry := [3]string{event.Actor, event.Client, event.Placement}
				if event.Action == "show" {
					shownUsers[event.Actor] = struct{}{}
					if _, exists := seen[entry]; !exists {
						seen[entry] = false
					}
				} else if _, exposed := seen[entry]; exposed {
					clickedUsers[event.Actor] = struct{}{}
					seen[entry] = true
				}
				continue
			}
			if event.Action == "visit" {
				row.Visits++
				if event.DurationMS > 0 {
					dwell = append(dwell, event.DurationMS)
				}
			}
			if event.Client != "" || client == "" || stage[event.Actor] > 0 {
				if event.Action == board.keyAction {
					keyUsers[event.Actor] = struct{}{}
				}
				if event.Action == "ask" && event.DurationMS > 0 {
					latency = append(latency, event.DurationMS)
				}
				if event.Campaign > 0 {
					previous := campaigns[event.Actor]
					if previous == 0 {
						campaigns[event.Actor] = event.Campaign
					} else if previous != event.Campaign {
						campaigns[event.Actor] = -1
					}
				}
			}
			step := stage[event.Actor]
			if step < len(row.Funnel) && row.Funnel[step].Action == event.Action {
				stage[event.Actor] = step + 1
				row.Funnel[step].Users++
			}
		}
		for _, placement := range placements {
			shown, clicked := make(map[string]struct{}), make(map[string]struct{})
			for key, matched := range seen {
				if key[2] == placement {
					shown[key[0]] = struct{}{}
					if matched {
						clicked[key[0]] = struct{}{}
					}
				}
			}
			row.Placements = append(row.Placements, BoardEntry{Placement: placement, BoardRate: BoardRate{Total: len(shown), Matched: len(clicked)}})
		}
		row.Entry = BoardRate{Total: len(shownUsers), Matched: len(clickedUsers)}
		row.DwellSamples = len(dwell)
		row.KeyUsers, row.DwellMS, row.AILatencyMS = len(keyUsers), boardMedian(dwell), boardMedian(latency)
		if board.name == "points" {
			rate := BoardRate{Total: len(campaigns)}
			for _, campaign := range campaigns {
				if campaign == -1 {
					rate.Matched++
				}
			}
			row.CampaignRepeat = &rate
		}
		out.Boards = append(out.Boards, row)
	}
}

func boardMedian(values []int) *int {
	if len(values) == 0 {
		return nil
	}
	sort.Ints(values)
	mid := len(values) / 2
	median := values[mid]
	if len(values)%2 == 0 {
		median = (values[mid-1] + median) / 2
	}
	return &median
}

type UserBoardActivity struct {
	Board    string `json:"board" db:"board"`
	Days     int    `json:"days" db:"days"`
	LastUsed string `json:"lastUsed" db:"last_used"`
}

func ReadUserBoardActivity(ctx context.Context, db sqlx.SqlConn, id int64, now time.Time) ([]UserBoardActivity, error) {
	rows := make([]UserBoardActivity, 0, len(boards))
	err := db.QueryRowsCtx(ctx, &rows, `SELECT board,COUNT(DISTINCT DATE(occurred_at)) days,
		DATE_FORMAT(MAX(occurred_at),'%Y-%m-%d %H:%i') last_used FROM board_activity
		WHERE actor=? AND action='visit' AND board<>'platform' AND occurred_at>=? AND occurred_at<?
		GROUP BY board ORDER BY days DESC,last_used DESC`,
		fmt.Sprintf("u:%d", id), boardMidnight(now).AddDate(0, 0, -29).Format(boardDateTime),
		boardMidnight(now).AddDate(0, 0, 1).Format(boardDateTime))
	return rows, err
}
