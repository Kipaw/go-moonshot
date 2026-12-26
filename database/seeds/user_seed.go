package seeds

import (
	"moonshot/internal/core/domain/model"
	"moonshot/lib/conv"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

func SeedAdmin(db *gorm.DB) {
	hash, err := conv.HashPassword("admin123")
	if err != nil {
		log.Fatal().Err(err).Msg("gagal hash password")
	}

	admin := model.User{
		Name:     "Admin",
		Email:    "admin@gmail.com",
		Password: hash,
	}

	if err := db.FirstOrCreate(&admin, model.User{Email: admin.Email}).Error; err != nil {
		log.Fatal().Err(err).Msg("gagal seed admin")
	}

	log.Info().Msg("seed admin berhasil")
}
