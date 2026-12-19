package seeds

import (
	"moonshot/internal/core/domain/model"

	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedAdmin(db *gorm.DB) {
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), 10)
	if err != nil {
		log.Fatal().Err(err).Msg("gagal hash password")
	}

	admin := model.User{
		Name:     "Admin",
		Email:    "admin@gmail.com",
		Password: string(hash),
	}

	if err := db.FirstOrCreate(&admin, model.User{Email: admin.Email}).Error; err != nil {
		log.Fatal().Err(err).Msg("gagal seed admin")
	}

	log.Info().Msg("seed admin berhasil")
}
