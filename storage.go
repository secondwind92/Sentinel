package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	_ "github.com/lib/pq"
	"os"
	"time"
)

var db *sql.DB

func openStorage() error {
	var err error
	db, err = sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err = db.PingContext(ctx); err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS sentinel_state (id integer PRIMARY KEY CHECK(id=1), payload jsonb NOT NULL, updated_at timestamptz NOT NULL DEFAULT now())`)
	if err != nil {
		return err
	}
	var b []byte
	err = tx.QueryRowContext(ctx, `SELECT payload FROM sentinel_state WHERE id=1`).Scan(&b)
	if errors.Is(err, sql.ErrNoRows) {
		b, err = os.ReadFile("data/monitors.json")
		if errors.Is(err, os.ErrNotExist) {
			b = []byte("{}")
			err = nil
		}
		if err != nil {
			return err
		}
		if err = json.Unmarshal(b, &monitors); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO sentinel_state(id,payload) VALUES(1,$1::jsonb)`, string(b))
		if err != nil {
			return err
		}
	} else if err != nil {
		return err
	} else if err = json.Unmarshal(b, &monitors); err != nil {
		return err
	}
	if monitors == nil {
		monitors = map[string]Monitor{}
	}
	return tx.Commit()
}
func save() error {
	b, err := json.Marshal(monitors)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err = db.ExecContext(ctx, `UPDATE sentinel_state SET payload=$1::jsonb, updated_at=now() WHERE id=1`, string(b))
	return err
}
