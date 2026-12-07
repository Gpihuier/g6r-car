package gormx

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	driver "github.com/go-sql-driver/mysql"
)

func TestTraceFiltersQueryValues(t *testing.T) {
	var output bytes.Buffer
	log := NewLogger(slog.New(slog.NewJSONHandler(&output, nil)), time.Second)
	query := func() (string, int64) { return "INSERT INTO users VALUES ('private-value')", 0 }

	log.Trace(context.Background(), time.Now(), query, nil)
	if output.Len() != 0 {
		t.Fatal("fast successful queries should be quiet")
	}
	log.Trace(context.Background(), time.Now().Add(-2*time.Second), query, nil)
	log.Trace(context.Background(), time.Now(), query, &driver.MySQLError{Number: 1062, Message: "duplicate private-value"})
	got := output.String()
	for _, want := range []string{`"operation":"INSERT"`, `"mysql_errno":1062`, `"level":"WARN"`, `"level":"ERROR"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "private-value") {
		t.Fatal("trace exposed a query value")
	}
}
