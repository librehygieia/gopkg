package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/librehygieia/gopkg/pkg/cfg"
	"github.com/scholar7r/sugar/buildinfo"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

var std *bun.DB

func Init() error {
	appName := buildinfo.AppName()
	key := fmt.Sprintf("application/%s", appName)
	dsn, ok := cfg.Default().Get("database", key)
	if !ok {
		return fmt.Errorf("key [%q] not found", "application/"+key)
	}

	v, ok := dsn.(string)
	if !ok {
		return fmt.Errorf("key [%q] contains invalid value", "application/"+key)
	}

	sqldb := sql.OpenDB(pgdriver.NewConnector(
		pgdriver.WithDSN(v),
	))
	db := bun.NewDB(sqldb, pgdialect.New())

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	if err := sqldb.PingContext(ctx); err != nil {
		_ = sqldb.Close()
		return err
	}

	std = db

	return nil
}

func Default() *bun.DB { return std }
