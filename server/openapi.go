package server

import (
	"net/http"

	"github.com/gorilla/mux"

	"github.com/mwm-io/gapi/config"
	"github.com/mwm-io/gapi/handler"
	"github.com/mwm-io/gapi/openapi"
)

// AddDocHandlers will add the necessary handlers to serve a rapidoc endpoint:
// 2 endpoints to serve rapidoc.html and oauth-receiver.html from rapidoc
// and one endpoint to serve the json openapi definition of your API.
//
// The definition lists every route of the service, so nothing is served unless the environment
// variable API_DOCS is "true". Without it, AddDocHandlers does nothing and returns nil.
func AddDocHandlers(r *mux.Router, middlewares ...handler.Middleware) error {
	if !config.API_DOCS {
		return nil
	}

	AddHandler(r, http.MethodGet, openapi.Config.GetDocURI(), openapi.NewRapiDocHandler(middlewares...))
	AddHandler(r, http.MethodGet, openapi.Config.GetAuthReceiverURI(), openapi.NewRapiDocReceiverHandler(middlewares...))
	AddHandler(r, http.MethodGet, openapi.Config.GetSpecOpenAPIURI(), openapi.NewSpecOpenAPIHandler(r, middlewares...))

	return nil
}
