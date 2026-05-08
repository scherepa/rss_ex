package main

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	// lets add .env
	"os"
	// This is the driver we just "got"
	//In Go, _ means “import for side effects only”
	_ "github.com/go-sql-driver/mysql"
)

type DBConnConfig struct {
	user     string
	password string
	host     string
	port     string
	dbname   string
	driver   string
	sslMode  string // SSL mode for the database connection.
	timeZone string // Time zone for the database.
}

// feel the argent need of DB Manager
// and separating private and public
// Manager should be available
// but configurations should be available only to DB Manager
// It will have all the methods and map of connections as private property

type dbManager interface {
	get(name string) (*sql.DB, error)
	ping(name string)
}

type DBManager struct {
	dbRegistry   map[string]*sql.DB
	dbConnConfig map[string]DBConnConfig
}

type Connection interface {
	LoadDsn(name string) (string, error)
	Connect(dsn string) (*sql.DB, error)
}

func (conn MySQLConnection) Connect(dsn string) (*sql.DB, error) {
	return sql.Open("mysql", dsn)
}

func (conn PostgresConnection) Connect(dsn string) (*sql.DB, error) {
	return sql.Open("postgres", dsn)
}

// Global registry for database connections
// var DBRegistry = make(map[string]*sql.DB)
// var DBConnConfigs = make(map[string]DBConnConfig)
var ConnectionNames = []string{
	"maria",
}
var manager = DBManager{
	dbRegistry:   make(map[string]*sql.DB),
	dbConnConfig: make(map[string]DBConnConfig),
}

func loadConnectionConfig(name string) {
	keyUp := strings.ToUpper(name)
	mode := os.Getenv(keyUp + "_DB_MODE")
	tz := os.Getenv(keyUp + "_DB_TIMEZONE")
	if tz == "" {
		tz = "UTC"
	}
	conf := DBConnConfig{
		user:     os.Getenv(keyUp + "_USER"),
		password: os.Getenv(keyUp + "_PASSWORD"),
		host:     os.Getenv(keyUp + "_HOST"),
		port:     os.Getenv(keyUp + "_PORT"),
		dbname:   os.Getenv(keyUp + "_DATABASE"),
		driver:   os.Getenv(keyUp + "_DRIVER"),
		sslMode:  mode,
		timeZone: tz,
	}
	//DBConnConfigs[name] = conf
	manager.dbConnConfig[name] = conf
}

// MySQLConnection implements DatabaseConnection for MySQL.
type MySQLConnection struct {
	Config *DBConnConfig
}

// factory GO way
func (conn MySQLConnection) LoadDsn(name string) (string, error) {
	//conf := DBConnConfigs[name]
	conf := manager.dbConnConfig[name]
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&loc=%s",
		conf.user,
		conf.password,
		conf.host,
		conf.port,
		conf.dbname,
		conf.timeZone,
	), nil
}

// PostgresConnection implements DatabaseConnection for PostgreSQL.
type PostgresConnection struct {
	Config *DBConnConfig
}

// Connect connects to a PostgreSQL database and returns a GORM DB instance.
func (p PostgresConnection) LoadDsn(name string) (string, error) {
	//conf := DBConnConfigs[name]
	conf := manager.dbConnConfig[name]
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		conf.host,
		conf.user,
		conf.password,
		conf.dbname,
		conf.port,
		conf.sslMode,
		conf.timeZone,
	), nil
}

// InitConnection sets up a connection and stores it in the map
func InitConnection(name string) (*sql.DB, error) {
	loadConnectionConfig(name)
	//conf, ok := DBConnConfigs[name]
	conf, ok := manager.dbConnConfig[name]
	if !ok {
		return nil, fmt.Errorf("No config defined for db connecton %s", name)
	}
	log.Printf("configurations for '%+v' loaded\n", conf.driver)
	var dbConn Connection
	switch conf.driver {
	case "mysql":
		dbConn = &MySQLConnection{Config: &conf}
	case "postgres":
		dbConn = &PostgresConnection{Config: &conf}
	default:
		return nil, fmt.Errorf("Unsupported database type: %#v", conf.driver)
	}
	dsn, err := dbConn.LoadDsn(name)
	if err != nil {
		return nil, fmt.Errorf("Could not load DSN for %s: %v", name, err)
	}
	// should be cases for different types
	db, err := dbConn.Connect(dsn) //sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("Error opening %s: %v", name, err)
	}
	err = db.Ping()
	if err != nil {
		return nil, fmt.Errorf("Connection %s failed: %v", name, err)
	}
	// Store it in "Connections Registry"
	//DBRegistry[name] = db
	manager.dbRegistry[name] = db
	return db, nil
}

func PingConn(name string) {
	//err := DBRegistry[name].Ping()
	err := manager.dbRegistry[name].Ping()
	// The "Ping" checks if the bridge to db is actually working
	if err != nil {
		log.Fatalf("Connection '%s' Failed! Is Docker running? Error: %v", name, err)
	}
	fmt.Printf("\U0001F680 Ping SUCCESS! Go engine is talking to '%s'\n", name)
}
