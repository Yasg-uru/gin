package service 
import (
	"gin-learning-api/internal/domain"
	"gin-learning-api/internal/repository"
)
type UserService struct {
	repository repository.UserRepository
}
type UserServiceInterface interface{
	CreateUser(user *domain.User) error 
	FindAllUsers() ([]*domain.User, error)
	FindUserByID(id uint) (*domain.User , error)
	UpdateUser(user *domain.User) error
	DeleteUser(id uint) error
}

func NewUserService(repository repository.UserRepository) *UserService{
	return &UserService{repository:repository}
}
func (s *UserService) CreateUser(user *domain.User) (*domain.User , error){
	if user.Name == "" || user.Email == ""{
		nil , fmt.Errorf("Name and Email are required")

	}
	
	return s.repository.Create(user)
}
func (s *UserService) FindAllUsers() ([]*domain.User , error){
	return s.repository.FindAll()

}