package mysql

import (
	"database/sql"
	"supermarket/internal/configuration"
	"supermarket/repository"

	"github.com/go-sql-driver/mysql"
)

type MySqlDB struct {
	database *sql.DB
}

func NewMySqlDB(config *configuration.Configuration) (repository.DatabaseDriver, error) {

	dbConfig, err := mysql.ParseDSN(config.DatabaseURL)
	if err != nil {
		return nil, err
	}

	dbConfig.MultiStatements = true

	db, err := sql.Open("mysql", dbConfig.FormatDSN())
	if err != nil {
		return nil, err
	}

	return &MySqlDB{
		database: db,
	}, nil
}

func (d *MySqlDB) Close() error {
	return d.database.Close()
}
