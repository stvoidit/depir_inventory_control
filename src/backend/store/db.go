package store

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DB - ...
type DB struct {
	pool        *pgxpool.Pool
	departments []uint64
}

// NewDB - ...
func NewDB(host, port, login, password, dbname string, departments []uint64) (*DB, error) {
	url := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable application_name=%s",
		host, port, login, password, dbname, login)
	poolConfig, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	poolConfig.MinConns = 0
	poolConfig.MaxConns = int32(runtime.NumCPU())
	poolConfig.MaxConnLifetime = time.Minute * 10
	poolConfig.MaxConnIdleTime = time.Minute * 5
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, err
	}
	return &DB{pool: pool, departments: departments}, nil
}

// Close - закрытие соединений
func (db *DB) Close() { db.pool.Close() }

func (db *DB) GetPool() *pgxpool.Pool {
	return db.pool
}
