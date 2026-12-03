package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/askxuan/ai-service/internal/knowledge"
	"github.com/askxuan/ai-service/internal/settings"
	"github.com/askxuan/ai-service/internal/svc"
	"github.com/askxuan/ai-service/internal/weknora"
	"github.com/askxuan/common"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func registerWeKnora(server *rest.Server, s *svc.ServiceContext) {
	server.AddRoute(rest.Route{Method: http.MethodPost, Path: weknora.DocumentCompletionPath, Handler: documentCompletionHandler(s)},
		rest.WithMaxBytes(weknora.MaxFileBytes))
	for _, v := range []struct{ method, path, action string }{{"GET", "", "models"}, {"POST", "", "model_create"}, {"PUT", "/:model", "model_update"}, {"DELETE", "/:model", "model_delete"}, {"POST", "/:model/test", "model_test"}} {
		server.AddRoute(rest.Route{Method: v.method, Path: "/api/v1/ai/admin/knowledge-models" + v.path, Handler: weknoraHandler(s, v.action)})
	}

	for _, v := range []struct{ method, path, action string }{
		{"GET", "", "list"}, {"POST", "", "create"}, {"PUT", "/:kb", "update"}, {"DELETE", "/:kb", "delete"},
		{"GET", "/:kb/documents", "documents"}, {"POST", "/:kb/documents", "manual"}, {"POST", "/:kb/upload", "upload"},
		{"GET", "/:kb/documents/:doc/chunks", "chunks"}, {"PUT", "/:kb/documents/:doc", "policy"}, {"DELETE", "/:kb/documents/:doc", "delete_doc"}, {"POST", "/:kb/documents/:doc/reparse", "reparse"},
		{"GET", "/:kb/documents/:doc/chunks/:chunk", "chunk"},
		{"POST", "/:kb/search", "search"}, {"GET", "/:kb/graph", "graph"}, {"PUT", "/:kb/graph", "graph_config"},
		{"POST", "/:kb/wiki/:kind", "wiki_write"}, {"PUT", "/:kb/wiki", "wiki_config"}, {"GET", "/:kb/wiki-models", "wiki_models"}, {"GET", "/:kb/wiki", "wiki_status"}, {"GET", "/:kb/wiki/:kind", "wiki_read"},
	} {
		server.AddRoute(rest.Route{Method: v.method, Path: "/api/v1/ai/admin/knowledge-bases" + v.path, Handler: weknoraHandler(s, v.action)}, rest.WithMaxBytes(weknora.MaxFileBytes+131072))
	}
}
func weknoraHandler(s *svc.ServiceContext, action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		actor, e := resolveUserID(r, "")
		n, _ := strconv.ParseInt(actor, 10, 64)
		super := false
		for _, role := range strings.Split(r.Header.Get("X-User-Roles"), ",") {
			if role == "platform_super" {
				super = true
			}
		}
		if e != nil || n <= 0 || r.Header.Get("X-User-Type") != "admin" || !super {
			common.JsonError(w, common.ErrRoleForbidden)
			return
		}
		if s.WeKnora == nil {
			common.JsonError(w, common.NewBizError(50301, "WeKnora 尚未配置"))
			return
		}
		finish := func(v any, e error) {
			if e == nil {
				common.Ok(w, v)
				return
			}
			if errors.Is(e, weknora.ErrInput) {
				common.JsonError(w, common.NewBizError(40001, e.Error()))
			} else if errors.Is(e, weknora.ErrConflict) || errors.Is(e, settings.ErrConflict) {
				common.JsonError(w, common.NewBizError(40901, e.Error()))
			} else {
				common.JsonError(w, common.NewBizError(50301, "知识操作失败，请检查引擎、索引及数据库状态"))
			}
		}
		var path struct {
			Model string `path:"model,optional"`
			Kind  string `path:"kind,optional"`
			KB    string `path:"kb,optional"`
			Doc   string `path:"doc,optional"`
			Chunk string `path:"chunk,optional"`
		}
		_ = httpx.ParsePath(r, &path)
		read := func(v any) bool {
			d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 250000))
			d.DisallowUnknownFields()
			var extra any
			if d.Decode(v) != nil || d.Decode(&extra) != io.EOF {
				common.JsonError(w, common.ErrParam)
				return false
			}
			return true
		}
		page := 1
		if p := r.URL.Query().Get("page"); p != "" {
			page, _ = strconv.Atoi(p)
		}
		ctx := r.Context()
		wk := s.WeKnora
		documentModel := func(selected string) (string, error) {
			if selected == "" {
				return selected, nil
			}
			var revision int64
			if s.Settings != nil {
				_, revision = s.Settings.ModelUses()
			}
			id, _, err := resolveDocumentModel(s, r, selected, actor, revision)
			return id, err
		}
		if (action == "model_update" || action == "model_delete") && s.Settings != nil && s.Settings.KnowledgeModelInUse(path.Model) {
			finish(nil, weknora.ErrConflict)
			return
		}
		switch action {
		case "models":
			v, e := wk.Models(ctx)
			finish(map[string]any{"list": v}, e)
		case "model_create", "model_update":
			var v weknora.ModelInput
			if !read(&v) {
				return
			}
			out, e := wk.SaveModel(ctx, path.Model, actor, v)
			finish(out, e)
		case "model_delete":
			finish(nil, wk.DeleteModel(ctx, path.Model, actor))
		case "model_test":
			v, e := wk.TestModel(ctx, path.Model)
			finish(v, e)
		case "graph":
			v, e := wk.EntityGraph(ctx, path.KB, r.URL.Query().Get("query"))
			finish(v, e)
		case "graph_config":
			var v weknora.GraphSettings
			if !read(&v) {
				return
			}
			if v.Enabled {
				v.Model, e = documentModel(v.Model)
				if e != nil {
					finish(nil, e)
					return
				}
			}
			finish(nil, wk.ConfigureGraph(ctx, path.KB, actor, v))

		case "wiki_config":
			var v weknora.WikiSettings
			if !read(&v) {
				return
			}
			if v.Enabled {
				v.Model, e = documentModel(v.Model)
				if e != nil {
					finish(nil, e)
					return
				}
			}
			finish(nil, wk.ConfigureWiki(ctx, path.KB, actor, v))
		case "wiki_models":
			v, e := wk.WikiModels(ctx, path.KB)
			finish(v, e)
		case "wiki_status":
			v, e := wk.WikiStatus(ctx, path.KB)
			finish(v, e)
		case "wiki_write":
			var in weknora.WikiEdit
			if !read(&in) {
				return
			}
			v, e := wk.WikiWrite(ctx, path.KB, path.Kind, actor, in)
			finish(v, e)
		case "wiki_read":
			v, e := wk.WikiRead(ctx, path.KB, path.Kind, r.URL.Query().Get("slug"), r.URL.Query().Get("query"), page)
			finish(v, e)
		case "list":
			v, e := wk.Bases(ctx)
			if e != nil {
				finish(nil, e)
				return
			}
			finish(map[string]any{"list": v, "engine": "WeKnora", "version": wk.Client.Version(ctx)}, nil)
		case "create":
			var v struct {
				Name        string `json:"name"`
				Description string `json:"description"`
				Embedding   string `json:"embeddingModel"`
				Summary     string `json:"summaryModel"`
			}
			if !read(&v) {
				return
			}
			v.Summary, e = documentModel(v.Summary)
			if e != nil {
				finish(nil, e)
				return
			}
			out, e := wk.CreateBaseModels(ctx, v.Name, v.Description, actor, v.Embedding, v.Summary)
			finish(out, e)
		case "update":
			var v weknora.Base
			if !read(&v) {
				return
			}
			v.ID = path.KB
			finish(nil, wk.UpdateBase(ctx, v, actor))
		case "delete":
			finish(nil, wk.DeleteBase(ctx, path.KB, actor))
		case "documents":
			v, e := wk.Documents(ctx, path.KB, page)
			finish(v, e)
		case "manual":
			var v struct {
				Title   string `json:"title"`
				Content string `json:"content"`
				Source  string `json:"source"`
			}
			if !read(&v) {
				return
			}
			out, e := wk.Manual(ctx, path.KB, v.Title, v.Content, v.Source, actor)
			finish(out, e)
		case "upload":
			r.Body = http.MaxBytesReader(w, r.Body, weknora.MaxFileBytes+131072)
			if r.ParseMultipartForm(1024*1024) != nil {
				common.JsonError(w, common.ErrParam)
				return
			}
			defer r.MultipartForm.RemoveAll()
			f, h, e := r.FormFile("file")
			if e != nil {
				common.JsonError(w, common.ErrParam)
				return
			}
			defer f.Close()
			v, e := wk.Upload(ctx, path.KB, h.Filename, r.FormValue("source"), actor, f)
			finish(v, e)
		case "chunks":
			v, e := wk.Chunks(ctx, path.KB, path.Doc, page)
			finish(v, e)
		case "chunk":
			v, e := wk.Chunk(ctx, path.KB, path.Doc, path.Chunk)
			finish(v, e)
		case "policy":
			var p weknora.Policy
			if !read(&p) {
				return
			}
			p.ID = path.Doc
			p.BaseID = path.KB
			finish(nil, wk.Policy(ctx, p, actor))
		case "delete_doc":
			finish(nil, wk.MutateDocument(ctx, path.KB, path.Doc, "delete", actor))
		case "reparse":
			finish(nil, wk.MutateDocument(ctx, path.KB, path.Doc, "reparse", actor))
		case "search":
			var v struct {
				Query     string                    `json:"query"`
				Retrieval knowledge.RetrievalPolicy `json:"retrieval"`
			}
			if !read(&v) {
				return
			}
			out, e := wk.Search(knowledge.WithRetrieval(ctx, v.Retrieval), v.Query, []string{path.KB})
			finish(out, e)
		}
	}
}
