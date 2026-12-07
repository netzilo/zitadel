package login

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// The login must not enroll a passkey from an auth request: the prompt page
// used to POST to a handler that set up passwordless for whichever user the
// auth request carried, with no verified factor (GHSA-45f2-5q3r-xgg6).
// Passkey registration is only reachable with an emailed init code.
func TestPasswordlessPromptHasNoEnrollmentRoute(t *testing.T) {
	router := CreateRouter(&Login{})
	req := httptest.NewRequest(http.MethodPost, "/login/passwordless/prompt", nil)
	var match mux.RouteMatch
	if router.Match(req, &match) && match.MatchErr == nil {
		t.Fatalf("POST /login/passwordless/prompt is routed to %v", match.Route.GetName())
	}
}

// Every login template parses with the renderer's functions: a template that
// calls a removed helper would fail when the login starts.
func TestLoginTemplatesParse(t *testing.T) {
	r := CreateRenderer("/ui/login", nil, "zitadel.login")
	for name, tmpl := range r.Templates {
		if tmpl == nil {
			t.Errorf("template %s did not load", name)
		}
	}
	if r.Templates[tmplPasswordlessPrompt] == nil {
		t.Fatal("the passwordless prompt page did not load")
	}
}
