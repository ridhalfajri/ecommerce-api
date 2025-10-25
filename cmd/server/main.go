package main

import (
	"ecommerce-api/internal/repository"
	"ecommerce-api/internal/repository/model"
	"log"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

func main() {
	dsn := "sqlserver://sa:ridhal123!@localhost:1433?database=EcommerceDB"
	db, err := gorm.Open(sqlserver.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal konek ke database:", err)
	}
	log.Println("Berhasil konek ke SQL Server!")
	userRepository := repository.NewUserRepository(db)
	password, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	user := model.User{
		Id:           uuid.New(),
		Name:         "John Doe",
		Email:        "johndoe@example.com",
		PasswordHash: string(password),
		Role:         "Customer",
	}
	save, err := userRepository.Save(user)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Berhasil Saved:", save)

}
