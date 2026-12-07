package www

import (
	"fmt"
	"net/http"

	c "github.com/cbojar/later-list/configuration"
	l "github.com/cbojar/later-list/links"
	t "github.com/cbojar/later-list/telegram"
)

func BuildServer(configuration *c.Configuration, links l.Links, events chan<- t.Event) *http.Server {
	serveMux := http.NewServeMux()

	linksHandler := &linksHandler{links: links, events: events}

	serveMux.HandleFunc("GET /", rootHandler)
	serveMux.HandleFunc("GET /links/{user}", linksHandler.List)
	serveMux.HandleFunc("PUT /links/{user}", linksHandler.Add)
	serveMux.HandleFunc("POST /links/{user}", linksHandler.Update)
	serveMux.HandleFunc("DELETE /links/{user}", linksHandler.Delete)

	server := &http.Server{
		Addr:    "0.0.0.0:61922",
		Handler: serveMux,
	}

	return server
}

func rootHandler(response http.ResponseWriter, request *http.Request) {
	response.Header().Set("Content-Type", "text/plain")
	response.WriteHeader(200)
	fmt.Fprintf(response, "Running. Try http://%s/links/{user}", request.Host)
}
