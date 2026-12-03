package process

import (
	"dnd/db/migrations/list"
	"dnd/pkg/go_migrations"
	"dnd/pkg/go_migrations/store"
)

func Run() {
	go_migrations.Run(List())
}

func List() []store.Migratable {
	return []store.Migratable{
		&list.CreateUsersTable{},
		&list.CreateRolesTable{},
		&list.CreateUserRolesTable{},
		&list.CreateFilesTable{},
		&list.CreateClassesTable{},
		&list.CreateRacesTable{},
		&list.CreateTraitsTable{},
		&list.CreateRaceTraitsTable{},
	}
}
