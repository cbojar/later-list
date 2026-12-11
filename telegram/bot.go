package telegram

import (
	"fmt"
	"strings"
	"time"

	t "gopkg.in/telebot.v4"

	l "github.com/cbojar/later-list/links"
)

type Bot interface {
	Start()
	ListenForEvents(events <-chan Event)
}

func NewBot(token string, links l.Links) (Bot, error) {
	poller := &t.LongPoller{Timeout: 10 * time.Second}
	telebot, err := t.NewBot(t.Settings{Token: token, Poller: poller})

	if err != nil {
		return nil, err
	}

	newBot := &bot{bot: telebot, links: links}

	newBot.
		handle("/help", newBot.handleHelp).
		handle("/start", newBot.handleStart).
		handle("/whoami", newBot.handleWhoAmI).
		handle("/list", newBot.handleList).
		handle(t.OnText, newBot.handleMessage)

	return newBot, nil
}

type bot struct {
	bot   *t.Bot
	links l.Links
}

func (bot *bot) Start() {
	bot.bot.Start()
}

func (bot *bot) ListenForEvents(events <-chan Event) {
	for event := range events {
		if chat, err := bot.bot.ChatByID(event.UserID); err == nil {
			bot.bot.Send(chat, event.Message, t.NoPreview)
		}
	}
}

func (bot *bot) handle(endpoint any, handler func(t.Context) error) *bot {
	bot.bot.Handle(endpoint, handler)
	return bot
}

func (*bot) handleHelp(context t.Context) error {
	message := strings.Builder{}
	message.WriteString("Available commands:\n")
	message.WriteString("/help: Show this message\n")
	message.WriteString("/start: (Re)Create a list of links for this user\n")
	message.WriteString("/whoami: Diagnostic to show user information\n")
	message.WriteString("/list: List the saved links\n")
	message.WriteString("[link]: Save a link")

	return context.Send(message.String())
}

func (bot *bot) handleStart(context t.Context) error {
	username := context.Sender().Username
	bot.links.AddUser(context.Sender().ID, username)

	return context.Send(fmt.Sprintf("Created records for user: @%s", username))
}

func (*bot) handleWhoAmI(context t.Context) error {
	sender := context.Sender()

	return context.Send(fmt.Sprintf("ID: %v\nUsername: %s\nName: %s %s",
		sender.ID, sender.Username, sender.FirstName, sender.LastName))
}

func (bot *bot) handleList(context t.Context) error {
	sender := context.Sender().Username
	message := &strings.Builder{}
	allLinks := bot.links.All(sender)

	if len(allLinks) == 0 {
		message.WriteString("No links")
	} else {
		for _, link := range allLinks {
			fmt.Fprintf(message, "%s\n\n", link)
		}
	}

	return context.Send(message.String(), t.NoPreview)
}

func (bot *bot) handleMessage(context t.Context) error {
	sender := context.Sender().Username
	text := context.Text()

	if !l.IsLink(text) {
		return context.Send(fmt.Sprintf("Don't know what to do with this: %s", text))
	}

	if !bot.links.HasUser(sender) {
		bot.links.AddUser(context.Sender().ID, sender)
	}

	bot.links.Add(sender, text)
	return context.Send("Added link")
}
