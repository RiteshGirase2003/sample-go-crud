package controllers

import ( 
	"go-crud/encryption"
	"go-crud/models"
	"go-crud/service"
	"log"
	"net/http"

	// "strconv"
	"github.com/gin-gonic/gin"
)


func  LoginUser(c *gin.Context) {
	var credentials models.Login

	// Bind incoming JSON to the Login model
	if err := c.ShouldBindJSON(&credentials); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"Error": err.Error()})
		return
	}

	// Call service to authenticate the user
	user, err := services.LoginUser(credentials)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"Error": err.Error()})
		return
	}

	// Generate JWT token for the user
	token, err := encryption.GenerateAuthToken(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"Error": err.Error()})
		return
	}

	// Send successful response with the token
	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"token":   token,
	})
}



func CreateUser(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if encryption.ValidateData(&user) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid data"})
		return
	}
	user.Password = encryption.GetHash(user.Password)
	user.Status = true
	user.HashId = ""
	createdUser, err := services.CreateUser(&user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	createdUser.HashId = encryption.GetHash(createdUser.ID)
	response, err := services.UpdateUser(uint(createdUser.ID), createdUser)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	log.Printf("\n User Created : %v",response)
	c.JSON(http.StatusCreated, gin.H{"response": "User Created Successfully"})
}

func  GetUserByHashID(c *gin.Context) {
	id := c.Param("id")
	user, err := services.GetUserByHashID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if user == nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
		return
	}
	key := encryption.GenRandom()
	uid := encryption.GetHash(user.ID)
	uname, _ := encryption.EncryptData(user.Name, key)
	uemail, _ := encryption.EncryptData(user.Email, key)
	upan, _ := encryption.EncryptData(user.PAN, key)
	uphn, _ := encryption.EncryptData(user.Phn, key)
	// ustatus, _ := encryption.EncryptData(user.Status, key)
	response := gin.H{
		"ID":          uid,
		"name":        uname,
		"email":       uemail,
		"PAN":         upan,
		"Phone Number": uphn,
		"Status":      user.Status,
		"key":         key,
	}
	c.JSON(http.StatusOK, response)
}



func  UpdateUser(c *gin.Context) {
	// id, _ := strconv.Atoi(c.Param("id"))
	var userData map[string]interface{}
	if err := c.ShouldBindJSON(&userData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// existingUser, err := services.GetUserByID(uint(id))
	// if err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	// 	return
	// }
	// if existingUser == nil {
	// 	c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
	// 	return
	// }

	id := c.Param("id")
	existingUser, err := services.GetUserByHashID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if existingUser == nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
		return
	}

	if name, ok := userData["name"].(string); ok {
		existingUser.Name = name
	}
	if email, ok := userData["email"].(string); ok {
		existingUser.Email = email
	}
	if password, ok := userData["password"].(string); ok {
		existingUser.Password = password
	}
	if pan, ok := userData["pan"].(string); ok {
		existingUser.PAN = pan
	}
	if phn, ok := userData["phn"].(string); ok {
		existingUser.Phn = phn
	}
	if status, ok := userData["status"].(bool); ok {
		existingUser.Status = status
	}
	updatedUser, err := services.UpdateUser(existingUser.ID, existingUser)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	log.Printf("\n User updated : %v",updatedUser)
	c.JSON(http.StatusCreated, gin.H{"response": "User updated Successfully"})
}

func  DeleteUser(c *gin.Context) {
	// id, _ := strconv.Atoi(c.Param("id"))
	// existingUser, e := services.GetUserByID(uint(id))
	// if e != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": e.Error()})
	// 	return
	// }
	// if existingUser == nil {
	// 	c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
	// 	return
	// }

	id := c.Param("id")
	existingUser, err := services.GetUserByHashID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if existingUser == nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
		return
	}
	if !existingUser.Status{
		c.JSON(http.StatusOK, gin.H{"Note ": "User Already Deleted"})
		return
	}
	existingUser.Status = false
	updatedUser, err := services.UpdateUser(existingUser.ID, existingUser)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	log.Printf("\n User deleted : %v",updatedUser)
	c.JSON(http.StatusCreated, gin.H{"response": "User deleted Successfully"})
}
