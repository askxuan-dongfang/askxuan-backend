package cashier

import (
	"encoding/json"
	"github.com/askxuan/payment-service/internal/balance"
	"os"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// The garden atomically replaces this projection of a published directory.
// No drafts, user data, shared database credentials or model configuration cross this boundary.
type GardenSlot struct {
	Site    int    `json:"site"`
	Hall    int    `json:"hall"`
	Venue   string `json:"venue"`
	Zone    string `json:"zone"`
	Enabled bool   `json:"enabled"`
}
type GardenOffer struct {
	GardenProduct
	Enabled bool     `json:"enabled"`
	Venues  []string `json:"venues"`
}
type gardenPolicy struct {
	Version  int64         `json:"version"`
	Slots    []GardenSlot  `json:"slots"`
	Products []GardenOffer `json:"products"`
}

func readGardenPolicy() (gardenPolicy, error) {
	var p gardenPolicy
	path := os.Getenv("ASKXUAN_GARDEN_POLICY")
	if path == "" {
		for i, count := range []int{6, 5, 2, 3, 2, 2, 1, 1} {
			for hall := 0; hall < count; hall++ {
				p.Slots = append(p.Slots, GardenSlot{Site: 21 + i, Hall: hall, Enabled: true})
			}
		}
		for _, x := range gardenProducts {
			p.Products = append(p.Products, GardenOffer{GardenProduct: x, Enabled: true})
		}
		return p, nil
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) > 4<<20 || json.Unmarshal(data, &p) != nil || p.Version < 1 || len(p.Slots) == 0 || len(p.Products) == 0 {
		return gardenPolicy{}, balance.ErrUnavailable
	}
	seen := map[[2]int]bool{}
	for _, s := range p.Slots {
		key := [2]int{s.Site, s.Hall}
		if s.Site < 21 || s.Site > 999 || s.Hall < 0 || s.Hall >= 6 || s.Venue == "" || s.Zone == "" || seen[key] {
			return gardenPolicy{}, balance.ErrUnavailable
		}
		seen[key] = true
	}
	skus := map[string]bool{}
	for _, x := range p.Products {
		if x.SKU == "" || len(x.SKU) > 40 || skus[strings.ToLower(x.SKU)] || x.Cents < 1 || x.Cents > 9999999 || x.Days < 0 || x.Days > 36500 || x.Title == "" || utf8.RuneCountInString(x.Title) > 64 {
			return gardenPolicy{}, balance.ErrUnavailable
		}
		skus[strings.ToLower(x.SKU)] = true
		switch x.Category {
		case "lamp", "offering", "memory", "lantern", "incense":
			if x.Days == 0 {
				return gardenPolicy{}, balance.ErrUnavailable
			}
		case "support", "bell", "outfit", "beads", "wood":
			if x.Days != 0 {
				return gardenPolicy{}, balance.ErrUnavailable
			}
		default:
			return gardenPolicy{}, balance.ErrUnavailable
		}
	}
	return p, nil
}
func (p gardenPolicy) catalog(s *Store) []GardenProduct {
	mode := s.gardenMode()
	items := []GardenProduct{}
	for _, o := range p.Products {
		if o.Enabled && (mode == "mock" || mode != "" && s.Stripe != nil && slices.Contains(s.Stripe.GardenSKUs, o.SKU)) {
			items = append(items, o.GardenProduct)
		}
	}
	return items
}
func (p gardenPolicy) allows(r GardenRequest) bool {
	if r.Version != p.Version && !(p.Version == 1 && r.Version == 0) {
		return false
	}
	for _, slot := range p.Slots {
		if slot.Site == r.Site && slot.Hall == r.Hall && slot.Enabled {
			for _, offer := range p.Products {
				if offer.SKU == r.SKU && offer.Enabled {
					if r.Version == 0 && p.Version == 1 && !slices.Contains(gardenProducts, offer.GardenProduct) {
						return false
					}
					return len(offer.Venues) == 0 || slices.Contains(offer.Venues, slot.Venue)
				}
			}
		}
	}
	return false
}
func (p gardenPolicy) offset(site int) (int, error) {
	for _, slot := range p.Slots {
		if slot.Site != site {
			continue
		}
		if slot.Zone == "" {
			return map[int]int{21: 480, 22: 480, 23: 540, 24: 540, 25: 420, 26: 420, 27: 330, 28: 420}[site], nil
		}
		zone, err := time.LoadLocation(slot.Zone)
		if err != nil {
			return 0, balance.ErrUnavailable
		}
		_, seconds := time.Now().In(zone).Zone()
		return seconds / 60, nil
	}
	return 0, balance.ErrUnavailable
}
