package domain

import (
	"errors"
	"strings"
	"time"
)

const (
	StatusOnline  = "online"
	StatusOffline = "offline"
)

var (
	ErrNotFound  = errors.New("device not found")
	ErrDuplicate = errors.New("device already exists")
)

type Device struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	IPAddress string    `json:"ip_address"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (d Device) MissingFields() []string {
	var missing []string
	if strings.TrimSpace(d.Name) == "" {
		missing = append(missing, "name")
	}
	if strings.TrimSpace(d.IPAddress) == "" {
		missing = append(missing, "ip_address")
	}
	if strings.TrimSpace(d.Type) == "" {
		missing = append(missing, "type")
	}
	return missing
}
