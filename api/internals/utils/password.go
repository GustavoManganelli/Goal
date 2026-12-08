package utils

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	envErr := godotenv.Load()
	if envErr != nil {
		log.Fatal(envErr)
	}
	passwordCost, errParse := strconv.Atoi(os.Getenv("PASSWORD_COST"))
	if errParse != nil {
		log.Fatal(errParse)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), passwordCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
