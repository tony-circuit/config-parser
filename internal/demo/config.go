package demo

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sethvargo/go-envconfig/v2"
)

type registryConfig struct {
	AdditionalHosts []string `env:"DB_HOSTS"`
	DefaultHost     defaults `env:",prefix=DEFAULT_DB_HOST_"`
	DefaultInstance defaults `env:",prefix=DEFAULT_DB_INSTANCE_"`

	hosts     map[string]hostConfig
	instances map[string]instanceConfig
}

type defaults struct {
	Circuit  string `env:"CIRCUIT,required"`
	AppLayer string `env:"APP_LAYER,required"`
	Org      string `env:"ORG,required"`
}

type hostConfig struct {
	Host     string `env:"HOST,required"`
	Port     uint16 `env:"PORT,required"`
	Username string `env:"USERNAME,required"`
	Password string `env:"PASSWORD,required"`
	MaxConns int    `env:"MAX_CONNS,required"`
}

type instanceConfig struct {
	Circuit  endpointConfig `env:",prefix=CIRCUIT_"`
	AppLayer endpointConfig `env:",prefix=APP_LAYER_"`
	Org      endpointConfig `env:",prefix=ORG_"`
}

type endpointConfig struct {
	Host string `env:"HOST"`
	Port uint16 `env:"PORT"`
}

// Restrict names to kebab-case so app-layer-1 <-> APP_LAYER_1 is unambiguous.
var hostNamePattern = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
var instanceKeyPattern = regexp.MustCompile(`^DB_INSTANCE_([A-Z][A-Z0-9]*(?:_[A-Z0-9]+)*)_(APP_LAYER|CIRCUIT|ORG)_(HOST|PORT)$`)

func loadRegistry(ctx context.Context, values map[string]string) (registryConfig, error) {
	var cfg registryConfig
	lookup := envconfig.MapLookuper(values)
	if err := decode(ctx, lookup, &cfg); err != nil {
		return cfg, err
	}

	// These two built-in names come from the example; the demo does not own
	// their connections or pretend to know their connection settings.
	builtIn := map[string]bool{"circuit-default": true, "org-default": true}
	cfg.hosts = make(map[string]hostConfig, len(cfg.AdditionalHosts))
	for _, name := range cfg.AdditionalHosts {
		if !hostNamePattern.MatchString(name) {
			return cfg, fmt.Errorf("DB_HOSTS: invalid host name %q (expected lowercase kebab-case)", name)
		}
		if _, exists := cfg.hosts[name]; exists || builtIn[name] {
			return cfg, fmt.Errorf("DB_HOSTS: duplicate or built-in host %q", name)
		}
		prefix := "DB_HOST_" + envName(name) + "_"
		var host hostConfig
		if err := decode(ctx, envconfig.PrefixLookuper(prefix, lookup), &host); err != nil {
			return cfg, fmt.Errorf("host %s: %w", name, err)
		}
		if strings.TrimSpace(host.Host) == "" || host.Port == 0 || strings.TrimSpace(host.Username) == "" || host.Password == "" || host.MaxConns <= 0 {
			return cfg, fmt.Errorf("%s requires a host, positive port, credentials and positive MAX_CONNS", prefix)
		}
		cfg.hosts[name] = host
	}

	// Discover named instances from their endpoint keys, independently of
	// DB_HOSTS and the default instance selections.
	cfg.instances = make(map[string]instanceConfig)
	for key := range values {
		match := instanceKeyPattern.FindStringSubmatch(key)
		if match != nil {
			name := strings.ReplaceAll(strings.ToLower(match[1]), "_", "-")
			cfg.instances[name] = instanceConfig{}
		}
	}
	for _, name := range sortedNames(cfg.instances) {
		prefix := "DB_INSTANCE_" + envName(name) + "_"
		var instance instanceConfig
		if err := decode(ctx, envconfig.PrefixLookuper(prefix, lookup), &instance); err != nil {
			return cfg, fmt.Errorf("instance %s: %w", name, err)
		}
		for _, realm := range []string{"CIRCUIT", "APP_LAYER", "ORG"} {
			endpoint := instance.endpoint(realm)
			_, hasHost := values[prefix+realm+"_HOST"]
			_, hasPort := values[prefix+realm+"_PORT"]
			if (hasHost || hasPort) && !endpoint.complete() {
				return cfg, fmt.Errorf("%s%s_ requires both HOST and a positive PORT", prefix, realm)
			}
		}
		cfg.instances[name] = instance
	}

	for _, entry := range []struct{ realm, host, instance string }{
		{"CIRCUIT", cfg.DefaultHost.Circuit, cfg.DefaultInstance.Circuit},
		{"APP_LAYER", cfg.DefaultHost.AppLayer, cfg.DefaultInstance.AppLayer},
		{"ORG", cfg.DefaultHost.Org, cfg.DefaultInstance.Org},
	} {
		if _, ok := cfg.hosts[entry.host]; !ok && !builtIn[entry.host] {
			return cfg, fmt.Errorf("DEFAULT_DB_HOST_%s: unknown host %q", entry.realm, entry.host)
		}
		if !cfg.instances[entry.instance].endpoint(entry.realm).complete() {
			return cfg, fmt.Errorf("DEFAULT_DB_INSTANCE_%s: no %s endpoint on instance %q", entry.realm, entry.realm, entry.instance)
		}
	}
	return cfg, nil
}

func (i instanceConfig) endpoint(realm string) endpointConfig {
	switch realm {
	case "CIRCUIT":
		return i.Circuit
	case "APP_LAYER":
		return i.AppLayer
	case "ORG":
		return i.Org
	default:
		return endpointConfig{}
	}
}

func (e endpointConfig) complete() bool {
	return strings.TrimSpace(e.Host) != "" && e.Port != 0
}

func envName(name string) string {
	return strings.ReplaceAll(strings.ToUpper(name), "-", "_")
}

func sortedNames[V any](entries map[string]V) []string {
	names := make([]string, 0, len(entries))
	for name := range entries {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func decode(ctx context.Context, lookup envconfig.Lookuper, target any) error {
	return envconfig.ProcessWith(ctx, &envconfig.Config{Target: target, Lookuper: lookup})
}
