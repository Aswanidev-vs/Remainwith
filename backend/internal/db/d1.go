package db

import (
	"database/sql"

	_ "github.com/syumai/workers-go/cloudflare/d1"
)

func OpenD1() (*sql.DB, error) {
	return sql.Open("d1", "DB")
}
