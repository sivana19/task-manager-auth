package models

// User represents an account in the system.
//
// Notice PasswordHash has `json:"-"` - the dash tells Gin to
// NEVER include this field when converting a User to JSON.
// This is a critical safety net: even if a handler accidentally
// tries to send a full User struct back in a response, the
// password hash can never leak out over the API.
type User struct {
	ID           int    `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	Role         string `json:"role"` // "admin" or "user"
}
