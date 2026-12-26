package models

import (
	"time"
	"github.com/google/uuid"
)

type Message struct{ 
	Username 	string 	`json:"username"`
	Content 	string 	`json:"content"`
	Time 		string 	`json:"time"`
}

type User struct{
	ID 				uuid.UUID
	Role			string
	Name 			string
	HashPasssword 	string
	CreatedAt 		time.Time
}