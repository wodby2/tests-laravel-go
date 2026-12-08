package bootstrap

import (
	"encoding/json"
	"net/url"
	"os"
	"strings"

	"go.laravel.com/config"
)

// wodbyProxies lists the networks of Wodby's ingress, which terminates HTTPS and passes the
// visitor's address and scheme in X-Forwarded-* headers. Kubernetes pods talk over private
// networks, so the application trusts those. TRUSTED_PROXIES, a comma-separated list of
// addresses or networks, replaces the list. Outside Wodby, the list is left to the application.
func wodbyProxies() []string {
	if list := strings.TrimSpace(os.Getenv("TRUSTED_PROXIES")); list != "" {
		return strings.Split(list, ",")
	}
	if os.Getenv("WODBY_APP_SERVICE_NAME") == "" {
		return nil
	}

	return []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "100.64.0.0/10", "fc00::/7"}
}

// wodbyHosts lists the hosts a Wodby environment answers on: its routes and custom domains,
// which Wodby passes in WODBY_HOSTS as a JSON array, the service's own name inside the
// environment, and APP_URL's host. Outside Wodby it returns nil, which keeps Laravel's default
// of APP_URL's host and its subdomains.
func wodbyHosts(cfg *config.Config) []string {
	service := os.Getenv("WODBY_APP_SERVICE_NAME")
	if service == "" {
		return nil
	}

	var hosts []string
	if raw := os.Getenv("WODBY_HOSTS"); raw != "" {
		_ = json.Unmarshal([]byte(raw), &hosts)
	}
	hosts = append(hosts, service)
	if parsed, err := url.Parse(cfg.App.URL); err == nil && parsed.Hostname() != "" {
		hosts = append(hosts, parsed.Hostname())
	}

	return hosts
}

// wodbyDatabase drops a DB_CONNECTION that names no database connection when Wodby runs the
// application. Wodby's database link sets DB_CONNECTION to the database driver, such as pgsql or
// mysql, the way PHP Laravel names its connections; Laravel Go reads it as the name of a connection
// in cfg.Database.Connections and refuses to start when there is none. Without it, the application
// connects with DATABASE_URL, which the link sets too.
func wodbyDatabase(cfg *config.Config) {
	if os.Getenv("WODBY_APP_SERVICE_NAME") == "" || cfg.Database.Default == "" {
		return
	}
	if _, ok := cfg.Database.Connections[cfg.Database.Default]; !ok {
		cfg.Database.Default = ""
	}
}
