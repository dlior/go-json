package user

type Service struct {
	repository Repository
}

func NewUsersService(userRepository Repository) *Service {
	return &Service{repository: userRepository}
}

func (s *Service) GetAllUsers() ([]User, error) {
	return s.repository.GetAllUsers()
}

func (s *Service) GetUserById(id uint) (User, error) {
	return s.repository.GetUserById(id)
}
