package teppenauth

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

type Settings struct {
	IssuerURL    string // AUTH_ISSUER_URL
	AppID        string // AUTH_APP_ID
	ClientSecret string // AUTH_CLIENT_SECRET
	AppURL       string // AUTH_APP_URL: this app's own URL, as browsers see it
}

func SettingsFromEnvironment() (Settings, error) {
	env, err := readEnvironment("サインイン", "AUTH_ISSUER_URL", "AUTH_APP_ID", "AUTH_CLIENT_SECRET", "AUTH_APP_URL")
	if err != nil {
		return Settings{}, err
	}
	return Settings{IssuerURL: env[0], AppID: env[1], ClientSecret: env[2], AppURL: env[3]}, nil
}

type APISettings struct {
	IssuerURL  string // AUTH_ISSUER_URL
	Identifier string // AUTH_API_IDENTIFIER
}

func APISettingsFromEnvironment() (APISettings, error) {
	env, err := readEnvironment("ほかのアプリへの API の提供", "AUTH_ISSUER_URL", "AUTH_API_IDENTIFIER")
	if err != nil {
		return APISettings{}, err
	}
	return APISettings{IssuerURL: env[0], Identifier: env[1]}, nil
}

func readEnvironment(what string, names ...string) ([]string, error) {
	var values, missing []string
	for _, name := range names {
		value := os.Getenv(name)
		if value == "" {
			missing = append(missing, name)
		}
		values = append(values, value)
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("%sには、環境変数 %s が必要です", what, strings.Join(missing, "・"))
	}
	return values, nil
}

// originOf returns the origin as browsers write it in the Origin header (RFC 6454 §6.2).
func originOf(appURL string) (string, error) {
	u, err := url.Parse(appURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" ||
		u.RawQuery != "" || u.Fragment != "" || strings.HasSuffix(appURL, "/") {
		return "", fmt.Errorf("AUTH_APP_URL は、http か https の URL を、末尾の / なしで設定してください: %q", appURL)
	}
	host := strings.ToLower(u.Host)
	host = strings.TrimSuffix(host, map[string]string{"http": ":80", "https": ":443"}[u.Scheme])
	return u.Scheme + "://" + host, nil
}
