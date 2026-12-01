package store

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"sync"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestPurchaseGoodConcurrent(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}

	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("parse DATABASE_URL: %v", err)
	}

	u.Path = "/goodsapi_test"

	db, err := sql.Open("pgx", u.String())
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	ctx := context.Background()

	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}

	_, err = db.ExecContext(ctx, "TRUNCATE good,shop RESTART IDENTITY CASCADE")
	if err != nil {
		t.Fatalf("truncate tables: %v", err)
	}
	var goodID int
	err = db.QueryRowContext(ctx, "INSERT INTO good (name,price) values ($1,$2) RETURNING id", "Test Good", 100).Scan(&goodID)
	if err != nil {
		t.Fatalf("create good: %v", err)
	}
	var shopID int
	err = db.QueryRowContext(ctx, "INSERT INTO shop (name) values ($1) RETURNING id", "Test Shop").Scan(&shopID)
	if err != nil {
		t.Fatalf("create shop: %v", err)
	}
	_, err = db.ExecContext(ctx, "insert into good_shop (id_good,id_shop,count) values ($1,$2,$3)", goodID, shopID, 1)
	if err != nil {
		t.Fatalf("create stock %v", err)
	}
	pgStore := NewPgStore(db)
	var wg sync.WaitGroup

	wg.Add(10)

	succesCount := 0
	stockErrorCount := 0

	var mu sync.Mutex
	for i := 1; i <= 10; i++ {
		go func() {
			defer wg.Done()

			err := pgStore.PurchaseGood(ctx, shopID, goodID, 1)
			mu.Lock()
			defer mu.Unlock()

			if err == nil {
				succesCount++
			} else if errors.Is(err, ErrNotEnoughStock) {
				stockErrorCount++
			} else {
				t.Errorf("unexpected purchase error: %v", err)
			}
		}()
	}
	wg.Wait()
	var remaining int

	err = db.QueryRowContext(ctx, "select count from good_shop where id_good=$1 and id_shop=$2", goodID, shopID).Scan(&remaining)
	if err != nil {
		t.Fatalf("get remaining stock: %v", err)
	}
	if remaining != 0 {
		t.Errorf("expected stock 0, got %d", remaining)
	}
	if succesCount != 1 {
		t.Errorf("expected 1 successful purchase, got %d", succesCount)
	}

	if stockErrorCount != 9 {
		t.Errorf("expected 9 stock errors, got %d", stockErrorCount)
	}
}
