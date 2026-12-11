package links

import (
	"fmt"
	"strings"

	"github.com/cbojar/later-list/users"
	set "github.com/hashicorp/go-set"
)

type inMemoryLinks struct {
	users users.Users
	links map[string]*set.TreeSet[string, set.Compare[string]]
}

func newInMemoryLinks(users users.Users) *inMemoryLinks {
	return &inMemoryLinks{users: users, links: map[string]*set.TreeSet[string, set.Compare[string]]{}}
}

func (links *inMemoryLinks) HasUser(username string) bool {
	return links.users.HasUser(username)
}

func (links *inMemoryLinks) AddUser(userID int64, username string) {
	links.users.AddUser(userID, username)
	links.addLinksForUser(username)
}

func (links *inMemoryLinks) GetUserID(username string) (int64, bool) {
	return links.users.GetUserID(username)
}

func (links *inMemoryLinks) All(user string) []string {
	if userLinks, ok := links.links[user]; !ok {
		return []string{}
	} else {
		return userLinks.Slice()
	}
}

func (links *inMemoryLinks) Add(user string, link string) error {
	if !links.HasUser(user) {
		return fmt.Errorf("User %s not registered", user)
	} else if _, ok := links.links[user]; !ok {
		links.addLinksForUser(user)
	}

	if link == "" {
		return fmt.Errorf("Cannot add empty link")
	}

	links.links[user].Insert(link)
	return nil
}

func (links *inMemoryLinks) Remove(user string, link string) {
	if userLinks, ok := links.links[user]; ok {
		userLinks.Remove(link)
	}
}

func (links *inMemoryLinks) addLinksForUser(username string) {
	links.links[username] = set.NewTreeSet[string, set.Compare[string]](strings.Compare)
}
