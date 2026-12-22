package mysql

import (
	"context"
	"net"
	"slogger/internal/config"
	"slogger/pkg/foundation/errs"
	"sync"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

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

	db    *sqlx.DB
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

	return cfg.FormatDSN()
}

func (c *Connection) DB(ctx context.Context) (*sqlx.DB, error) {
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

	db, err := sqlx.ConnectContext(ctx, "mysql", c.dsn())

	if err != nil {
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
