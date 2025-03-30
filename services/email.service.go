// services/email.service.go (updated)
package services

import (
    "crypto/rand"
    "crypto/tls"
    "fmt"
    "io/ioutil"
    "log"
    "os"
    "strconv"
    "strings"
    "time"
    "context"

    "startersaas/startersaas-go-api/models"
    "github.com/Kamva/mgm/v3"
    "github.com/osteele/liquid"
    mail "github.com/xhit/go-simple-mail/v2"
    "go.mongodb.org/mongo-driver/bson"
)

type EmailService struct{ BaseService }

func (es *EmailService) getCollection() *mgm.Collection {
    return mgm.CollectionByName("email")
}

func loadEmail(code string, lang string) (*models.Email, error) {
    ctx := context.Background()
    email := &models.Email{}
    
    // Try with specified language first
    err := emailService.getCollection().First(bson.M{
        "code": code,
        "lang": lang,
    }, email)
    
    // Fallback to default locale if not found
    if email.Code == "" {
        err = emailService.getCollection().First(bson.M{
            "code": code,
            "lang": os.Getenv("LOCALE"),
        }, email)
    }
    
    if err != nil {
        log.Printf("Error loading email template %s-%s: %v", code, lang, err)
    }
    
    return email, err
}

func (es *EmailService) SendActivationEmail(q bson.M) (bool, error) {
    user := &models.User{}
    q["active"] = false
    
    err := userService.getCollection().First(q, user)
    if err != nil {
        return false, fmt.Errorf("user not found: %v", err)
    }

    // Generate confirmation token
    token := make([]byte, 6)
    if _, err := rand.Read(token); err != nil {
        return false, fmt.Errorf("failed to generate token: %v", err)
    }
    user.ConfirmationToken = fmt.Sprintf("%x", token)

    if err := userService.getCollection().Update(user); err != nil {
        return false, fmt.Errorf("failed to update user: %v", err)
    }

    // Load and render email template
    emailModel, err := loadEmail("activationLink", user.Language)
    if err != nil {
        return false, fmt.Errorf("failed to load email template: %v", err)
    }

    engine := liquid.NewEngine()
    result, err := engine.ParseAndRenderString(emailModel.Body, map[string]interface{}{
        "email":             user.Email,
        "confirmationToken": user.ConfirmationToken,
    })
    if err != nil {
        return false, fmt.Errorf("failed to render email template: %v", err)
    }

    // Send email
    if err := SendMail(os.Getenv("DEFAULT_EMAIL_FROM"), emailModel.Subject, result, []string{user.Email}); err != nil {
        return false, fmt.Errorf("failed to send email: %v", err)
    }

    return true, nil
}

func SendMail(from, subject, body string, to []string) error {
    server := mail.NewSMTPClient()
    
    // SMTP Configuration
    server.Host = os.Getenv("MAILER_HOST")
    server.Port, _ = strconv.Atoi(os.Getenv("MAILER_PORT"))
    server.Username = os.Getenv("MAILER_USERNAME")
    server.Password = os.Getenv("MAILER_PASSWORD")
    
    // Enhanced SSL/TLS handling
    if os.Getenv("MAILER_SSL") != "false" {
        server.Encryption = mail.EncryptionSSLTLS
        server.TLSConfig = &tls.Config{
            InsecureSkipVerify: os.Getenv("MAILER_SKIP_TLS_VERIFY") == "true",
            MinVersion:         tls.VersionTLS12,
        }
    }

    // Timeout settings
    server.ConnectTimeout = 10 * time.Second
    server.SendTimeout = 10 * time.Second
    
    smtpClient, err := server.Connect()
    if err != nil {
        return fmt.Errorf("SMTP connection failed: %v", err)
    }

    email := mail.NewMSG()
    email.SetFrom(from).
        AddTo(strings.Join(to, ",")).
        SetSubject(subject).
        SetBody(mail.TextHTML, body)

    if err := email.Send(smtpClient); err != nil {
        return fmt.Errorf("failed to send email: %v", err)
    }

    log.Printf("Email sent successfully to %v", to)
    return nil
}

