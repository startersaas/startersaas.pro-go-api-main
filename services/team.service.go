// services/team.service.go (updated)
package services

import (
    "context"
    "errors"
    "fmt"
    "log"

    "startersaas/startersaas-go-api/models"
    "github.com/Kamva/mgm/v3"
    "github.com/iancoleman/strcase"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/bson/primitive"
    "go.mongodb.org/mongo-driver/mongo/options"
)

type TeamService struct{ BaseService }

func (ts *TeamService) getCollection() *mgm.Collection {
    return mgm.CollectionByName("team")
}

func (ts *TeamService) Create(params interface{}, accountID primitive.ObjectID) (*models.Team, error) {
    ctx := context.Background()
    
    // Start transaction
    session, err := mgm.Coll(&models.Team{}).Database().Client().StartSession()
    if err != nil {
        return nil, fmt.Errorf("failed to start session: %v", err)
    }
    defer session.EndSession(ctx)

    team := &models.Team{}
    if err := mapstructure.Decode(params, team); err != nil {
        return nil, fmt.Errorf("failed to decode params: %v", err)
    }

    // Setup team data
    team.Code = strcase.ToKebab(team.Code)
    team.AccountID = accountID
    team.Users = []models.UserInner{}

    // Check if team code is unique for account
    existingTeam := &models.Team{}
    err = ts.getCollection().First(bson.M{
        "code": team.Code,
        "accountId": accountID,
    }, existingTeam)
    if existingTeam.ID != primitive.NilObjectID {
        return nil, errors.New("team code already exists")
    }

    // Create team within transaction
    if err := session.StartTransaction(); err != nil {
        return nil, fmt.Errorf("failed to start transaction: %v", err)
    }

    if err := ts.getCollection().Create(team); err != nil {
        session.AbortTransaction(ctx)
        return nil, fmt.Errorf("failed to create team: %v", err)
    }

    if err := session.CommitTransaction(ctx); err != nil {
        return nil, fmt.Errorf("failed to commit transaction: %v", err)
    }

    return team, nil
}

func (ts *TeamService) AddUser(id interface{}, accountID primitive.ObjectID, userID interface{}) (*models.Team, error) {
    ctx := context.Background()
    
    // Start transaction
    session, err := mgm.Coll(&models.Team{}).Database().Client().StartSession()
    if err != nil {
        return nil, fmt.Errorf("failed to start session: %v", err)
    }
    defer session.EndSession(ctx)

    // Get team and user
    team := &models.Team{}
    primitiveID, err := team.PrepareID(id)
    if err != nil {
        return nil, err
    }

    err = ts.getCollection().First(bson.M{
        "_id": primitiveID,
        "accountId": accountID,
    }, team)
    if err != nil {
        return nil, fmt.Errorf("team not found: %v", err)
    }

    user := &models.User{}
    userPrimitiveID, err := user.PrepareID(userID)
    if err != nil {
        return nil, err
    }

    err = userService.getCollection().First(bson.M{
        "_id": userPrimitiveID,
        "accountId": accountID,
    }, user)
    if err != nil {
        return nil, fmt.Errorf("user not found: %v", err)
    }

    if err := session.StartTransaction(); err != nil {
        return nil, fmt.Errorf("failed to start transaction: %v", err)
    }

    // Add user to team
    userInner := user.ToUserInner()
    alreadyInTeam := false
    for _, existingUser := range team.Users {
        if existingUser.ID == userInner.ID {
            alreadyInTeam = true
            break
        }
    }

    if !alreadyInTeam {
        team.Users = append(team.Users, userInner)
        if err := ts.getCollection().Update(team); err != nil {
            session.AbortTransaction(ctx)
            return nil, fmt.Errorf("failed to update team: %v", err)
        }
    }

    // Add team to user
    teamInner := team.ToTeamInner()
    alreadyHasTeam := false
    for _, existingTeam := range user.Teams {
        if existingTeam.ID == teamInner.ID {
            alreadyHasTeam = true
            break
        }
    }

    if !alreadyHasTeam {
        user.Teams = append(user.Teams, teamInner)
        if err := userService.getCollection().Update(user); err != nil {
            session.AbortTransaction(ctx)
            return nil, fmt.Errorf("failed to update user: %v", err)
        }
    }

    if err := session.CommitTransaction(ctx); err != nil {
        return nil, fmt.Errorf("failed to commit transaction: %v", err)
    }

    return team, nil
}

