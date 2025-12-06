package encryption

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"go-crud/models"
	"math/rand"
	"time"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	// "github.com/dgrijalva/jwt-go"
	"github.com/golang-jwt/jwt/v4"
	// "regexp"
	// "strconv"
)

func EncryptData(data, key string) (string, error) {
	if len(key) != 16 {
		return "", errors.New("key must be 16 characters long")
	}

	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}

	paddedData := pkcs7Pad([]byte(data), aes.BlockSize)

	ciphertext := make([]byte, len(paddedData))
	encryptECB(block, ciphertext, paddedData)

	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padtext...)
}

func encryptECB(block cipher.Block, ciphertext, plaintext []byte) {
	for i := 0; i < len(plaintext); i += aes.BlockSize {
		block.Encrypt(ciphertext[i:i+aes.BlockSize], plaintext[i:i+aes.BlockSize])
	}
}


func GenRandom() string {
	characters := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	rand.Seed(time.Now().UnixNano()) 

	var result string
	for i := 0; i < 16; i++ {
		randomIndex := rand.Intn(len(characters)) 
		result += string(characters[randomIndex])
	}
	return result
}


func ValidateData(user *models.User) bool {
	if len(user.Name) == 0 {
		return false
	}

	emailRegex := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	emailRe := regexp.MustCompile(emailRegex)
	if !emailRe.MatchString(user.Email) {
		return false
	}

	usernameRegex := `^[a-zA-Z][a-zA-Z0-9]*$`
	usernameRe := regexp.MustCompile(usernameRegex)
	if !usernameRe.MatchString(user.Username) {
		return false
	}

	if len(user.Password) < 6 || !isValidPassword(user.Password) {
		return false
	}

	panRegex := `^[A-Z]{5}[0-9]{4}[A-Z]{1}$`
	panRe := regexp.MustCompile(panRegex)
	if !panRe.MatchString(user.PAN) {
		return false
	}

	phnRegex := `^[0-9]{10}$`
	phnRe := regexp.MustCompile(phnRegex)
	if !phnRe.MatchString(user.Phn) {
		return false
	}

	return true
}

func isValidPassword(password string) bool {
	hasUpper := false
	hasLower := false
	hasNumber := false
	hasSpecial := false

	for _, c := range password {
		switch {
		case c >= 'A' && c <= 'Z':
			hasUpper = true
		case c >= 'a' && c <= 'z':
			hasLower = true
		case c >= '0' && c <= '9':
			hasNumber = true
		case strings.ContainsAny(string(c), "!@#$%^&*()_+={}[]|:;'\"<>,.?/"):
			hasSpecial = true
		}
	}

	return hasUpper && hasLower && hasNumber && hasSpecial
}

func GetHash(data interface{}) (string) {
	var byteData []byte

	switch v := data.(type) {
	case string:
		byteData = []byte(v)
	case []byte:
		byteData = v
	case int, int32, int64, float32, float64:
		byteData = []byte(fmt.Sprintf("%v", v))
	default:
		byteData = []byte(fmt.Sprintf("%v", v))
	}

	hash := md5.New()
	hash.Write(byteData)
	hashBytes := hash.Sum(nil)

	hashString := hex.EncodeToString(hashBytes)

	return hashString
}


var secretKey = []byte("your-secret-key") 

func GenerateAuthToken(user *models.User) (string, error) {
	// Create JWT claims
	claims := &jwt.StandardClaims{
		Issuer:    "your_app_name",
		Subject:   user.Username,
		ExpiresAt: time.Now().Add(24 * time.Second).Unix(), // Adjusted to 24 hours
	}

	// Create JWT token with claims and signing method
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(secretKey)
	if err != nil {
		return "", errors.New("could not generate token")
	}

	return signedToken, nil
}

func ValidateToken(tokenString string) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Check if the signing method is HMAC
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return secretKey, nil
	})
	if err != nil {
		return nil, err
	}
	return token, nil
}