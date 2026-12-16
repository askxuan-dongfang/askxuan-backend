package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/askxuan/ai-service/internal/logic"
	"github.com/askxuan/ai-service/internal/model"
	"github.com/askxuan/ai-service/internal/svc"
	"github.com/askxuan/common"
)

func gardenReplyHandler(s *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		user, err := resolveUserID(r, "")
		if err != nil {
			common.JsonError(w, err)
			return
		}
		var req logic.GardenRequest
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&req) != nil || decoder.Decode(new(any)) != io.EOF || !req.Valid() {
			common.JsonError(w, common.ErrParam)
			return
		}
		answer, err := logic.GardenReply(r.Context(), s, user, req)
		if err != nil {
			if model.QuotaRejection(err) {
				common.JsonError(w, common.NewBizError(42901, "暂时无法使用问玄免费次数"))
				return
			}
			common.JsonError(w, common.NewBizError(50301, "园区回应暂不可用"))
			return
		}
		common.Ok(w, map[string]string{"text": answer})
	}
}
