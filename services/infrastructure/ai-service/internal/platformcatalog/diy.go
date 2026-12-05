package platformcatalog

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

type DiyPlan struct {
	WristSizeMM int     `json:"wristSizeMm"`
	BudgetCents int     `json:"budgetCents,omitempty"`
	MaterialIDs []int64 `json:"materialIds"`
	CordID      int64   `json:"cordId"`
	Estimate    int     `json:"estimateCents"`
}

type diyMaterial struct {
	ID       int64    `json:"id"`
	Name     string   `json:"name"`
	Spec     string   `json:"spec"`
	Category string   `json:"category"`
	Shape    string   `json:"shape"`
	Color    string   `json:"colorHex"`
	Status   string   `json:"status"`
	Diameter float64  `json:"diameterMm"`
	Stock    int      `json:"stock"`
	Price    *float64 `json:"unitPrice"`
}

func (c *Client) planDIY(ctx context.Context, f Constraints) (Result, error) {
	fallback := Result{Items: []Candidate{diyFallback()}, Status: Ready}
	if f.WristSizeMM == 0 {
		return fallback, nil
	}
	var page directoryPage[diyMaterial]
	if err := c.get(ctx, "/api/v1/diy/materials", url.Values{"page": {"1"}, "size": {"100"}}, &page); err != nil || (page.List == nil && page.Total > 0) {
		return Result{Items: []Candidate{}, Status: Unavailable}, nil
	}
	if page.Total > len(page.List) {
		fallback.Status = Degraded
	}
	var beads []diyMaterial
	var cord *diyMaterial
	for _, row := range page.List {
		row.Name = label(row.Name)
		if row.ID <= 0 || row.Status != "on_shelf" || row.Stock <= 0 || row.Name == "" || !withinBudget(row.Price, f.BudgetCents) {
			continue
		}
		switch row.Category {
		case "cord":
			if cord == nil || *row.Price < *cord.Price {
				cord = &row
			}
		case "main_bead":
			if row.Shape == "round" && row.Diameter >= 4 && row.Diameter <= 20 && matchesDiyColor(row.Color, f.Style) {
				beads = append(beads, row)
			}
		}
	}
	if cord == nil {
		return fallback, nil
	}
	// Round, same-size beads use the editor's inner circumference estimate.
	const allowanceMM = 8
	target := float64(f.WristSizeMM + allowanceMM)
	quantity := func(bead diyMaterial) int { return int(math.Round(target/bead.Diameter + math.Pi)) }
	cordCents := int(math.Round(*cord.Price * 100))
	sort.SliceStable(beads, func(i, j int) bool {
		return *beads[i].Price*float64(quantity(beads[i])) < *beads[j].Price*float64(quantity(beads[j]))
	})
	for _, main := range beads {
		if !matches(f.Keyword, main.Name, main.Spec) {
			continue
		}
		count := quantity(main)
		cost := int(math.Round(*main.Price * 100))
		estimate := count*cost + cordCents
		if count > 60 || math.Abs((float64(count)-math.Pi)*main.Diameter-target) > 8 {
			continue
		}
		var accent *diyMaterial
		for _, option := range beads {
			accentEstimate := estimate - cost + int(math.Round(*option.Price*100))
			if option.ID != main.ID && !strings.EqualFold(option.Color, main.Color) && option.Diameter == main.Diameter &&
				main.Stock >= count-1 && (f.BudgetCents == 0 || accentEstimate <= f.BudgetCents) {
				accent, estimate = &option, accentEstimate
				break
			}
		}
		if (accent == nil && main.Stock < count) || (f.BudgetCents > 0 && estimate > f.BudgetCents) {
			continue
		}
		plan := DiyPlan{WristSizeMM: f.WristSizeMM, BudgetCents: f.BudgetCents, MaterialIDs: make([]int64, count), CordID: cord.ID, Estimate: estimate}
		for i := range plan.MaterialIDs {
			plan.MaterialIDs[i] = main.ID
		}
		detail := fmt.Sprintf("%s × %d", main.Name, count)
		if accent != nil {
			plan.MaterialIDs[0] = accent.ID
			detail = fmt.Sprintf("%s × %d · %s 点缀", main.Name, count-1, accent.Name)
		}
		id := sha256.Sum256([]byte(fmt.Sprintf("%d/%d/%d/%v", plan.WristSizeMM, plan.BudgetCents, plan.CordID, plan.MaterialIDs)))
		return Result{Status: Ready, Items: []Candidate{{Kind: "diy_editor", ID: fmt.Sprintf("%x", id[:16]), Title: "手串设计方案", Detail: detail, Diy: &plan}}}, nil
	}
	return fallback, nil
}

func matchesDiyColor(color, style string) bool {
	if style == "" || style == "any" {
		return true
	}
	if len(color) != 7 || color[0] != '#' {
		return false
	}
	rgb, err := strconv.ParseUint(color[1:], 16, 24)
	if err != nil {
		return false
	}
	r, g, b := int(rgb>>16), int(rgb>>8&255), int(rgb&255)
	switch style {
	case "dark":
		return max(r, g, b) < 130
	case "light":
		return (r+g+b)/3 >= 168
	case "warm":
		return r >= b+20 && r >= g
	case "cool":
		return b >= r+15 || g >= r+20
	}
	return false
}
