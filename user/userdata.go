package user

type User struct {
	ID    int
	Name  string
	Email string
}

// User 数据结构和数据库操作方法
type UserData struct {
	// 数据库连接等字段
}

func (ud *UserData) GetUserByID(id int) (*User, error) {
	// 数据库查询逻辑
}
