package model

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Store wraps the GORM database connection and holds the configuration
type Store struct {
	db     *gorm.DB
	Config *Config
}

// NewStoreFromDB creates a Store from an existing GORM database connection.
// Useful for testing with in-memory databases.
func NewStoreFromDB(db *gorm.DB, cfg *Config) *Store {
	return &Store{db: db, Config: cfg}
}

// Config holds the application configuration, it is read from config.toml
type Config struct {
	Basedir                  string
	CookieSecret             string
	MailAPIKey               string
	MailSecret               string
	Mode                     string
	UseInvitationCodes       bool
	Port                     int
	PublishingServerAddress  string
	PublishingServerUsername string
	PublishingServerVersion  string // speedata Publisher version, empty: DefaultSpeedataVersion
	RegistrationAllowed      bool
	Servers                  map[string]server
	SP                       string
	XMLDir                   string
}

// DefaultSpeedataVersion is the speedata Publisher version requested from the
// publishing server unless Config.PublishingServerVersion overrides it.
const DefaultSpeedataVersion = "5.8.0"

// speedataVersion returns the speedata Publisher version to request from the
// publishing server.
func (c *Config) speedataVersion() string {
	if v := strings.TrimSpace(c.PublishingServerVersion); v != "" {
		return v
	}
	return DefaultSpeedataVersion
}

// MinCookieSecretLen is the minimum length of Config.CookieSecret. The secret
// is the HMAC key for the session cookies; gorilla/securecookie recommends
// 32 or 64 bytes.
const MinCookieSecretLen = 32

// CheckCookieSecret reports an error if the cookie secret is too weak to
// protect the session cookies against forgery.
func (c *Config) CheckCookieSecret() error {
	if n := len(c.CookieSecret); n < MinCookieSecretLen {
		return fmt.Errorf("cookiesecret is %d bytes long, need at least %d (e.g. openssl rand -base64 48)", n, MinCookieSecretLen)
	}
	return nil
}

type server struct {
	Database   string
	DBName     string
	DBUser     string
	DBPassword string
	DBHost     string
	DBLogger   string
}

// ParentType defines the type of parent entity for certain records (notes, contacts)
type ParentType string

const (
	// ParentTypeCompany is a customer.
	ParentTypeCompany ParentType = "company"
	// ParentTypePerson is a contact person.
	ParentTypePerson ParentType = "person"
)

func (p ParentType) String() string { return string(p) }

// IsValid checks if the ParentType is valid (= either company or person)
func (p ParentType) IsValid() bool {
	switch p {
	case ParentTypeCompany, ParentTypePerson:
		return true
	default:
		return false
	}
}

// shared helper for GORM logger
func gormLoggerFor(cfg *Config, svr server) *gorm.Config {
	gormConfig := &gorm.Config{}
	switch svr.DBLogger {
	case "info":
		gormConfig.Logger = logger.Default.LogMode(logger.Info)
	case "silent":
		gormConfig.Logger = logger.Default.LogMode(logger.Silent)
	default:
		if cfg.Mode == "development" {
			gormConfig.Logger = logger.Default.LogMode(logger.Info)
		} else {
			gormConfig.Logger = logger.Default.LogMode(logger.Silent)
		}
	}
	return gormConfig
}
