package main

import (
	"net/http"

	c "github.com/cbojar/later-list/configuration"
	l "github.com/cbojar/later-list/links"
	t "github.com/cbojar/later-list/telegram"
	"github.com/cbojar/later-list/users"
	"github.com/cbojar/later-list/www"
)

func main() {
	var configuration *c.Configuration
	var err error
	if configuration, err = c.Load(); err != nil {
		panic(err)
	}

	var users users.Users = users.NewUsers()
	var links l.Links = l.NewLinks(users)

	var bot t.Bot
	if bot, err = t.NewBot(configuration.TelegramBotKey, links); err != nil {
		panic(err)
	}

	var events chan t.Event = make(chan t.Event)
	go bot.Start()
	go bot.ListenForEvents(events)

	var server *http.Server = www.BuildServer(configuration, links, events)
	server.ListenAndServe()
}
