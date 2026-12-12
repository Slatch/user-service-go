// internal/db/db.go
package db

import (
	"context"
	"database/sql"
	"github.com/go-sql-driver/mysql"
	"net"
	"time"

	"slatch/user-service/internal/config"
)

func Connect(cfg *config.DbConfig) (*sql.DB, error) {
	c := mysql.NewConfig()
	c.User, c.Passwd = cfg.User, cfg.Password
	c.Net = "tcp"
	c.Addr = net.JoinHostPort(cfg.Host, cfg.Port)
	c.DBName = cfg.Name
	c.ParseTime = true
	dsn := c.FormatDSN()

	conn, err := sql.Open("mysql", dsn)

	if err != nil {
		return nil, err
	}

	conn.SetMaxOpenConns(10)
	conn.SetMaxIdleConns(10)
	conn.SetConnMaxLifetime(5 * time.Minute)
	conn.SetConnMaxIdleTime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err = conn.PingContext(ctx)

	if err != nil {
		conn.Close()
		return nil, err
	}

	return conn, nil
}
