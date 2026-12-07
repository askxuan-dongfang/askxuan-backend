package platformcatalog

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"
)

const LookupToolName = "lookup_platform_catalog"
const CapabilityGuidanceLimit = 240

type Capability struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ToolName    string `json:"toolName"`
	Destination string `json:"destination"`
	Example     string `json:"example"`
}

type CapabilityPolicy struct {
	Code     string `json:"code"`
	Enabled  bool   `json:"enabled"`
	Guidance string `json:"guidance,omitempty"`
}

var capabilities = []Capability{
	{Code: "temple", Name: "寺院查找", Description: "查平台已认证且在架的寺院。", ToolName: LookupToolName, Destination: "/c/temples/:id", Example: "杭州有哪些寺院可以参访？"},
	{Code: "temple_service", Name: "寺院预约", Description: "查寺院已开放的服务，指定日期时核对真实可约场次。", ToolName: LookupToolName, Destination: "/c/temples/:templeId/booking", Example: "杭州明天下午有可预约的祈福场次吗？"},
	{Code: "master", Name: "师傅咨询", Description: "查开放即时咨询并已核对报价的师傅。", ToolName: LookupToolName, Destination: "/c/masters/:id", Example: "想找一位可以咨询八字的师傅。"},
	{Code: "product", Name: "商城商品", Description: "查正在销售、有库存的商品和已开放的体验商品。", ToolName: LookupToolName, Destination: "/c/shop/:id", Example: "商城里有 200 元以内的手串吗？"},
	{Code: "diy_design", Name: "公开 DIY 作品", Description: "浏览已经公开发布的 DIY 作品。", ToolName: LookupToolName, Destination: "/c/diy/:id", Example: "推荐几个公开的 DIY 手串作品。"},
	{Code: "diy_editor", Name: "DIY 手串搭配", Description: "帮用户搭配手串。按已确认的腕围、预算和风格查询在架材料，提供可编辑的方案。", ToolName: LookupToolName, Destination: "/c/diy/editor", Example: "腕围 16 厘米，帮我搭配一条 200 元以内的暖色手串。"},
	{Code: "topic", Name: "专题报告", Description: "查已开放且具备生成条件的专题报告。", ToolName: LookupToolName, Destination: "/c/ai/topics/:id", Example: "问玄有哪些可以查看的紫微专题报告？"},
}

func Capabilities() []Capability { return slices.Clone(capabilities) }

// NormalizeCapabilityPolicies preserves nil inheritance and an explicit empty allowlist.
func NormalizeCapabilityPolicies(policies []CapabilityPolicy) ([]CapabilityPolicy, error) {
	if policies == nil {
		return nil, nil
	}
	if len(policies) > len(capabilities) {
		return nil, errors.New("平台能力数量超出目录范围")
	}
	byCode := make(map[string]CapabilityPolicy, len(policies))
	for _, policy := range policies {
		if _, exists := byCode[policy.Code]; exists {
			return nil, errors.New("平台能力不可重复")
		}
		policy.Guidance = strings.TrimSpace(policy.Guidance)
		if utf8.RuneCountInString(policy.Guidance) > CapabilityGuidanceLimit {
			return nil, errors.New("平台能力使用指引最多 240 字")
		}
		byCode[policy.Code] = policy
	}
	out := make([]CapabilityPolicy, 0, len(policies))
	for _, capability := range capabilities {
		if policy, ok := byCode[capability.Code]; ok {
			out = append(out, policy)
		}
	}
	if len(out) != len(policies) {
		return nil, errors.New("包含未知的平台能力")
	}
	return out, nil
}

// EnabledCapabilities returns only public descriptions, without administrator guidance.
func EnabledCapabilities(policies []CapabilityPolicy) []Capability {
	if policies == nil {
		return Capabilities()
	}
	out := make([]Capability, 0, len(policies))
	for _, capability := range capabilities {
		if slices.ContainsFunc(policies, func(policy CapabilityPolicy) bool { return capability.Code == policy.Code && policy.Enabled }) {
			out = append(out, capability)
		}
	}
	return out
}
