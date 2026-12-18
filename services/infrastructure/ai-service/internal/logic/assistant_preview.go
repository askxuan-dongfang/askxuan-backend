package logic

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"slices"
	"strings"

	"github.com/askxuan/ai-service/internal/agent"
	"github.com/askxuan/ai-service/internal/agentops"
	"github.com/askxuan/ai-service/internal/settings"
	"github.com/askxuan/ai-service/internal/svc"
)

// PreviewReport uses the same calculations and review as a report, with a
// transient stage callback. It does not create a customer report or order.
func PreviewReport(base *svc.ServiceContext) func(context.Context, agentops.Frozen, *settings.Snapshot, *agentops.DebugRun, string, map[string]any, string, func(string, string)) error {
	return func(ctx context.Context, f agentops.Frozen, snap *settings.Snapshot, d *agentops.DebugRun, question string, inputs map[string]any, picture string, event func(string, string)) error {
		pinned := *base
		pinned.Settings = nil
		pinned.Provider, pinned.Models, pinned.AIConfig = snap.Provider, snap.Models, snap.Config
		s := pinned.WithAssistant(f, d.LiveVersion)
		s.MemoryEnabled = false
		fail := func(msg string) error { d.Error = msg; return errors.New(msg) }
		list, err := ReportProducts(ctx, s)
		if err != nil {
			return fail("专题目录暂不可用")
		}
		index := slices.IndexFunc(list, func(p ReportProduct) bool { return p.Code == d.SkillCode })
		if index < 0 {
			return fail("所选专题不可用，请检查技能和专题开关")
		}
		product := list[index]
		if !product.Ready {
			return fail(product.ExecutionNote)
		}
		skill, err := s.SkillModel.FindByCode(ctx, d.SkillCode)
		if err != nil {
			return fail("请检查专题所需的技能")
		}
		schema := string(product.InputSchema)
		if schema == "" {
			schema = agent.GuidedInputSchema(skill.Code, skill.InputSchema)
		}
		question = personalQuestion(product.Title, question)
		if question == "" && overviewFocus[d.SkillCode] == "" {
			return fail("请填写试读问题")
		}
		raw, err := s.Guard.Validate(schema, question, inputs)
		if err != nil {
			return fail("请按专题表单补齐有效的合成资料")
		}
		if d.SkillCode == "face_palm" {
			prefix, encoded, ok := strings.Cut(picture, ",")
			if !ok || len(encoded) > 720000 || (prefix != "data:image/jpeg;base64" && prefix != "data:image/png;base64") {
				return fail("请选择一张测试用 JPG 或 PNG 图片")
			}
			data, e := base64.StdEncoding.DecodeString(encoded)
			if e != nil {
				return fail("测试图片无效")
			}
			info, kind, e := image.DecodeConfig(bytes.NewReader(data))
			if e != nil || info.Width < 1 || info.Height < 1 || info.Width > 4096 || info.Height > 4096 || prefix != "data:image/"+kind+";base64" {
				return fail("请使用尺寸不超过 4096 像素的有效测试图片")
			}
		}
		d.Sections = product.Chapters
		current := &Report{SkillCode: d.SkillCode, Title: product.Title, Question: question, InputsJSON: raw, ChaptersJSON: product.ChaptersJSON, Chapters: product.Chapters, UserID: "preview-" + d.Actor}
		progress := func(value string) error {
			label := map[string]string{"checking": "核对专题资料", "calculating": "计算盘面", "writing": "生成报告", "reviewing": "核对报告依据", "repairing": "修订报告", "analyzing": "分析专题资料", "verifying": "检查报告结构", "retrieving": "检索参考文献"}[value]
			if label == "" {
				label = "正在生成专题报告"
			}
			event(value, label)
			return ctx.Err()
		}
		body, doc, usage, err := executeReportWithProgress(ctx, s, current, progress, picture, "studio-"+d.ID)
		d.ModelAttempts, d.ToolAttempts = doc.ModelCalls, doc.ToolCalls
		if usage.Model != "" {
			d.Model = usage.Model
		}
		d.PromptTokens, d.CompletionTokens = &usage.PromptTokens, &usage.CompletionTokens
		if err != nil || !validReportBody(body) || s.Guard.ValidateOutput(body.Summary+body.Content) != nil {
			return fail("试读未完成，请核对资料、工具连接和实际报告模型，或检查审读结果")
		}
		for _, block := range doc.Blocks {
			if block.Title != "" {
				d.ChartTitles = append(d.ChartTitles, block.Title)
			}
		}
		d.Summary, d.Result = body.Summary, body.Content
		return nil
	}
}
