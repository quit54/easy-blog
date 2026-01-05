package user

type UserService interface {
	UserData() ([]User, error)
}

func (us *UserService) GetUserProfile(id int) (*UserProfile, error) {
	// 业务逻辑处理
}
