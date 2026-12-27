package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

var db *sql.DB

const schema = `
CREATE TABLE scheduler (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 date CHAR(8) NOT NULL,
 title VARCHAR NOT NULL,
 comment TEXT NOT NULL DEFAULT '',
 repeat VARCHAR(128) NOT NULL DEFAULT '' CHECK(length(repeat) <= 128)
);
CREATE INDEX scheduler_date ON scheduler(date);`

func Init(file string) error {
	_, err := os.Stat(file)
	install := os.IsNotExist(err)
	if err != nil && !install {
		return err
	}

	conn, err := sql.Open("sqlite", file)
	if err != nil {
		return err
	}
	if install {
		if _, err = conn.Exec(schema); err != nil {
			conn.Close()
			return err
		}
	}
	db = conn
	return nil
}

func Close() error {
	return db.Close()
}
