package models

type Login struct {
	Username string `json:"username,omitempty"`
	Email    string `json:"email,omitempty"`
	Password string `json:"password" binding:"required"`
	Status   string `json:"status,omitempty"`
}
