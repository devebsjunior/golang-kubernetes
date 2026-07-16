package repositories

import (
	"gollang-kuber/models"
	"gorm.io/gorm"
)

type postgresContaRepository struct {
	db *gorm.DB
}

 
func NovoPostgresContaRepository(db *gorm.DB) ContaRepository {
	return &postgresContaRepository{db: db}
}

func (r *postgresContaRepository) Create(conta *models.ContaCorrente) error {
	return r.db.Create(conta).Error
}

func (r *postgresContaRepository) FindByID(id uint) (*models.ContaCorrente, error) {
	var conta models.ContaCorrente
 	err := r.db.First(&conta, id).Error
	if err != nil {
		return nil, err
	}
	return &conta, nil
}

func (r *postgresContaRepository) FindAll() ([]models.ContaCorrente, error) {
    var contas []models.ContaCorrente
    err := r.db.Find(&contas).Error
    return contas, err
}