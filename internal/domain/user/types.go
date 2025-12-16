package user

import "time"

type User struct {
	Id        uint
	Name      string
	Username  string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

var Users = []User{
	{
		Id:        1,
		Name:      "John Doe",
		Username:  "john_doe",
		Email:     "john.doe@example.com",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	},
	{
		Id:        2,
		Name:      "Jane Doe",
		Username:  "jane_doe",
		Email:     "jane.doe@example.com",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	},
	{
		Id:        3,
		Name:      "Jim Doe",
		Username:  "jim_doe",
		Email:     "jim.doe@example.com",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	},
}
