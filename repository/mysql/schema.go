package mysql

func (d *MySqlDB) IsInitialized() (bool, error) {
	var exists bool
	err := d.database.QueryRow("SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE TABLE_SCHEMA = DATABASE() AND TABLE_TYPE = 'BASE TABLE' AND TABLE_NAME = 'migration')").Scan(&exists)

	return exists, err
}

func (d *MySqlDB) GetSchemaVersion() (int32, error) {
	var version int32
	err := d.database.QueryRow("SELECT MAX(version) FROM `migration`").Scan(&version)

	return version, err
}

func (d *MySqlDB) ApplyMigration(stm string) error {
	_, err := d.database.Exec(stm)
	return err
}

func (d *MySqlDB) UpdateSchemaVersion(version int32) error {
	_, err := d.database.Exec("INSERT INTO `migration` (version) VALUES (?)", version)
	return err
}
