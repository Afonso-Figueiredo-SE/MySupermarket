package repository

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

// Migrate verifies if the database is initialized and obtains the current schema version
func Migrate(driver string, databaseDriver DatabaseDriver) error {

	isInitialized, err := databaseDriver.IsInitialized()
	if err != nil {
		return err
	}

	var version int32 = 0
	if isInitialized {
		version, err = databaseDriver.GetSchemaVersion()
		if err != nil {
			return err
		}
	}

	return ApplyMigration(driver, version, databaseDriver)

}

// ApplyMigration applies all the migrations above the current version.
// Migrations are located in the repository/migration folder and are named as version.sql
func ApplyMigration(driver string, currentVersion int32, databaseDriver DatabaseDriver) error {

	migrations, err := os.ReadDir("repository/migration/" + driver)
	if err != nil {
		return err
	}

	// Go through all the migration files and apply those with a version higher than the current one
	for _, migration := range migrations {

		versionString := strings.Split(migration.Name(), ".")
		if len(versionString) != 2 {
			return errors.New("Invalid migration")
		}

		version, err := strconv.ParseInt(versionString[0], 10, 32)
		if err != nil {
			return err
		}

		if currentVersion < int32(version) {

			stm, err := os.ReadFile("repository/migration/" + driver + "/" + migration.Name())
			if err != nil {
				return err
			}

			err = databaseDriver.ApplyMigration(string(stm))
			if err != nil {
				return err
			}

			err = databaseDriver.UpdateSchemaVersion(int32(version))
			if err != nil {
				return err
			}
		}

	}

	return nil
}
