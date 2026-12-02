package builder

import (
	"dnd/pkg/go-migrations/builder/contract"
	mysql "dnd/pkg/go-migrations/builder/mysql/table"
	"github.com/jmoiron/sqlx"
	"os"
)

func NewTable(name string, con *sqlx.DB) contract.Table {
	switch os.Getenv("DB_DRIVER") {
	case "mysql":
		return mysql.NewTable(name, con)
	default:
		panic("Not supported DB driver: " + os.Getenv("DB_DRIVER"))
	}
}

func DropTable(name string, con *sqlx.DB) contract.Table {
	switch os.Getenv("DB_DRIVER") {
	case "mysql":
		return mysql.DropTable(name, con)
	default:
		panic("Not supported DB driver: " + os.Getenv("DB_DRIVER"))
	}
}

func ChangeTable(name string, con *sqlx.DB) contract.Table {
	switch os.Getenv("DB_DRIVER") {
	case "mysql":
		return mysql.ChangeTable(name, con)
	default:
		panic("Not supported DB driver: " + os.Getenv("DB_DRIVER"))
	}
}

func RenameTable(oldName, newName string, con *sqlx.DB) contract.Table {
	switch os.Getenv("DB_DRIVER") {
	case "mysql":
		return mysql.RenameTable(oldName, newName, con)
	default:
		panic("Not supported DB driver: " + os.Getenv("DB_DRIVER"))
	}
}
