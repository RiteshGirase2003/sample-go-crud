package services

import (
	"errors"
	"fmt"
	"go-crud/database"
	"go-crud/encryption"
	"go-crud/models"
	"gorm.io/gorm"
)

func LoginUser(credentials models.Login) (*models.User, error) {
	var user models.User
	var err error
	fmt.Printf("--> USER : %v",user)
	// Check if login is by username or email and fetch the user
	if credentials.Username != "" {
		fmt.Printf("\n In username : %v", credentials.Username)
		err = database.DB.Where("username = ?", credentials.Username).First(&user).Error
	} else if credentials.Email != "" {
		fmt.Printf("\n In email : %v", credentials.Email)

		err = database.DB.Where("email = ?", credentials.Email).First(&user).Error
	} else {
		return nil, errors.New("username or email is required")
	}

	if err != nil {
		return nil, fmt.Errorf("invalid username/email or password: %v", err)
	}
	
	fmt.Printf("\n\n user pass : %v , \n creden pass : %v",user.Password, credentials.Password)
	// Compare provided password with stored hash
	if user.Password != encryption.GetHash(credentials.Password){
		return nil, errors.New("invalid username/email or password --> ")
	}

	return &user, nil
}


func CreateUser(user *models.User) (*models.User, error) {
	result := database.DB.Create(user)
	if result.Error != nil {
		return nil, result.Error
	}
	return user, nil
}


func GetAllUsers() ([]models.User, error) {
	var users []models.User
	result := database.DB.Find(&users)
	if result.Error != nil {
		return nil, result.Error
	}
	return users, nil
}


func GetUserByID(id uint) (*models.User, error) {
	var user models.User
	result := database.DB.First(&user, id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, result.Error
	}
	return &user, nil
}

func GetUserByHashID(id string) (*models.User, error){
	var user models.User

	result := database.DB.Where("hash_id = ?", id).First(&user)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil 
		}
		return nil, result.Error 
	}
	return &user, nil 
}
func UpdateUser(id uint, user *models.User) (*models.User, error) {
	var existingUser models.User
	result := database.DB.First(&existingUser, id)
	if result.Error != nil {
		return nil, result.Error
	}

	existingUser.Name = user.Name
	existingUser.Email = user.Email
	existingUser.Password = user.Password
	existingUser.PAN = user.PAN
	existingUser.Phn = user.Phn
	existingUser.HashId = user.HashId
	existingUser.Status = user.Status

	updateResult := database.DB.Save(&existingUser)
	if updateResult.Error != nil {
		return nil, updateResult.Error
	}

	return &existingUser, nil
}

func DeleteUser(id uint) error {
	result := database.DB.Delete(&models.User{}, id)
	return result.Error
}
