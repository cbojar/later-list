package www

import (
	"fmt"
	"net/http"
	"strings"

	l "github.com/cbojar/later-list/links"
	t "github.com/cbojar/later-list/telegram"
)

type linksHandler struct {
	links  l.Links
	events chan<- t.Event
}

func (handler *linksHandler) List(response http.ResponseWriter, request *http.Request) {
	var userLinks []string = handler.links.All(request.PathValue("user"))
	response.Header().Set("Content-Type", "text/plain")
	response.WriteHeader(200)
	fmt.Fprintf(response, "%s\n", strings.Join(userLinks, "\n"))
}

func (handler *linksHandler) Add(response http.ResponseWriter, request *http.Request) {
	var user string = request.PathValue("user")
	var link string = request.FormValue("url")

	if userID, ok := handler.links.GetUserID(user); !ok {
		response.Header().Set("Content-Type", "text/plain")
		response.WriteHeader(http.StatusConflict)
		fmt.Fprintf(response, "Failed to add link: User not registered, /start in Telegram app\n")
	} else if err := handler.links.Add(user, link); err != nil {
		response.Header().Set("Content-Type", "text/plain")
		response.WriteHeader(http.StatusConflict)
		fmt.Fprintf(response, "Failed to add link: %s\n", err)
	} else {
		handler.events <- t.Event{UserID: userID, Message: link}
		handler.redirectToList(response, request, user)
	}
}

func (handler *linksHandler) Update(response http.ResponseWriter, request *http.Request) {
	var action string = request.FormValue("action")

	switch action {
	case "add":
		handler.Add(response, request)
	case "delete", "remove":
		handler.Delete(response, request)
	default:
		response.Header().Set("Content-Type", "text/plain")
		response.WriteHeader(http.StatusUnprocessableEntity)
		fmt.Fprintf(response, "Unknown action: %s\n", action)
	}
}

func (handler *linksHandler) Delete(response http.ResponseWriter, request *http.Request) {
	var user string = request.PathValue("user")
	var link string = request.FormValue("url")

	handler.links.Remove(user, link)

	handler.redirectToList(response, request, user)
}

func (*linksHandler) redirectToList(response http.ResponseWriter, request *http.Request, user string) {
	var returnTo string = request.FormValue("return-to")
	var referrer string = request.Header.Get("Referer")

	if returnTo == "[referrer]" && referrer != "" {
		response.Header().Set("Location", referrer)
	} else if returnTo != "" && returnTo != "[referrer]" {
		response.Header().Set("Location", returnTo)
	} else {
		response.Header().Set("Location", fmt.Sprintf("http://%s/links/%s", request.Host, user))
	}

	response.WriteHeader(http.StatusSeeOther)
}
