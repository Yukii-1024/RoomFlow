package auth

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

const AgentReadScope = "agent:read"

// IssueAgent delegates only read access; this credential never reaches the model.
func (m *Manager) IssueAgent(userID int64, role string) (string, error) {
	token, _, err := m.issue(userID, role, AgentReadScope, min(m.ttl, 2*time.Minute))
	return token, err
}

// AgentReadAllowed is shared by the tool transport and the backend boundary.
// New endpoints are denied until deliberately added here.
func AgentReadAllowed(method, path string) bool {
	if method == http.MethodPost {
		return path == "/api/v1/quotes"
	}
	if method != http.MethodGet {
		return false
	}
	suffix, ok := strings.CutPrefix(path, "/api/v1/")
	if !ok {
		return false
	}
	switch suffix {
	case "hotels", "bookings", "manager/hotels", "manager/bookings":
		return true
	}
	parts := strings.Split(suffix, "/")
	if len(parts) < 2 || len(parts) > 3 {
		return false
	}
	id, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || id <= 0 || strconv.FormatInt(id, 10) != parts[1] {
		return false
	}
	if len(parts) == 2 {
		return parts[0] == "hotels" || parts[0] == "room-types" || parts[0] == "bookings"
	}
	return parts[0] == "hotels" && (parts[2] == "room-types" || parts[2] == "availability")
}
