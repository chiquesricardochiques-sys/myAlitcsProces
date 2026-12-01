package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"projects-api/config"
)

func Connect(cfg config.Config) (*sql.DB, error) {
	// timeout: tempo para conectar | readTimeout/writeTimeout: tempo de cada leitura/escrita.
	// Assim uma conexão morta falha em poucos segundos em vez de ficar pendurada.
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&timeout=5s&readTimeout=8s&writeTimeout=8s",
		cfg.DBUser, cfg.DBPass, cfg.DBHost, cfg.DBPort, cfg.DBName)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	// Descarta conexões ociosas antes de o servidor derrubar por conta própria.
	db.SetConnMaxIdleTime(30 * time.Second)
	db.SetConnMaxLifetime(3 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}