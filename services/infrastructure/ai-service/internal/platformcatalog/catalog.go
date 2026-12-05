// Package platformcatalog verifies navigation targets against the live AskXuan catalog.
package platformcatalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/askxuan/common"
)

const (
	Ready       = "ready"
	Degraded    = "degraded"
	Unavailable = "unavailable"

	gatewayOrigin = "http://askxuan-gateway-service:8080"
	maxCandidates = 4
	maxFollowups  = 8
)

var (
	ErrInvalidConstraints = errors.New("invalid catalog constraints")
	errUnavailable        = errors.New("business catalog unavailable")
	errMissing            = errors.New("business catalog item unavailable")
	resourceKey           = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_-]{0,63}$`)
	topicKey              = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)
	bookingZone           = time.FixedZone("UTC+8", 8*60*60)
)

type Candidate struct {
	Kind        string   `json:"kind"`
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Detail      string   `json:"detail"`
	TempleID    string   `json:"templeId,omitempty"`
	ServiceCode string   `json:"serviceCode,omitempty"`
	Date        string   `json:"date,omitempty"`
	SlotCode    string   `json:"slotCode,omitempty"`
	Diy         *DiyPlan `json:"diy,omitempty"`
}

type Constraints struct {
	Kind        string `json:"kind"`
	Keyword     string `json:"keyword,omitempty"`
	Region      string `json:"region,omitempty"`
	Date        string `json:"date,omitempty"`
	Period      string `json:"period,omitempty"`
	TempleID    string `json:"templeId,omitempty"`
	TempleName  string `json:"templeName,omitempty"`
	ServiceCode string `json:"serviceCode,omitempty"`
	BudgetCents int    `json:"budgetCents,omitempty"`
	WristSizeMM int    `json:"wristSizeMm,omitempty"`
	Style       string `json:"style,omitempty"`
}

type Result struct {
	Items  []Candidate `json:"items"`
	Status string      `json:"status"`
}

type Topic struct {
	Code, Title string
	Ready       bool
	PriceCents  int64
}

type TopicsFunc func(context.Context) ([]Topic, error)
type LookupFunc func(context.Context, Constraints) (Result, error)

type Client struct {
	origin *url.URL
	http   *http.Client
	now    func() time.Time
}

func New(origin string) (*Client, error) {
	if origin == "" {
		origin = gatewayOrigin
	}
	base, err := url.Parse(origin)
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") || base.User != nil || base.Host == "" ||
		(base.Path != "" && base.Path != "/") || base.RawQuery != "" || base.ForceQuery || base.Fragment != "" {
		return nil, errUnavailable
	}
	if base.Scheme != "http" || base.Host != "askxuan-gateway-service:8080" {
		host := base.Hostname()
		ip := net.ParseIP(host)
		if (host != "localhost" && (ip == nil || !ip.IsLoopback())) || base.Port() == "" {
			return nil, errUnavailable
		}
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	return &Client{
		origin: base,
		http: &http.Client{Transport: transport, Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
		now: time.Now,
	}, nil
}

func (c *Client) Lookup(ctx context.Context, f Constraints, topics TopicsFunc) (Result, error) {
	out := Result{Items: []Candidate{}, Status: Ready}
	f.Keyword = strings.TrimSpace(f.Keyword)
	f.Region = strings.TrimSpace(f.Region)
	f.TempleName = strings.TrimSpace(f.TempleName)
	if !f.valid() {
		return out, ErrInvalidConstraints
	}
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	if f.Kind == "topic" {
		if topics == nil {
			out.Status = Unavailable
			return out, nil
		}
		list, err := topics(ctx)
		if err != nil {
			out.Status = Unavailable
			return out, nil
		}
		for _, item := range list {
			title := label(item.Title)
			price := float64(item.PriceCents) / 100
			if item.Ready && topicKey.MatchString(item.Code) && title != "" && withinBudget(&price, f.BudgetCents) && matches(f.Keyword, title, item.Code) {
				out.add(Candidate{Kind: f.Kind, ID: item.Code, Title: title, Detail: "专题报告 · " + priceText(price)})
			}
		}
		return out, nil
	}
	if c == nil {
		out.Status = Unavailable
		return out, nil
	}
	if f.Date != "" {
		today := c.now().In(bookingZone)
		if f.Date < today.Format(time.DateOnly) || f.Date > today.AddDate(0, 0, 6).Format(time.DateOnly) {
			return out, nil
		}
	}
	var err error
	switch f.Kind {
	case "temple", "temple_service":
		err = c.lookupTemples(ctx, f, &out)
	case "master":
		err = c.lookupMasters(ctx, f, &out)
	case "product", "diy_design":
		err = c.lookupGoods(ctx, f, &out)
	case "diy_editor":
		return c.planDIY(ctx, f)
	}
	if err != nil && !errors.Is(err, errMissing) {
		out.Status = Unavailable
	}
	return out, nil
}

func (f Constraints) valid() bool {
	if !filterText(f.Keyword, 48) || !filterText(f.Region, 40) || !filterText(f.TempleName, 48) ||
		(f.TempleID != "" && !resourceKey.MatchString(f.TempleID)) ||
		(f.ServiceCode != "" && !resourceKey.MatchString(f.ServiceCode)) ||
		f.BudgetCents < 0 || f.BudgetCents > 100000000 {
		return false
	}
	if f.Date != "" {
		date, err := time.Parse(time.DateOnly, f.Date)
		if f.Kind != "temple_service" || err != nil || date.Format(time.DateOnly) != f.Date {
			return false
		}
	}
	if (f.TempleName != "" && f.Kind != "temple_service") ||
		(f.Period != "" && (f.Date == "" || (f.Period != "am" && f.Period != "pm" && f.Period != "evening"))) {
		return false
	}
	if f.Kind != "diy_editor" && (f.WristSizeMM != 0 || f.Style != "") {
		return false
	}
	switch f.Kind {
	case "temple":
		return f.BudgetCents == 0
	case "temple_service", "master":
		return true
	case "product", "diy_design", "topic":
		return f.TempleID == "" && f.ServiceCode == "" && f.Region == ""
	case "diy_editor":
		if f.TempleID != "" || f.ServiceCode != "" || f.Region != "" || (f.WristSizeMM != 0 && (f.WristSizeMM < 140 || f.WristSizeMM > 200)) {
			return false
		}
		switch f.Style {
		case "", "any", "dark", "light", "warm", "cool":
			return true
		}
	}
	return false
}

func (c *Client) get(ctx context.Context, path string, query url.Values, out any) error {
	u := *c.origin
	u.Path, u.RawQuery = path, query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return errUnavailable
	}
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return errUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return errUnavailable
	}
	const maxBytes = 4 * 1024 * 1024
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBytes+1))
	var envelope struct {
		Code *int            `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if err != nil || len(body) > maxBytes || json.Unmarshal(body, &envelope) != nil || envelope.Code == nil {
		return errUnavailable
	}
	switch *envelope.Code {
	case common.ErrTempleNotFound.Code, common.ErrTempleServiceNotFound.Code, common.ErrMasterNotFound.Code:
		return errMissing
	case 0:
		if len(envelope.Data) > 0 && string(envelope.Data) != "null" && json.Unmarshal(envelope.Data, out) == nil {
			return nil
		}
	}
	return errUnavailable
}

func (result *Result) add(item Candidate) {
	if len(result.Items) >= maxCandidates || item.Title == "" {
		return
	}
	for _, existing := range result.Items {
		if existing.Kind == item.Kind && existing.ID == item.ID {
			return
		}
	}
	result.Items = append(result.Items, item)
}

func (result *Result) partial(successes int, failed bool) {
	if failed && successes == 0 {
		result.Status = Unavailable
	} else if failed {
		result.Status = Degraded
	}
}

func filterText(text string, limit int) bool {
	lower := strings.ToLower(text)
	return utf8.RuneCountInString(text) <= limit && !strings.ContainsFunc(text, unicode.IsControl) &&
		!strings.Contains(lower, "://") && !strings.Contains(lower, "www.") && !strings.Contains(lower, "mailto:") && !strings.Contains(lower, "tel:")
}

func label(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if !filterText(text, 120) {
		return ""
	}
	return text
}

func matches(keyword string, values ...string) bool {
	if keyword == "" {
		return true
	}
	needle := strings.ToLower(keyword)
	for _, value := range values {
		if strings.Contains(strings.ToLower(value), needle) {
			return true
		}
	}
	return false
}

func withinBudget(price *float64, budgetCents int) bool {
	return price != nil && *price >= 0 && (budgetCents == 0 || *price <= float64(budgetCents)/100)
}

func priceText(price float64) string {
	if price == 0 {
		return "免费"
	}
	return fmt.Sprintf("¥%.2f", price)
}

func diyFallback() Candidate {
	return Candidate{Kind: "diy", ID: "diy", Title: "手串 DIY", Detail: "在 DIY 工作台挑选材料与调整设计"}
}

type directoryPage[T any] struct {
	List  []T `json:"list"`
	Total int `json:"total"`
}

type templeRow struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Region         string   `json:"region"`
	RegionCode     string   `json:"regionCode"`
	RegionName     string   `json:"regionName"`
	AuthStatus     string   `json:"authStatus"`
	PlatformStatus string   `json:"platformStatus"`
	ShelfStatus    string   `json:"shelfStatus"`
	ServiceCodes   []string `json:"serviceCodes"`
}

type templeServiceRow struct {
	TempleID string   `json:"templeCode"`
	Code     string   `json:"serviceCode"`
	Name     string   `json:"serviceName"`
	Status   string   `json:"status"`
	Price    *float64 `json:"price"`
}

func (c *Client) lookupTemples(ctx context.Context, f Constraints, out *Result) error {
	var page directoryPage[templeRow]
	var detail struct {
		Temple   templeRow          `json:"temple"`
		Services []templeServiceRow `json:"services"`
	}
	if f.TempleID == "" {
		query := url.Values{"page": {"1"}, "size": {"100"}}
		if f.ServiceCode != "" {
			query.Set("serviceCode", f.ServiceCode)
		}
		if err := c.get(ctx, "/api/v1/temples", query, &page); err != nil {
			return err
		}
		if page.List == nil {
			return errUnavailable
		}
	} else {
		if err := c.get(ctx, "/api/v1/temples/"+f.TempleID, nil, &detail); err != nil {
			return err
		}
		if detail.Temple.ID != f.TempleID || (f.Kind == "temple_service" && detail.Services == nil) {
			return errUnavailable
		}
		page.List, page.Total = []templeRow{detail.Temple}, 1
	}
	followups, successes := 0, 0
	failed := false
	for _, temple := range page.List {
		if len(out.Items) == maxCandidates {
			break
		}
		if !resourceKey.MatchString(temple.ID) || temple.AuthStatus != "certified" || temple.PlatformStatus != "normal" || temple.ShelfStatus != "on_shelf" ||
			!matches(f.Region, temple.RegionCode, temple.RegionName, temple.Region) {
			continue
		}
		name := label(temple.Name)
		if name == "" || !matches(f.TempleName, name) {
			continue
		}
		if f.Kind == "temple" {
			served := f.ServiceCode == ""
			for _, code := range temple.ServiceCodes {
				served = served || code == f.ServiceCode
			}
			if served && matches(f.Keyword, name, temple.ID) {
				region := label(temple.RegionName)
				if region == "" {
					region = label(temple.Region)
				}
				if region == "" {
					region = "公开寺院"
				}
				out.add(Candidate{Kind: f.Kind, ID: temple.ID, Title: name, Detail: region})
			}
			continue
		}
		if followups >= maxFollowups {
			failed = true
			break
		}
		services := detail.Services
		if f.TempleID == "" {
			followups++
			var listed directoryPage[templeServiceRow]
			if err := c.get(ctx, "/api/v1/temples/"+temple.ID+"/services", nil, &listed); err != nil {
				failed = failed || !errors.Is(err, errMissing)
				continue
			}
			if listed.List == nil {
				failed = true
				continue
			}
			services = listed.List
		}
		if f.Date == "" {
			successes++
		}
		for _, service := range services {
			if len(out.Items) == maxCandidates {
				break
			}
			serviceName := label(service.Name)
			fallbackName := name
			if f.TempleName != "" {
				fallbackName = ""
			}
			if service.TempleID != temple.ID || !resourceKey.MatchString(service.Code) || serviceName == "" || service.Status != "on_shelf" ||
				(f.ServiceCode != "" && f.ServiceCode != service.Code) || !matches(f.Keyword, serviceName, service.Code, fallbackName) {
				continue
			}
			item := Candidate{Kind: f.Kind, ID: temple.ID + ":" + service.Code, Title: serviceName, TempleID: temple.ID, ServiceCode: service.Code}
			if f.Date != "" {
				if followups >= maxFollowups {
					failed = true
					break
				}
				followups++
				found, err := c.availableSlot(ctx, f, &item, name)
				if err != nil {
					failed = failed || !errors.Is(err, errMissing)
					continue
				}
				successes++
				if found {
					out.add(item)
				}
			} else if withinBudget(service.Price, f.BudgetCents) {
				item.Detail = name + " · " + priceText(*service.Price)
				out.add(item)
			}
		}
	}
	out.partial(successes, failed)
	if page.Total > len(page.List) && len(out.Items) < maxCandidates && out.Status == Ready {
		out.Status = Degraded
	}
	return nil
}

func (c *Client) availableSlot(ctx context.Context, f Constraints, item *Candidate, templeName string) (bool, error) {
	var available struct {
		TempleID    string   `json:"templeId"`
		ServiceID   string   `json:"serviceId"`
		BookingDate string   `json:"bookingDate"`
		ServiceFee  *float64 `json:"serviceFee"`
		Slots       []struct {
			Code      string `json:"slotCode"`
			TimeRange string `json:"timeRange"`
			Remaining int    `json:"remaining"`
			Available bool   `json:"available"`
		} `json:"slots"`
	}
	q := url.Values{"templeId": {item.TempleID}, "serviceId": {item.ServiceCode}, "date": {f.Date}}
	if err := c.get(ctx, "/api/v1/bookings/availability", q, &available); err != nil {
		return false, err
	}
	if available.TempleID != item.TempleID || available.ServiceID != item.ServiceCode || available.BookingDate != f.Date || available.ServiceFee == nil || available.Slots == nil {
		return false, errUnavailable
	}
	if !withinBudget(available.ServiceFee, f.BudgetCents) {
		return false, nil
	}
	for _, slot := range available.Slots {
		if !slot.Available || slot.Remaining <= 0 || !resourceKey.MatchString(slot.Code) {
			continue
		}
		start, end, ok := strings.Cut(slot.TimeRange, "-")
		if !ok || len(start) < 5 || len(end) < 5 {
			continue
		}
		begins, startErr := time.ParseInLocation("2006-01-02 15:04", f.Date+" "+start[:5], bookingZone)
		ends, endErr := time.ParseInLocation("2006-01-02 15:04", f.Date+" "+end[:5], bookingZone)
		if startErr != nil || endErr != nil || !ends.After(begins) || !begins.After(c.now()) {
			continue
		}
		if hour := begins.Hour(); (f.Period == "am" && hour >= 12) || (f.Period == "pm" && (hour < 12 || hour >= 18)) || (f.Period == "evening" && hour < 18) {
			continue
		}
		item.Date, item.SlotCode = f.Date, slot.Code
		item.Detail = templeName + " · " + begins.Format("01-02 15:04") + "–" + ends.Format("15:04") + " · " + priceText(*available.ServiceFee)
		return true, nil
	}
	return false, nil
}

func (c *Client) lookupMasters(ctx context.Context, f Constraints, out *Result) error {
	var page directoryPage[struct {
		ID             string   `json:"id"`
		DharmaName     string   `json:"dharmaName"`
		PlatformStatus string   `json:"platformStatus"`
		ShelfStatus    string   `json:"shelfStatus"`
		AuthStatus     string   `json:"authStatus"`
		RegionCode     string   `json:"regionCode"`
		RegionName     string   `json:"regionName"`
		TempleID       string   `json:"templeId"`
		Specialties    []string `json:"specialties"`
		ConsultEnabled bool     `json:"consultEnabled"`
	}]
	q := url.Values{"page": {"1"}, "size": {"100"}}
	if f.TempleID != "" {
		q.Set("templeId", f.TempleID)
	}
	if f.ServiceCode != "" {
		q.Set("serviceCode", f.ServiceCode)
	}
	if err := c.get(ctx, "/api/v1/masters", q, &page); err != nil {
		return err
	}
	if page.List == nil {
		return errUnavailable
	}
	followups, successes := 0, 0
	failed := false
	for _, master := range page.List {
		if len(out.Items) == maxCandidates {
			break
		}
		if !resourceKey.MatchString(master.ID) || master.PlatformStatus != "normal" || master.ShelfStatus != "on_shelf" || master.AuthStatus != "已认证" || !master.ConsultEnabled ||
			(f.TempleID != "" && master.TempleID != f.TempleID) || !matches(f.Region, master.RegionCode, master.RegionName) ||
			(!matches(f.Keyword, master.DharmaName, master.ID) && !matches(f.Keyword, master.Specialties...)) {
			continue
		}
		if followups >= maxFollowups {
			failed = true
			break
		}
		followups++
		var quote struct {
			MasterID   string   `json:"masterId"`
			MasterName string   `json:"masterName"`
			TempleID   string   `json:"templeId"`
			Enabled    bool     `json:"enabled"`
			Fee        *float64 `json:"consultFee"`
		}
		if err := c.get(ctx, "/api/v1/consultations/quote", url.Values{"masterId": {master.ID}}, &quote); err != nil {
			failed = failed || !errors.Is(err, errMissing)
			continue
		}
		if quote.MasterID != master.ID || quote.TempleID != master.TempleID {
			failed = true
			continue
		}
		successes++
		if quote.Enabled && withinBudget(quote.Fee, f.BudgetCents) && *quote.Fee > 0 {
			out.add(Candidate{Kind: f.Kind, ID: master.ID, Title: label(quote.MasterName), Detail: "即时咨询 · " + priceText(*quote.Fee)})
		}
	}
	out.partial(successes, failed)
	if page.Total > len(page.List) && len(out.Items) < maxCandidates && out.Status == Ready {
		out.Status = Degraded
	}
	return nil
}

func (c *Client) lookupGoods(ctx context.Context, f Constraints, out *Result) error {
	var page directoryPage[struct {
		ID           int64    `json:"id"`
		Name         string   `json:"name"`
		Status       string   `json:"status"`
		Stock        int      `json:"stock"`
		Price        *float64 `json:"price"`
		IsExperience bool     `json:"isExperience"`
		Publication  *struct {
			ID          int64    `json:"id"`
			MaterialFee *float64 `json:"materialFee"`
		} `json:"publication"`
	}]
	q := url.Values{"page": {"1"}, "size": {"12"}}
	if f.Keyword != "" {
		q.Set("keyword", f.Keyword)
	}
	path := "/api/v1/diy/designs"
	if f.Kind == "product" {
		path = "/api/v1/products"
		q.Set("inStock", "true")
		if f.BudgetCents != 0 {
			q.Set("sort", "price_asc")
		}
	}
	if err := c.get(ctx, path, q, &page); err != nil {
		return err
	}
	if page.List == nil {
		return errUnavailable
	}
	var experience Result
	for _, row := range page.List {
		if row.ID <= 0 {
			continue
		}
		if f.Kind == "product" && row.Status == "on_shelf" && row.Stock > 0 && withinBudget(row.Price, f.BudgetCents) {
			item := Candidate{Kind: f.Kind, ID: strconv.FormatInt(row.ID, 10), Title: label(row.Name), Detail: "有库存 · 目录价 " + priceText(*row.Price)}
			if row.IsExperience {
				item.Detail = "体验商品 · 模拟流程 · 目录价 " + priceText(*row.Price)
				experience.add(item)
			} else {
				out.add(item)
			}
		}
		if f.Kind == "diy_design" && row.Status == "public" && row.Publication != nil && row.Publication.ID > 0 && withinBudget(row.Publication.MaterialFee, f.BudgetCents) {
			out.add(Candidate{Kind: f.Kind, ID: strconv.FormatInt(row.ID, 10), Title: label(row.Name), Detail: "公开设计 · 材料费 " + priceText(*row.Publication.MaterialFee)})
		}
	}
	if f.Kind == "product" && len(out.Items) == 0 && len(experience.Items) > 0 {
		out.Items = experience.Items
	}
	if f.Kind == "diy_design" && len(out.Items) == 0 {
		out.add(diyFallback())
	}
	if page.Total > len(page.List) && len(out.Items) < maxCandidates {
		out.Status = Degraded
	}
	return nil
}
