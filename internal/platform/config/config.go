// Package config reads the settings that come from the environment. No other package reads them.
package config

import (
	"errors"
	"kam/internal/platform/product"
	"log"
	"net/url"
	"os"
	"strings"
)

type Config struct {
	DatabaseURL string
	// AccountPassword is for the command that adds an account.
	AccountPassword string

	Origin  string
	Listen  string
	DataDir string
	// TrustedProxies are the addresses that may say where a request came from.
	TrustedProxies []string
	// JSONLogs writes the log as one JSON object a line, for a log collector.
	JSONLogs bool

	Email   Email
	Storage Storage
	SignIn  SignIn
	GitHub  GitHub
	Slack   Slack
}

type Email struct {
	Provider, From string
	SMTP           struct{ Addr, TLS, User, Password string }
	SES            struct{ Region, Endpoint, AccessKey, SecretKey, SessionToken string }
}

// Storage is where attachments are kept.
type Storage struct {
	Endpoint, Bucket, AccessKey, SecretKey, SessionToken, Addressing, Region string
}

// SignIn is copied to the settings once. After that, people change it there.
type SignIn struct {
	LocalLogin                                    bool
	Issuer, ClientID, ClientSecret, Mode          string
	KeycloakClient, KeycloakAdmin, KeycloakMember string
}

// GitHub has only the relay for development.
type GitHub struct{ RelayURL string }

type Slack struct {
	CallbackOrigin   string
	CommandRelay     bool
	InteractionRelay bool
}

// FromEnv reads the settings as they are. CheckServer, and the packages that use them, check them.
func FromEnv() Config {
	c := Config{
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		AccountPassword: env("KAM_ACCOUNT_PASSWORD"),
		Origin:          strings.TrimRight(env("KAM_ORIGIN"), "/"),
		Listen:          or(env("KAM_LISTEN"), "127.0.0.1:8080"),
		DataDir:         or(env("KAM_DATA_DIR"), "."+product.Name+"-data"),
		JSONLogs:        env("KAM_LOG_FORMAT") == "json",
		TrustedProxies:  strings.FieldsFunc(env("KAM_TRUSTED_PROXIES"), func(r rune) bool { return r == ',' || r == ' ' }),
		Storage: Storage{
			Endpoint:     env("KAM_S3_ENDPOINT"),
			Bucket:       env("KAM_S3_BUCKET"),
			AccessKey:    env("KAM_S3_ACCESS_KEY"),
			SecretKey:    env("KAM_S3_SECRET_KEY"),
			SessionToken: env("KAM_S3_SESSION_TOKEN"),
			Addressing:   env("KAM_S3_ADDRESSING"),
			Region:       env("KAM_S3_REGION"),
		},
		SignIn: SignIn{
			LocalLogin:     env("KAM_LOCAL_LOGIN") != "false",
			Issuer:         env("KAM_OIDC_ISSUER"),
			ClientID:       env("KAM_OIDC_CLIENT_ID"),
			ClientSecret:   env("KAM_OIDC_CLIENT_SECRET"),
			Mode:           env("KAM_OIDC_MODE"),
			KeycloakClient: env("KAM_KEYCLOAK_ROLE_CLIENT"),
			KeycloakAdmin:  env("KAM_KEYCLOAK_ADMIN_ROLES"),
			KeycloakMember: env("KAM_KEYCLOAK_MEMBER_ROLES"),
		},
		GitHub: GitHub{
			RelayURL: env("KAM_DEV_GITHUB_RELAY_URL"),
		},
		Slack: Slack{
			CallbackOrigin:   strings.TrimRight(env("KAM_SLACK_SIGN_IN_CALLBACK_ORIGIN"), "/"),
			CommandRelay:     env("KAM_SLACK_COMMAND_RELAY_ENABLED") == "true",
			InteractionRelay: env("KAM_SLACK_INTERACTION_RELAY_ENABLED") == "true",
		},
	}
	c.Email.Provider = env("KAM_EMAIL_PROVIDER")
	c.Email.From = or(env("KAM_EMAIL_FROM"), env("KAM_SMTP_FROM"))
	c.Email.SMTP.Addr = env("KAM_SMTP_ADDR")
	c.Email.SMTP.TLS = env("KAM_SMTP_TLS")
	c.Email.SMTP.User = env("KAM_SMTP_USER")
	c.Email.SMTP.Password = env("KAM_SMTP_PASSWORD")
	c.Email.SES.Region = env("KAM_SES_REGION")
	c.Email.SES.Endpoint = env("KAM_SES_ENDPOINT")
	c.Email.SES.AccessKey = env("KAM_SES_ACCESS_KEY")
	c.Email.SES.SecretKey = env("KAM_SES_SECRET_KEY")
	c.Email.SES.SessionToken = env("KAM_SES_SESSION_TOKEN")
	return c
}

// oldPrefix is what the settings were called before the product was renamed (ATL-234). They are read for one release
// more, with a warning, so a server's environment keeps working while it is renamed.
const oldPrefix = "ATLAS_"

// env reads a setting named KAM_<name>, or its old name.
func env(name string) string {
	if value, ok := os.LookupEnv(name); ok {
		return value
	}
	old := oldPrefix + strings.TrimPrefix(name, "KAM_")
	value, ok := os.LookupEnv(old)
	if ok {
		log.Printf("%s is read for one more release: rename it to %s", old, name)
	}
	return value
}

func or(value, otherwise string) string {
	if value == "" {
		return otherwise
	}
	return value
}

// CheckServer checks the addresses that the server needs, and fills in the default origin.
func (c *Config) CheckServer() error {
	c.Origin = or(c.Origin, "http://localhost:8080")
	u, err := url.Parse(c.Origin)
	if err != nil || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return errors.New("KAM_ORIGIN must be an origin, for example https://" + product.Name + ".example.org")
	}
	host := u.Hostname()
	if u.Scheme != "https" && !(u.Scheme == "http" && (host == "localhost" || host == "127.0.0.1" || host == "::1")) {
		return errors.New("KAM_ORIGIN requires HTTPS except on loopback")
	}
	if c.Slack.CallbackOrigin != "" {
		callback, err := url.Parse(c.Slack.CallbackOrigin)
		if err != nil || callback.Scheme != "https" || callback.Hostname() == "" || callback.Path != "" ||
			callback.RawQuery != "" || callback.ForceQuery || callback.Fragment != "" || callback.User != nil {
			return errors.New("KAM_SLACK_SIGN_IN_CALLBACK_ORIGIN must be an HTTPS origin")
		}
	}
	if c.Slack.CommandRelay && c.Slack.CallbackOrigin == "" {
		return errors.New("Slack command relay requires KAM_SLACK_SIGN_IN_CALLBACK_ORIGIN")
	}
	return nil
}
