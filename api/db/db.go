package db

import (
	"fmt"
	"log"
	"os"

	"example.com/goal/api/internals/model"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var DB *gorm.DB

func Connect() *gorm.DB {
	envErr := godotenv.Load()
	if envErr != nil {
		log.Fatal("Error loading .env file")
	}

	dbUrl := os.Getenv("DB_URL")

	var err error
	DB, err = gorm.Open(postgres.Open(dbUrl), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{NoLowerCase: true},
	})

	if err != nil {
		log.Fatal("Falha ao conectar ao banco:", err)
	}

	fmt.Println("Conectado ao PostgreSQL!")
	return DB
}

func RunMigrations() {
	err := DB.AutoMigrate(&model.Accounts{}, &model.Banks{}, &model.GroupExpenses{}, &model.GroupMembers{}, &model.Groups{}, &model.Payments{}, &model.PixKeys{}, &model.UserDebt{}, &model.Users{})
	if err != nil {
		log.Fatal("Falha ao executar as migrações:", err)
	}

	fmt.Println("Migrações executadas com sucesso!")
}
