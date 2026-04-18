package database

import (
	"context"
	"fmt"
	"log"
	"ragpilot/pkg/config"
	"ragpilot/pkg/session"

	"github.com/jackc/pgx/v5/pgxpool"
)

func New(session *session.Session, config config.Database) *pgxpool.Pool {

	dbConn, err := dbOpen(config)
	if err != nil {
		session.LogError("DB Connection - ", err)
		err = nil
		if dbConn, err = dbOpen(config); err != nil {
			session.LogError("DB Connection Second Try - ", err)
			log.Fatal("Couldn't connect to postgreSql")
		}
	}
	session.LogInfo("PostgreSQL Connected")
	return dbConn
}

func dbOpen(config config.Database) (*pgxpool.Pool, error) {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		config.Username, config.Password, config.Host, config.Port, config.Schema, config.SslMode)

	pgxConf, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatal(err)
	}

	pgxConf.MaxConns = int32(config.MaxOpenConnections)
	pgxConf.MinConns = int32(config.MinIdleConnections)

	DbConn, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, err
	}

	return DbConn, err
}
