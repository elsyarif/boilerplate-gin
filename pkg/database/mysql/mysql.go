package mysql

import (
	"database/sql"
	"fmt"

	"github.com/elsyarif/boilerplate-gin/pkg/config"
	"github.com/jmoiron/sqlx"

	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

const maxAttempts = 10
const retryDelay = 1 * time.Second

func connectWithRetrySqlx(db *sqlx.DB) error {
	for i := 0; i < maxAttempts; i++ {
		err := db.Ping()
		if err == nil {
			fmt.Println("database connected")
			return nil
		}
		log.Printf("mysql is trying to connect, attempts left : %d, error: %v", maxAttempts-1-i, err)
		time.Sleep(retryDelay)
	}
	return fmt.Errorf("failed to connect to MySQL after %d attempts", maxAttempts)
}

func connectWithRetry(db *sql.DB) error {
	for i := 0; i < maxAttempts; i++ {
		err := db.Ping()
		if err == nil {
			fmt.Println("database connected")
			return nil
		}
		log.Printf("mysql is trying to connect, attempts left : %d, error: %v", maxAttempts-1-i, err)
		time.Sleep(retryDelay)
	}
	return fmt.Errorf("failed to connect to MySQL after %d attempts", maxAttempts)
}

type Mysql struct {
	cfg *config.Config
}

func New(cfg *config.Config) *Mysql {
	return &Mysql{
		cfg: cfg,
	}
}

func (m *Mysql) Connect() *sql.DB {
	db, err := sql.Open(m.cfg.MySql.DriverName, m.cfg.MySql.Url)
	if err != nil {
		log.Fatal("error when open database: ", err)
	}

	db.SetMaxIdleConns(m.cfg.MySql.MaxIdleCon)
	db.SetMaxOpenConns(m.cfg.MySql.MaxOpenCon)
	db.SetConnMaxLifetime(m.cfg.MySql.MaxLifeTime)

	if err := connectWithRetry(db); err != nil {
		log.Fatal(err)
	}

	return db
}

func (m *Mysql) ConnectSqlx() *sqlx.DB {
	db, err := sqlx.Open(m.cfg.MySql.DriverName, m.cfg.MySql.Url)
	if err != nil {
		return nil
	}

	db.SetMaxIdleConns(m.cfg.MySql.MaxIdleCon)
	db.SetMaxOpenConns(m.cfg.MySql.MaxOpenCon)
	db.SetConnMaxLifetime(m.cfg.MySql.MaxLifeTime)

	if err := connectWithRetrySqlx(db); err != nil {
		log.Fatal(err)
	}

	return db
}

// WrapSqlx wrap sqlx the same connection
func (m *Mysql) WrapSqlx() *sqlx.DB {
	return sqlx.NewDb(m.Connect(), m.cfg.MySql.DriverName)
}
