package migrate

import (
	"bytes"
	"context"
	_ "embed"
	"log/slog"
	"text/template"

	"github.com/ClickHouse/ch-go"
	"github.com/ClickHouse/ch-go/chpool"
)

//go:embed schema.tmpl
var clickhouseSchemaTemplate string

func Schema(ctx context.Context, tableName string, pool *chpool.Pool) error {
	var err error
	slog.Debug("migrating ClickHouse schema")

	schemaTmpl := template.New("clickhouse_schema")
	if schemaTmpl, err = schemaTmpl.Parse(clickhouseSchemaTemplate); err != nil {
		slog.Error("failed to parse ClickHouse schema template", "error", err)

		return err
	}

	currentSchema := new(bytes.Buffer)
	if err = schemaTmpl.Execute(currentSchema, map[string]string{
		"tableName": tableName,
	}); err != nil {
		slog.Error("failed to execute ClickHouse schema template", "error", err)

		return err
	}

	if err = pool.Do(ctx, ch.Query{
		Body: currentSchema.String(),
	}); err != nil {
		slog.Error("failed to execute ClickHouse schema migration", "error", err)

		return err
	}

	slog.Debug("ClickHouse schema migrated successfully")

	return nil
}
