package users

type Users map[string]int64

func NewUsers() Users {
	return Users{}
}

func (users Users) HasUser(username string) bool {
	_, ok := users[username]
	return ok
}

func (users Users) GetUserID(username string) (int64, bool) {
	userID, ok := users[username]
	return userID, ok
}

func (users Users) AddUser(userID int64, username string) {
	users[username] = userID
}
