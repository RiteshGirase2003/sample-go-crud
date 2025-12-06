package models


type User struct {
	ID       uint   `json:"id" gorm:"primaryKey"`
	Name     string `json:"name"`
	Username string `json:"username" gorm:"unique;not null;check:username ~ '^[a-zA-Z][a-zA-Z0-9]*$'"` 
	Email    string `json:"email" gorm:"not null;unique"`
	Password string `json:"password" gorm:"not null;check:length(password) = 32"` 
	PAN      string `json:"pan" gorm:"check:pan ~ '^[A-Z]{5}[0-9]{4}[A-Z]{1}$'"` 
	HashId   string `json:"hash_id" gorm:"check:hash_id ~ '^$' OR length(hash_id) = 32 OR length(hash_id) = 0 OR hash_id IS NULL"` 
	Phn      string `json:"phn" gorm:"check:phn ~ '^[0-9]{10}$' and phn >= '1000000000' and phn <= '9999999999'"`
	Status   bool `json:"status" gorm:"not null"` 
}
