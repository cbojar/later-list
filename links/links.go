package links

import (
	"slices"
	"strings"

	"github.com/cbojar/later-list/users"
)

var prefixes []string = []string{"https://", "http://", "ftp://", "sftp://", "ftps://"}

func IsLink(text string) bool {
	return slices.ContainsFunc(prefixes, func(prefix string) bool {
		return strings.HasPrefix(text, prefix)
	})
}

type Links interface {
	HasUser(username string) bool
	AddUser(userID int64, username string)
	GetUserID(username string) (int64, bool)
	All(user string) []string
	Add(user string, link string) error
	Remove(user string, link string)
}

func NewLinks(users users.Users) Links {
	return newInMemoryLinks(users)
}
