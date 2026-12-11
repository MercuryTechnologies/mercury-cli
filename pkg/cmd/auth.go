package cmd

import (
	"context"
	"fmt"
	"net/url"
	"os"

	"github.com/MercuryTechnologies/mercury-cli/internal/auth"
	"github.com/charmbracelet/lipgloss"
	"github.com/urfave/cli/v3"
)

var (
	authTitle = lipgloss.NewStyle().Foreground(colorBlue).Bold(true)
	authDim   = lipgloss.NewStyle().Foreground(colorDim)
	authValue = lipgloss.NewStyle().Foreground(colorLight)
	authRule  = lipgloss.NewStyle().Foreground(colorFrame)
	authWarn  = lipgloss.NewStyle().Foreground(lipgloss.Color("215")).Bold(true)
)

var authLogin = cli.Command{
	Name:     "login",
	Usage:    "Sign in to Mercury in your browser",
	Category: "Auth",
	Flags: []cli.Flag{
		&cli.BoolFlag{
			Name:  "read-only",
			Usage: "Request a read-only session: it can read data and download statements, but cannot move money or change anything",
		},
	},
	Action: handleLogin,
}

var authLogout = cli.Command{
	Name:     "logout",
	Usage:    "Sign out and delete saved tokens",
	Category: "Auth",
	Action:   handleLogout,
}

var authStatus = cli.Command{
	Name:     "status",
	Usage:    "Show Mercury sign-in status per environment",
	Category: "Auth",
	Action:   handleStatus,
}

func customBaseURL(cmd *cli.Command) string {
	if baseURL := cmd.String("base-url"); baseURL != "" {
		return baseURL
	}
	return os.Getenv("MERCURY_BASE_URL")
}

// displayBaseURL returns only scheme://host so userinfo, paths, and query
// parameters in a custom base URL are never echoed to stderr or error output.
func displayBaseURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

func hasExplicitAPIKey(cmd *cli.Command) bool {
	return cmd.IsSet("api-key") || os.Getenv("MERCURY_API_KEY") != ""
}

func handleLogin(ctx context.Context, cmd *cli.Command) error {
	if baseURL := customBaseURL(cmd); baseURL != "" {
		if display := displayBaseURL(baseURL); display != "" {
			return fmt.Errorf("browser login is not supported with a custom base URL (%s); OAuth only supports production and sandbox. Use --api-key or MERCURY_API_KEY instead", display)
		}
		return fmt.Errorf("browser login is not supported with a custom base URL; OAuth only supports production and sandbox. Use --api-key or MERCURY_API_KEY instead")
	}
	environment := auth.ResolveEnvironment(cmd)
	config := auth.DefaultOAuthConfig(environment)
	scopes, access := auth.ReadWriteScopes, "read and write"
	if cmd.Bool("read-only") {
		scopes, access = auth.ReadOnlyScopes, "read-only"
	}

	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr, authDim.Render("  Opening browser to log in to Mercury")+authValue.Render(" ("+environment+")")+authDim.Render("..."))

	tokens, err := auth.Login(ctx, config, scopes)
	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	insecure, err := auth.SaveToken(environment, tokens)
	if err != nil {
		return fmt.Errorf("saving credentials: %w", err)
	}

	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr, authRule.Render("  ──── ")+authTitle.Render("Logged in")+authRule.Render(" ────"))
	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr, "  "+authDim.Render("  Environment  ")+authValue.Render(environment))
	fmt.Fprintln(os.Stderr, "  "+authDim.Render("  Access       ")+authValue.Render(access))
	fmt.Fprintln(os.Stderr, "  "+authDim.Render("  Expires      ")+authValue.Render(tokens.Expiry.Local().Format("Jan 02, 2006 3:04 PM")))
	if insecure {
		path, _ := auth.CredentialsPath()
		fmt.Fprintln(os.Stderr, "  "+authDim.Render("  Storage      ")+authWarn.Render("plaintext file")+authDim.Render(" — system keyring unavailable"))
		if path != "" {
			fmt.Fprintln(os.Stderr, "  "+authDim.Render("               "+path))
		}
	}
	fmt.Fprintln(os.Stderr)

	return nil
}

func handleLogout(ctx context.Context, cmd *cli.Command) error {
	environment := auth.ResolveEnvironment(cmd)

	if tokens, _ := auth.LoadToken(environment); tokens != nil {
		config := auth.DefaultOAuthConfig(environment)
		token, hint := tokens.RefreshToken, "refresh_token"
		if token == "" {
			token, hint = tokens.AccessToken, "access_token"
		}
		if token != "" {
			if err := auth.Revoke(ctx, config, token, hint); err != nil && cmd.Bool("debug") {
				fmt.Fprintln(os.Stderr, authDim.Render("  Warning: token revocation failed: "+err.Error()))
			}
		}
	}

	if err := auth.ClearToken(environment); err != nil {
		return fmt.Errorf("clearing credentials: %w", err)
	}

	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr, authDim.Render("  Logged out of Mercury")+authValue.Render(" ("+environment+")")+authDim.Render("."))
	fmt.Fprintln(os.Stderr)

	return nil
}

func envTokenStatus(tokens *auth.TokenSet) string {
	if tokens == nil {
		return "not logged in"
	}
	if tokens.IsExpired() {
		if tokens.RefreshToken != "" {
			return "expired (will auto-refresh)"
		}
		return "expired"
	}
	return "logged in, expires " + tokens.Expiry.Local().Format("Jan 02, 2006 3:04 PM")
}

func handleStatus(ctx context.Context, cmd *cli.Command) error {
	prod, err := auth.LoadToken("production")
	if err != nil {
		return fmt.Errorf("loading credentials: %w", err)
	}
	sandbox, err := auth.LoadToken("sandbox")
	if err != nil {
		return fmt.Errorf("loading credentials: %w", err)
	}

	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr, authRule.Render("  ──── ")+authTitle.Render("Authentication Status")+authRule.Render(" ────"))
	fmt.Fprintln(os.Stderr)

	if hasExplicitAPIKey(cmd) {
		fmt.Fprintln(os.Stderr, "  "+authDim.Render("  API Key      ")+authValue.Render("set (takes precedence)"))
	}
	if baseURL := customBaseURL(cmd); baseURL != "" {
		display := displayBaseURL(baseURL)
		if display == "" {
			display = "set"
		}
		fmt.Fprintln(os.Stderr, "  "+authDim.Render("  Base URL     ")+authValue.Render(display)+authDim.Render(" (saved OAuth sessions disabled)"))
	}

	fmt.Fprintln(os.Stderr, "  "+authDim.Render("  Production   ")+authValue.Render(envTokenStatus(prod)))
	fmt.Fprintln(os.Stderr, "  "+authDim.Render("  Sandbox      ")+authValue.Render(envTokenStatus(sandbox)))
	fmt.Fprintln(os.Stderr)

	return nil
}
