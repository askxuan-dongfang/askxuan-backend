package logic

import (
	"context"
	"database/sql"
	"os"
	"reflect"
	"testing"

	"github.com/askxuan/product-service/internal/model"
	"github.com/askxuan/product-service/internal/svc"
	"github.com/askxuan/product-service/internal/types"
	"github.com/go-sql-driver/mysql"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func TestCategoryTreeKeepsOrderedSiblingsAndGrandchildren(t *testing.T) {
	// ListAll orders by sort, id across all levels. A child can precede its parent.
	rows := []*model.ProductCategory{
		{Id: 9, ParentId: 4, Name: "最早的孙类", Level: 3, Sort: 0},
		{Id: 2, Name: "另一个根", Level: 1, Sort: 1},
		{Id: 4, ParentId: 1, Name: "第一子类", Level: 2, Sort: 1},
		{Id: 1, Name: "主类", Level: 1, Sort: 2},
		{Id: 6, ParentId: 4, Name: "较晚的孙类", Level: 3, Sort: 3},
		{Id: 8, ParentId: 1, Name: "第二子类", Level: 2, Sort: 4},
	}
	want := []types.ProductCategory{
		{Id: 2, Name: "另一个根", Level: 1, Sort: 1},
		{Id: 1, Name: "主类", Level: 1, Sort: 2, Children: []types.ProductCategory{
			{Id: 4, ParentId: 1, Name: "第一子类", Level: 2, Sort: 1, Children: []types.ProductCategory{
				{Id: 9, ParentId: 4, Name: "最早的孙类", Level: 3, Sort: 0},
				{Id: 6, ParentId: 4, Name: "较晚的孙类", Level: 3, Sort: 3},
			}},
			{Id: 8, ParentId: 1, Name: "第二子类", Level: 2, Sort: 4},
		}},
	}
	if got := buildCategoryTree(rows); !reflect.DeepEqual(got, want) {
		t.Fatalf("tree mismatch\ngot  %#v\nwant %#v", got, want)
	}
}

// Set the DSN to an empty, disposable askxuan_category_test database.
func TestCustomerCatalogCategoryScopeMySQL(t *testing.T) {
	dsn := os.Getenv("ASKXUAN_CATEGORY_TEST_DSN")
	if dsn == "" {
		t.Skip("ASKXUAN_CATEGORY_TEST_DSN is not set")
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil || cfg.DBName != "askxuan_category_test" {
		t.Fatal("expected a dedicated askxuan_category_test fixture database")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	exec := func(query string) {
		t.Helper()
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	exec(`CREATE TABLE product_category (id BIGINT PRIMARY KEY, parent_id BIGINT NOT NULL)`)
	t.Cleanup(func() { exec("DROP TABLE product_category") })
	exec(`CREATE TABLE product (
		id BIGINT PRIMARY KEY, product_no VARCHAR(32) DEFAULT '', category_id BIGINT, name VARCHAR(32), status VARCHAR(16),
		price DECIMAL(8,2), stock INT, tags VARCHAR(64), description VARCHAR(32) DEFAULT '', main_image VARCHAR(32) DEFAULT '',
		market_price DECIMAL(8,2) DEFAULT 0, freight_template_id BIGINT DEFAULT 0, is_experience BOOLEAN DEFAULT FALSE,
		source_name VARCHAR(32) DEFAULT '', source_url VARCHAR(32) DEFAULT '', source_note VARCHAR(32) DEFAULT '',
		create_time VARCHAR(32) DEFAULT '', update_time VARCHAR(32) DEFAULT '')`)
	t.Cleanup(func() { exec("DROP TABLE product") })
	exec(`INSERT INTO product_category VALUES (10,0),(11,10),(12,11),(13,10),(20,0)`)
	exec(`INSERT INTO product (id,category_id,name,status,price,stock,tags) VALUES
		(101,10,'香器','on_shelf',30,5,'送礼'), (102,11,'沉香','on_shelf',15,5,'静心，送礼'),
		(103,12,'香珠','on_shelf',9,1,'送礼'), (104,13,'香盒','on_shelf',40,3,'送礼'),
		(105,20,'香炉','on_shelf',1,2,'送礼'), (106,12,'香托','off_shelf',2,1,'送礼'),
		(107,12,'香包','on_shelf',3,0,'送礼'), (108,11,'香盘','on_shelf',4,5,'静心'),
		(109,13,'手串','on_shelf',5,6,'送礼')`)
	ctx := context.Background()
	service := &svc.ServiceContext{ProductModel: model.NewProductModel(sqlx.NewSqlConnFromDB(db))}
	catalog := NewCustomerProductListLogic(ctx, service)
	for _, tc := range []struct {
		name      string
		category  int64
		page      int
		wantTotal int64
		wantIDs   []int64
	}{
		{"parent, first page", 10, 1, 4, []int64{103, 102}},
		{"parent, second page", 10, 2, 4, []int64{101, 104}},
		{"intermediate category", 11, 1, 2, []int64{103, 102}},
		{"leaf", 12, 1, 1, []int64{103}},
		{"unknown category", 99, 1, 0, []int64{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := catalog.List(&types.CustomerProductListReq{CategoryId: tc.category, Page: tc.page, Size: 2, Keyword: "香", Sort: "price_asc", InStock: true, Tag: "送 礼"})
			if err != nil {
				t.Fatal(err)
			}
			ids := make([]int64, 0, len(got.List))
			for _, product := range got.List {
				ids = append(ids, product.Id)
			}
			if got.Total != tc.wantTotal || !reflect.DeepEqual(ids, tc.wantIDs) {
				t.Fatalf("got total %d, IDs %v; want %d, %v", got.Total, ids, tc.wantTotal, tc.wantIDs)
			}
		})
	}
	admin, err := NewAdminProductListLogic(ctx, service).List(&types.AdminProductListReq{CategoryId: 10, Status: "on_shelf", Page: 1, Size: 20})
	if err != nil {
		t.Fatal(err)
	}
	if admin.Total != 1 || len(admin.List) != 1 || admin.List[0].Id != 101 {
		t.Fatalf("admin category must stay exact: %#v", admin)
	}
}
