// endpoints/team.endpoint.go (updated)
package endpoints

import (
    "errors"
    "fmt"
    "log"

    "startersaas/startersaas-go-api/models"
    "github.com/gofiber/fiber/v2"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

type TeamEndpoint struct {
    BaseEndpoint
}

type TeamRequest struct {
    Name string `json:"name" validate:"required"`
    Code string `json:"code" validate:"required"`
}

func (te *TeamEndpoint) Index(c *fiber.Ctx) error {
    if !te.Can(c, models.AdminRole) {
        return te.HandleError(c, errors.New("unauthorized"), fiber.StatusUnauthorized)
    }

    user, err := te.CurrentUser(c)
    if err != nil {
        return te.HandleError(c, err, fiber.StatusUnauthorized)
    }

    teams, err := teamService.FindBy(bson.M{"accountId": user.AccountID})
    if err != nil {
        return te.HandleError(c, err, fiber.StatusInternalServerError)
    }

    showTeams, err := models.ShowTeamSerializer().TransformArray(teams)
    if err != nil {
        return te.HandleError(c, err, fiber.StatusInternalServerError)
    }

    return c.JSON(fiber.Map{
        "success": true,
        "data":    showTeams,
    })
}

func (te *TeamEndpoint) Create(c *fiber.Ctx) error {
    if !te.Can(c, models.AdminRole) {
        return te.HandleError(c, errors.New("unauthorized"), fiber.StatusUnauthorized)
    }

    // Get current user and account
    user, err := te.CurrentUser(c)
    if err != nil {
        return te.HandleError(c, err, fiber.StatusUnauthorized)
    }

    account, err := te.CurrentAccount(c)
    if err != nil {
        return te.HandleError(c, err, fiber.StatusUnauthorized)
    }

    // Check team limit
    teams, err := teamService.FindBy(bson.M{"accountId": user.AccountID})
    if err != nil {
        return te.HandleError(c, err, fiber.StatusInternalServerError)
    }

    if len(teams) >= models.MaxTeamsPerPlan(account.PlanType) {
        return te.HandleError(c, errors.New("team limit reached for current plan"), fiber.StatusUnprocessableEntity)
    }

    // Parse and validate input
    var input TeamRequest
    if err := c.BodyParser(&input); err != nil {
        return te.HandleError(c, err, fiber.StatusBadRequest)
    }

    if err := validate.Struct(input); err != nil {
        return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
            "success": false,
            "errors":  err,
        })
    }

    // Create team
    team, err := teamService.Create(input, user.AccountID)
    if err != nil {
        return te.HandleError(c, err, fiber.StatusUnprocessableEntity)
    }

    // Log success
    log.Printf("Team created: %s by user %s", team.Name, user.Email)

    showTeam := models.ShowTeamSerializer().Transform(team)
    return c.JSON(fiber.Map{
        "success": true,
        "data":    showTeam,
    })
}

func (te *TeamEndpoint) AddUser(c *fiber.Ctx) error {
    if !te.Can(c, models.AdminRole) {
        return te.HandleError(c, errors.New("unauthorized"), fiber.StatusUnauthorized)
    }

    user, err := te.CurrentUser(c)
    if err != nil {
        return te.HandleError(c, err, fiber.StatusUnauthorized)
    }

    // Validate IDs
    teamID, err := te.ValidateID(c.Params("id"))
    if err != nil {
        return te.HandleError(c, err, fiber.StatusBadRequest)
    }

    userID, err := te.ValidateID(c.Params("userId"))
    if err != nil {
        return te.HandleError(c, err, fiber.StatusBadRequest)
    }

    // Add user to team
    team, err := teamService.AddUser(teamID, user.AccountID, userID)
    if err != nil {
        return te.HandleError(c, err, fiber.StatusUnprocessableEntity)
    }

    // Log success
    log.Printf("User %s added to team %s by %s", userID.Hex(), team.Name, user.Email)

    showTeam := models.ShowTeamSerializer().Transform(team)
    return c.JSON(fiber.Map{
        "success": true,
        "data":    showTeam,
    })
}

