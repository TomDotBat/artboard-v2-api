package models

import "fmt"

type User struct {
	Id        *uint64 `gorm:"<-:create;primaryKey;autoIncrement:true"`
	Name      string  `gorm:"unique;size:32"`
	Email     string  `gorm:"unique;size:254"`
	DiscordId string  `gorm:"<-:create;unique;size:32"`
	CreatedAt uint64  `gorm:"<-:create;autoCreateTime"`
}

func (user *User) ToString() string {
	var userId uint64 = 0
	if user.Id != nil {
		userId = *user.Id
	}

	return fmt.Sprintf("User[%d](Name: %s, Email: %s, DiscordId: %s)",
		userId, user.Name, user.Email, user.DiscordId)
}

type UserPayload struct {
	Id        uint64 `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	DiscordId string `json:"discord_id"`
	CreatedAt uint64 `json:"created_at"`
}

func (user *User) ToPayload() interface{} {
	return &UserPayload{
		Id:        *user.Id,
		Name:      user.Name,
		Email:     user.Email,
		DiscordId: user.DiscordId,
		CreatedAt: user.CreatedAt,
	}
}
