// models/webhook.model.go
package models

import (
    "encoding/json"
    "github.com/Kamva/mgm/v3"
)

type Webhook struct {
    mgm.DefaultModel `bson:",inline"`
    Payload          map[string]interface{} `json:"payload" bson:"payload"`
    Type             string                 `json:"type" bson:"type"`           // Added to match Node.js
    ProcessedAt      *time.Time             `json:"processedAt" bson:"processedAt"` // Added for tracking
    Status           string                 `json:"status" bson:"status"`       // Added for tracking
}

func (w *Webhook) String() string {
    data, _ := json.Marshal(w.Payload)
    return string(data)
}

func (w *Webhook) MarkProcessed() {
    now := time.Now()
    w.ProcessedAt = &now
    w.Status = "processed"
}

func (w *Webhook) MarkFailed(err error) {
    now := time.Now()
    w.ProcessedAt = &now
    w.Status = "failed"
    if w.Payload == nil {
        w.Payload = make(map[string]interface{})
    }
    w.Payload["error"] = err.Error()
}