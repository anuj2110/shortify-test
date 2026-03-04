package db

import (
	"fmt"
	"shortify/internal/metrics"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/spf13/viper"
)

// DB is the database connection
var DB *sqlx.DB

type PostgresDBProvider struct {
	MasterDB     *sqlx.DB
	ReadReplica  *sqlx.DB
	queryTimeout time.Duration
}

func (p *PostgresDBProvider) GetMaster() *sqlx.DB {
	return p.MasterDB
}

func (p *PostgresDBProvider) GetReadReplica() *sqlx.DB {
	return p.ReadReplica
}

func (p *PostgresDBProvider) GetQueryTimeout() time.Duration {
	return p.queryTimeout
}

func NewDBProvider() (*PostgresDBProvider, error) {
	master, replica, qeryTimeout, err := Connect()
	if err != nil {
		return nil, err
	}

	return &PostgresDBProvider{
		MasterDB:     master,
		ReadReplica:  replica,
		queryTimeout: qeryTimeout,
	}, nil
}

// Connect establishes a connection to the database
func Connect() (master, replica *sqlx.DB, queryTimeout time.Duration, err error) {
	maxIdleConns := viper.GetInt("db.max_idle_connections")
	if maxIdleConns <= 0 {
		maxIdleConns = 10
	}

	maxOpenConns := viper.GetInt("db.max_open_connections")
	if maxOpenConns <= 0 {
		maxOpenConns = 20
	}

	if maxIdleConns > maxOpenConns {
		maxIdleConns = maxOpenConns
	}

	connMaxLifetime := viper.GetDuration("db.connection_max_lifetime")
	if connMaxLifetime <= 0 {
		connMaxLifetime = 2
	}

	host := viper.GetString("db.primary_host")
	port := viper.GetString("db.primary_port")
	user := viper.GetString("db.primary_user")
	password := viper.GetString("db.primary_password")
	dbname := viper.GetString("db.primary_db")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	master, err = sqlx.Connect("postgres", dsn)
	if err != nil {
		metrics.ObserveDBQueryError("connect_master", err)
		return nil, nil, 0, fmt.Errorf("failed to connect to database: %w", err)
	}
	configurePool(master, maxIdleConns, maxOpenConns, connMaxLifetime)

	rhost := viper.GetString("db.replica_host")
	rport := viper.GetString("db.replica_port")
	ruser := viper.GetString("db.replica_user")
	rpassword := viper.GetString("db.replica_password")
	rdbname := viper.GetString("db.replica_db")

	dsn = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		rhost, rport, ruser, rpassword, rdbname)

	replica, err = sqlx.Connect("postgres", dsn)
	if err != nil {
		metrics.ObserveDBQueryError("connect_replica", err)
		return nil, nil, 0, fmt.Errorf("failed to connect to database: %w", err)
	}
	configurePool(replica, maxIdleConns, maxOpenConns, connMaxLifetime)

	queryTimeout = viper.GetDuration("db.query_timeout_ms") * time.Millisecond
	return master, replica, queryTimeout, nil
}

func configurePool(db *sqlx.DB, maxIdleConns, maxOpenConns int, connMaxLifetime time.Duration) {
	db.SetMaxIdleConns(maxIdleConns)
	db.SetMaxOpenConns(maxOpenConns)
	db.SetConnMaxLifetime(connMaxLifetime * time.Hour)
}
