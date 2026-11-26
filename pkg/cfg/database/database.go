package database

import (
	"context"
	"database/sql"
	"log/slog"
	"os"
	"time"

	"github.com/librehygieia/gopkg/pkg/cfg"
	"github.com/scholar7r/sugar/buildinfo"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

var std *bun.DB

func Init() {
	appname := buildinfo.AppName()
	dsn, ok := cfg.Default().Get("database", "application/"+appname)
	if !ok {
		slog.Error(
			"key not found",
			slog.String("key", "application/"+appname+"/database"),
		)
		os.Exit(1)
	}

	v, ok := dsn.(string)
	if !ok {
		slog.Error("invalid database configuration")
		os.Exit(1)
	}

	sqldb := sql.OpenDB(pgdriver.NewConnector(
		pgdriver.WithDSN(v),
	))
	db := bun.NewDB(sqldb, pgdialect.New())

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	if err := sqldb.PingContext(ctx); err != nil {
		slog.Error(
			"failed to connect database",
			slog.Any("error", err),
		)
		_ = sqldb.Close()
		os.Exit(1)
	}

	std = db
}

func Default() *bun.DB { return std }
