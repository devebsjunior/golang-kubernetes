package repositories
import  "gollang-kuber/models"
 
type ContaRepository interface {
	Create(conta *models.ContaCorrente) error
	FindByID(id uint) (*models.ContaCorrente, error)
	FindAll() ([]models.ContaCorrente, error) 
}
