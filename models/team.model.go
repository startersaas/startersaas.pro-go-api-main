// models/team.model.go
package models

import (
    "github.com/Kamva/mgm/v3"
    "github.com/devinterface/structomap"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

type Team struct {
    mgm.DefaultModel `bson:",inline"`
    Code             string             `json:"code" bson:"code"`
    Name             string             `json:"name" bson:"name"`
    Users            []UserInner        `json:"users" bson:"users"`
    AccountID        primitive.ObjectID `json:"accountId" bson:"accountId"`
}

// Added methods to match Node.js functionality
func (team *Team) RemoveUser(userID primitive.ObjectID) {
    filteredUsers := make([]UserInner, 0)
    for _, user := range team.Users {
        if user.ID != userID {
            filteredUsers = append(filteredUsers, user)
        }
    }
    team.Users = filteredUsers
}

func (team *Team) AddUser(user UserInner) {
    // Check if user already exists
    for _, existingUser := range team.Users {
        if existingUser.ID == user.ID {
            return
        }
    }
    team.Users = append(team.Users, user)
}

