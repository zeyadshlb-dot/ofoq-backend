package models

import "github.com/goravel/framework/database/orm"

// User represents a MySQL table
// Standard Goravel migrations (make:migration) applies strictly to MySQL models like this.
type User struct {
	orm.Model
	Name  string `gorm:"column:name"`
	Email string `gorm:"column:email;unique"`
}
