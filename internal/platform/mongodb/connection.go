package mongodb

import (
	"context"
	"net"
	"slogger/internal/config"
	"slogger/pkg/foundation/errs"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	connectTimeout         = 10 * time.Second
	serverSelectionTimeout = 10 * time.Second
)

var once sync.Once
var instance *Connection

type Connection struct {
	host         string
	port         string
	databaseName string
	username     string
	password     string

	client   *mongo.Client
	database *mongo.Database
	mutex    sync.RWMutex
}

func Get() *Connection {
	once.Do(func() {
		conf := config.Get().Mongodb()

		instance = New(
			conf.Host(),
			conf.Port(),
			conf.DatabaseTraces(),
			conf.Username(),
			conf.Password(),
		)
	})

	return instance
}

func New(
	host string,
	port string,
	databaseName string,
	username string,
	password string,
) *Connection {
	return &Connection{
		host:         host,
		port:         port,
		databaseName: databaseName,
		username:     username,
		password:     password,
	}
}

func (c *Connection) clientOptions() *options.ClientOptions {
	opts := options.Client().
		ApplyURI("mongodb://" + net.JoinHostPort(c.host, c.port)).
		SetConnectTimeout(connectTimeout).
		SetServerSelectionTimeout(serverSelectionTimeout)

	if c.username != "" || c.password != "" {
		opts.SetAuth(options.Credential{
			Username: c.username,
			Password: c.password,
		})
	}

	return opts
}

func (c *Connection) DB(ctx context.Context) (*mongo.Database, error) {
	c.mutex.RLock()
	database := c.database
	c.mutex.RUnlock()

	if database != nil {
		return database, nil
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.database != nil {
		return c.database, nil
	}

	client, err := mongo.Connect(ctx, c.clientOptions())

	if err != nil {
		return nil, errs.Err(err)
	}

	c.client = client
	c.database = client.Database(c.databaseName)

	return c.database, nil
}

func (c *Connection) Close(ctx context.Context) error {
	c.mutex.Lock()
	client := c.client
	c.client = nil
	c.database = nil
	c.mutex.Unlock()

	if client != nil {
		if err := client.Disconnect(ctx); err != nil {
			return errs.Err(err)
		}
	}

	return nil
}
