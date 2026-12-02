package demo

import (
	"context"
	"errors"
	"fmt"
)

func Run(ctx context.Context, values map[string]string) (err error) {
	cfg, err := loadRegistry(ctx, values)
	if err != nil {
		return err
	}
	registry, err := openHostClients(cfg.hosts, "postgres")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, registry.close()) }()

	for _, name := range sortedNames(registry) {
		fmt.Printf("pool configured: %s (max_conns=%d; not connected)\n", name, registry[name].Stats().MaxOpenConnections)
	}
	for _, name := range sortedNames(cfg.instances) {
		instance := cfg.instances[name]
		for _, realm := range []string{"CIRCUIT", "APP_LAYER", "ORG"} {
			if endpoint := instance.endpoint(realm); endpoint.complete() {
				fmt.Printf("instance endpoint: %s / %s -> %s:%d\n", name, realm, endpoint.Host, endpoint.Port)
			}
		}
	}
	fmt.Printf("default hosts:     circuit=%s app-layer=%s org=%s\n", cfg.DefaultHost.Circuit, cfg.DefaultHost.AppLayer, cfg.DefaultHost.Org)
	fmt.Printf("default instances: circuit=%s app-layer=%s org=%s\n", cfg.DefaultInstance.Circuit, cfg.DefaultInstance.AppLayer, cfg.DefaultInstance.Org)
	return nil
}
