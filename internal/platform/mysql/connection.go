package mysql

import (
	"context"
	"database/sql"
	"net"
	"slogger/internal/config"
	"slogger/internal/platform/mysql/gen/table"
	"slogger/pkg/foundation/errs"
	"sync"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
)

func init() {
	// Keep queries bound to the database from DSN instead of the schema name used during code generation.
	table.UseSchema("")
}

const (
	dialTimeout     = 5 * time.Second
	ioTimeout       = 10 * time.Second
	connMaxLifetime = 5 * time.Minute
	connMaxIdleTime = 2 * time.Minute
)

var instance *Connection
var once sync.Once

type Connection struct {
	host           string
	port           string
	database       string
	username       string
	password       string
	maxConnections int

	db    *sql.DB
	mutex sync.RWMutex
}

func Get() *Connection {
	once.Do(func() {
		conf := config.Get().Mysql()

		instance = New(
			conf.Host(),
			conf.Port(),
			conf.Database(),
			conf.Username(),
			conf.Password(),
			conf.MaxConnections(),
		)
	})

	return instance
}

func New(
	host string,
	port string,
	database string,
	username string,
	password string,
	maxOpenConns int,
) *Connection {
	return &Connection{
		host:           host,
		port:           port,
		database:       database,
		username:       username,
		password:       password,
		maxConnections: maxOpenConns,
	}
}

func (c *Connection) dsn() string {
	cfg := mysqldriver.NewConfig()
	cfg.User = c.username
	cfg.Passwd = c.password
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(c.host, c.port)
	cfg.DBName = c.database
	cfg.Timeout = dialTimeout
	cfg.ReadTimeout = ioTimeout
	cfg.WriteTimeout = ioTimeout
	cfg.ParseTime = true

	return cfg.FormatDSN()
}

func (c *Connection) DB(ctx context.Context) (*sql.DB, error) {
	c.mutex.RLock()
	db := c.db
	c.mutex.RUnlock()

	if db != nil {
		return db, nil
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.db != nil {
		return c.db, nil
	}

	db, err := sql.Open("mysql", c.dsn())

	if err != nil {
		return nil, errs.Err(err)
	}

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()

		return nil, errs.Err(err)
	}

	if c.maxConnections > 0 {
		db.SetMaxOpenConns(c.maxConnections)
		db.SetMaxIdleConns(min(c.maxConnections, 4))
	}

	db.SetConnMaxLifetime(connMaxLifetime)
	db.SetConnMaxIdleTime(connMaxIdleTime)

	c.db = db

	return c.db, nil
}

func (c *Connection) WithTx(ctx context.Context, fn func(ctx context.Context, tx *sql.Tx) error) error {
	db, err := c.DB(ctx)

	if err != nil {
		return err
	}

	tx, err := db.BeginTx(ctx, nil)

	if err != nil {
		return errs.Err(err)
	}

	committed := false

	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	if err := fn(ctx, tx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return errs.Err(err)
	}

	committed = true

	return nil
}

func (c *Connection) Close() error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.db != nil {
		err := c.db.Close()
		c.db = nil

		if err != nil {
			return errs.Err(err)
		}
	}

	return nil
}
