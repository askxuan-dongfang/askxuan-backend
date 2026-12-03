package agentops

import (
	"context"
	"encoding/json"
	"errors"
	"sync"

	"github.com/askxuan/ai-service/internal/askagent"
	"github.com/askxuan/ai-service/internal/knowledge"
)

func (m *Manager) bindReferences(in *askagent.Input, c Config, actor string, trace *DebugKnowledge) {
	if m.References == nil || actor == "" {
		return
	}
	in.KnowledgeEnabled = c.KnowledgeEnabled
	in.MemoryEnabled = c.MemoryEnabled
	var mu sync.Mutex
	numbers := map[string]int{}
	in.References = func(ctx context.Context, name, query string) (string, error) {
		kind, owner := "knowledge", "platform"
		if name == "recall_memory" && in.MemoryEnabled {
			kind, owner = "memory", "admin:"+actor
		} else if name != "search_knowledge" || !in.KnowledgeEnabled {
			return "", errors.New("reference disabled")
		}
		var out knowledge.Result
		var e error
		if kind == "knowledge" {
			if query == "" {
				query = in.Question
			}
			out, e = m.References.SearchKnowledge(knowledge.WithRetrieval(ctx, c.Retrieval), query, c.KnowledgeBaseIDs)
		} else {
			out, e = m.References.Search(ctx, kind, owner, in.Question)
		}
		if kind == "knowledge" {
			mu.Lock()
			if e == nil {
				out.NumberHits(numbers)
			}
			if trace != nil {
				search := DebugKnowledgeSearch{Mode: out.Mode, RerankStatus: out.RerankStatus, GraphStatus: out.GraphStatus, Failed: e != nil}
				if e == nil {
					search.HitCount = len(out.Hits)
					for _, hit := range out.Hits {
						if hit.Citation > len(trace.Citations) {
							trace.Citations = append(trace.Citations, DebugCitation{Citation: hit.Citation, Title: hit.Title, Source: hit.Source, Locator: hit.Locator})
						}
					}
				}
				trace.Searches = append(trace.Searches, search)
			}
			mu.Unlock()
		}
		if e != nil {
			return "", e
		}
		b, e := json.Marshal(out)
		return string(b), e
	}
}
