// this package contains all cache operations

package db

import (
	"errors"
	"fmt"
	"github.com/sachinms27/go-dig-lookup-svc/pkg/config"
	pb "github.com/sachinms27/go-dig-lookup-svc/pkg/types"
	"github.com/sachinms27/go-dig/frontend-svc/pkg/types"
	"gorm.io/driver/postgres"
	_ "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"time"
)

const (
	PostgresHost     = "postgres.host"
	PostgresPort     = "postgres.port"
	PostgresUser     = "postgres.user"
	PostgresPassword = "postgres.password"
	PostgresSSLMode  = "postgres.ssl.mode"
	PostgresDbName   = "postgres.dbname"
)

// ClientInterface resembles a cache interface to interact with an underlying cache
type ClientInterface interface {
	Ping() error
	Connect(cfg config.Configuration) error
	StoreDnsQueryRequest(req *pb.DnsRequest) error
	GetDnsQueryHistory(lastQueryTimeStamp int64, pageSize int) *types.DnsQueryHistory
}

// Client is a custom cache client
type Client struct {
	Client *gorm.DB
}

// Ping allows the cache to be pinged.
func (c *Client) Ping() error {
	sqlDB, _ := c.Client.DB()
	return sqlDB.Ping()
}

// Connect establishes a connection to the cache and auto migrates the cache schema
func (c *Client) Connect(cfg config.Configuration) error {
	var err error

	dsn, err := constructPostgresDSN(cfg)
	if err != nil {
		return err
	}
	// includes ping
	c.Client, err = gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true,
	}))
	sqlDB, err := c.Client.DB()

	// SetMaxIdleConns sets the maximum number of connections in the idle connection pool.
	sqlDB.SetMaxIdleConns(10)

	// SetMaxOpenConns sets the maximum number of open connections to the database.
	sqlDB.SetMaxOpenConns(100)

	// SetConnMaxLifetime sets the maximum amount of time a connection may be reused.
	sqlDB.SetConnMaxLifetime(time.Hour)

	// End the program with an error if it could not connect to the cache
	if err != nil {
		return err
	}
	c.Client.Logger.LogMode(logger.Info)
	return c.autoMigrate()
}

// autoMigrate creates the default cache schema
func (c *Client) autoMigrate() error {
	return c.Client.AutoMigrate(&types.DnsQuery{})
}

func (c *Client) StoreDnsQueryRequest(req *pb.DnsRequest) error {
	id := IdGen(req.DomainName, req.Type.String())
	t := time.Now().UnixNano()
	q := types.DnsQuery{
		Id:         id,
		DomainName: req.DomainName,
		Type:       req.Type.String(),
		Timestamp:  t,
	}

	return c.Client.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"timestamp"}),
	}).Create(&q).Error
}

// GetDnsQueryHistory retrieves all DNS queries since lastQueryTimeStamp.
// lastQueryTimeStamp must be a nano-precision unix time
func (c *Client) GetDnsQueryHistory(lastQueryTimeStamp int64, pageSize int) *types.DnsQueryHistory {
	queryHistory := types.DnsQueryHistory{}
	c.Client.
		Order("timestamp desc").
		Limit(pageSize+1).
		Where("timestamp <= ?", lastQueryTimeStamp).
		Find(&queryHistory.Queries)

	if len(queryHistory.Queries) == pageSize+1 {
		queryHistory.NextLastQueryTimeStamp = &queryHistory.Queries[len(queryHistory.Queries)-1].Timestamp
		queryHistory.Queries = queryHistory.Queries[:pageSize]
	}
	return &queryHistory
}

func constructPostgresDSN(cfg config.Configuration) (string, error) {
	user, ok := cfg.Secret(PostgresUser)
	if !ok {
		return "", errors.New("postgres user name cannot be empty")
	}
	pwd, ok := cfg.Secret(PostgresPassword)
	if !ok {
		return "", errors.New("postgres password cannot be empty")
	}
	host, ok := cfg.Setting(PostgresHost, "")
	if !ok {
		return "", errors.New("postgres password cannot be empty")
	}
	dbName, ok := cfg.Setting(PostgresDbName, "")
	if !ok {
		return "", errors.New("postgres dbname cannot be empty")
	}
	port := config.GetSettingAsInt(cfg, PostgresPort, 5452)
	sslMode, _ := cfg.Setting(PostgresSSLMode, "disable")

	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s", host, user, pwd, dbName, port, sslMode), nil
}
