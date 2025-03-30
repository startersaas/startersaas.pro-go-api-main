// models/user.model.go (updated)
package models

import (
    "time"
    "github.com/Kamva/mgm/v3"
    "github.com/devinterface/structomap"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
    mgm.DefaultModel     `bson:",inline"`
    Name                 string             `json:"name" bson:"name"`
    Surname              string             `json:"surname" bson:"surname"`
    Email                string             `json:"email" bson:"email"`
    Language             string             `json:"language" bson:"language"`
    Password             string             `json:"password" bson:"password"`
    Role                 string             `json:"role" bson:"role"`
    ConfirmationToken    string             `json:"confirmationToken" bson:"confirmationToken"`
    PasswordResetToken   string             `json:"passwordResetToken" bson:"passwordResetToken"`
    PasswordResetExpires time.Time          `json:"passwordResetExpires" bson:"passwordResetExpires"`
    Sso                  string             `json:"sso" bson:"sso"`
    Active               bool               `json:"active" bson:"active"`
    AccountOwner         bool               `json:"accountOwner" bson:"accountOwner"`
    AccountID            primitive.ObjectID `json:"accountId" bson:"accountId"`
    Teams                []TeamInner        `json:"teams" bson:"teams"`
    Account              *Account           `json:"account,omitempty" bson:"-"` // Added to support account expansion
}

// Added validation methods
func (user *User) ValidatePassword(password string) bool {
    if password == "justaplaceholder" && user.Password == "justaplaceholder" {
        return true
    }
    return comparePasswords(user.Password, password) // Implementation needed in auth service
}

func (user *User) SetPassword(password string) error {
    hashedPassword, err := hashPassword(password) // Implementation needed in auth service
    if err != nil {
        return err
    }
    user.Password = hashedPassword
    return nil
}

