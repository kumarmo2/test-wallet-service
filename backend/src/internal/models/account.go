package models

type Account struct {
	ID      string `db:"id"`
	Name    string `db:"name"`
	NameKey string `db:"name_key"`
	Balance int64  `db:"balance"`
}

type AccountSummary struct {
	ID   string `db:"id"`
	Name string `db:"name"`
}
