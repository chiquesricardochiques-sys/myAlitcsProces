package database

import (
	"context"
	"database/sql"
	"net"
	"time"

	"github.com/go-sql-driver/mysql"

	"gestor-api/internal/config"
)

func Open(cfg config.Config) (*sql.DB, error) {
	dsn := cfg.DBDSN

	if dsn == "" {
		c := mysql.NewConfig()
		c.User = cfg.DBUser
		c.Passwd = cfg.DBPass
		c.Net = "tcp"
		c.Addr = net.JoinHostPort(cfg.DBHost, cfg.DBPort)
		c.DBName = cfg.DBName
		c.ParseTime = true
		c.Loc = time.Local
		// RowsAffected passa a contar linhas "encontradas", não só alteradas.
		c.ClientFoundRows = true
		c.AllowNativePasswords = true
		c.Params = map[string]string{"charset": "utf8mb4"}

		if cfg.DBTLS != "" {
			c.TLSConfig = cfg.DBTLS
		}

		dsn = c.FormatDSN()
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	// Pool: evita abrir conexão nova a cada chamada (grande ganho com banco na nuvem).
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
