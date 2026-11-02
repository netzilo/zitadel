package login

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/text/language"

	"github.com/zitadel/zitadel/internal/i18n"
)

// The device pages say what to enter and who is signing in, never the client
// id or the scopes, in every language.
func TestDeviceAuthPages(t *testing.T) {
	i18n.MustLoadSupportedLanguagesFromDir()
	r := CreateRenderer("/ui/login", nil, "zitadel.login.lang")
	translator, err := i18n.NewLoginTranslator(language.English, i18n.SupportedLanguages(), "zitadel.login.lang")
	require.NoError(t, err)

	render := func(lang, tmpl string, data any) string {
		req := httptest.NewRequest("GET", "/ui/login/device", nil)
		req.Header.Set("Accept-Language", lang)
		w := httptest.NewRecorder()
		r.RenderTemplate(w, req, translator, r.Templates[tmpl], data, nil)
		return w.Body.String()
	}
	action := func(lang string) string {
		return render(lang, tmplDeviceAuthAction, &struct {
			baseData
			AuthRequestID string
			Username      string
		}{baseData: baseData{Title: "Device Authorization"}, AuthRequestID: "req", Username: "user@example.com"})
	}

	tests := []struct {
		lang     string
		usercode []string
		action   []string
	}{
		{"en", []string{"<h1>Device Authorization</h1>", ">Code<", "Enter the code shown on the device you are signing in."},
			[]string{"<strong>user@example.com</strong>, a device is asking to sign in with your account.", "Allow only if you started this sign-in yourself, on a device you trust."}},
		{"tr", []string{"<h1>Cihaz Yetkilendirme</h1>", ">Kod<", "Oturum açtığınız cihazda gösterilen kodu girin."},
			[]string{"<h1>Cihaz Yetkilendirme</h1>", "<strong>user@example.com</strong>, bir cihaz hesabınızla oturum açmak istiyor.", "Yalnızca bu oturum açmayı kendiniz başlattıysanız"}},
		{"de", []string{"<h1>Gerät verbinden</h1>", ">Gerätecode<", "Gib den auf dem Gerät angezeigten Code ein"},
			[]string{"<strong>user@example.com</strong>, ein Gerät möchte sich mit deinem Konto anmelden.", "Erlaube das nur, wenn du diese Anmeldung selbst gestartet hast"}},
	}
	// Every language has the texts: a missing one renders as its raw key.
	for _, lang := range i18n.SupportedLanguages() {
		t.Run("all/"+lang.String(), func(t *testing.T) {
			for _, page := range []string{render(lang.String(), tmplDeviceAuthUserCode, &baseData{}), action(lang.String())} {
				require.NotContains(t, page, "DeviceAuth.")
			}
		})
	}

	for _, tt := range tests {
		t.Run(tt.lang, func(t *testing.T) {
			page := render(tt.lang, tmplDeviceAuthUserCode, &baseData{Title: "Device Authorization"})
			for _, want := range tt.usercode {
				require.Contains(t, page, want)
			}

			page = action(tt.lang)
			for _, want := range tt.action {
				require.Contains(t, page, want)
			}
			for _, gone := range []string{"DeviceAuth.Action", "scopes", "GrantDevice", "AccessToScopes"} {
				require.False(t, strings.Contains(page, gone), "%q still on the page", gone)
			}
		})
	}
}
