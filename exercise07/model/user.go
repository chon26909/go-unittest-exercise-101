package model

type User struct {
	Email string `gorm:"column:email"`
	Age   int    `gorm:"column:age"`
}
