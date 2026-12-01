package logic

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/askxuan/diy-service/internal/model"
	"github.com/askxuan/diy-service/internal/svc"
	"github.com/askxuan/diy-service/internal/types"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func TestCheckoutRetriesWithLastBead(t *testing.T) {
	port := os.Getenv("CAPACITY_MYSQL_PORT")
	if port == "" {
		t.Skip("requires the disposable capacity compose database")
	}
	db := sqlx.NewMysql("diy_user:capacity-local-only@tcp(127.0.0.1:" + port + ")/askxuan_diy?parseTime=true")
	ctx := context.Background()
	var marker string
	if e := db.QueryRowCtx(ctx, &marker, "SELECT name FROM material WHERE id=800001"); e != nil || marker != "Capacity bead" {
		t.Fatal("disposable capacity fixture missing", e)
	}
	s := &svc.ServiceContext{DB: db, DiyOrderModel: model.NewDiyOrderModel(db), DiyOrderItemModel: model.NewDiyOrderItemModel(db)}
	user := fmt.Sprint(time.Now().UnixNano())
	name := "Retry fixture " + user
	material, e := db.ExecCtx(ctx, "INSERT INTO material(name,spec,unit_price,stock,status) VALUES(?,'10mm',2,1,'on_shelf')", name)
	if e != nil {
		t.Fatal(e)
	}
	mid, _ := material.LastInsertId()
	design, e := db.ExecCtx(ctx, "INSERT INTO diy_design(design_no,user_id,name,design_data,total_price,status) VALUES(?,?,'Retry',?,2,'private')", "DR"+user, user, fmt.Sprintf(`[{"materialId":%d,"spec":"10mm","quantity":1,"unitPrice":2}]`, mid))
	if e != nil {
		t.Fatal(e)
	}
	did, _ := design.LastInsertId()
	req := types.DiyOrderCreateReq{RequestId: "retry-last-bead", UserId: user, DesignId: did, AddressId: 1, Items: []types.DiyOrderItem{{MaterialId: mid, MaterialName: name, Spec: "10mm", Quantity: 1, UnitPrice: 2}}}
	type outcome struct {
		id  int64
		err error
	}
	results := make(chan outcome, 16)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			copy := req
			r, e := NewDiyOrderCreateLogic(ctx, s).Create(&copy)
			var id int64
			if r != nil {
				id = r.Id
			}
			results <- outcome{id, e}
		}()
	}
	wg.Wait()
	close(results)
	var accepted int64
	for r := range results {
		if r.err != nil || r.id == 0 || (accepted != 0 && r.id != accepted) {
			t.Fatal("retry did not return original order", r)
		}
		accepted = r.id
	}
	var stock, count int
	if e = db.QueryRowCtx(ctx, &count, "SELECT COUNT(*) FROM diy_order WHERE user_id=?", user); e != nil || count != 1 {
		t.Fatal("orders", count, e)
	}
	if e = db.QueryRowCtx(ctx, &stock, "SELECT stock FROM material WHERE id=?", mid); e != nil || stock != 0 {
		t.Fatal("remaining stock", stock, e)
	}
	changed := req
	changed.AddressId++
	if _, e = NewDiyOrderCreateLogic(ctx, s).Create(&changed); e == nil {
		t.Fatal("accepted different request under same key")
	}
	req.RequestId = "second-intent"
	if _, e = NewDiyOrderCreateLogic(ctx, s).Create(&req); e == nil {
		t.Fatal("oversold last unit")
	}
	if _, e = db.ExecCtx(ctx, "UPDATE material SET stock=1 WHERE id=?", mid); e != nil {
		t.Fatal(e)
	}
	r, e := NewDiyOrderCreateLogic(ctx, s).Create(&req)
	if e != nil || r.Id == accepted {
		t.Fatal("failed request could not be retried after restock", e)
	}
}
