# Realm Database Registry config demo

[`.env.test`](.env.test) shows a proposed deployment config for the **Realm Database Registry**, grouped into three sections: connection hosts, named instance endpoints, and defaults by realm. `app-layer-1` is the app-layer default; `acme-1` and `acme-2` show how to configure separate customer instances without adding hosts to `DB_HOSTS`.

From this directory (Go 1.25.14 or newer):

```sh
go run main.go
```

The demo loads `.env.test` automatically. Environment variables already set in the shell override file values. No database server or secrets are needed.

```text
pool configured: app-layer-1 (max_conns=200; not connected)
…
instance endpoint: acme-2 / APP_LAYER -> acme-2.example.invalid:1234
…
instance endpoint: circuit-1 / APP_LAYER -> 1.2.3.4:1234
…
default hosts:     circuit=circuit-default app-layer=app-layer-1 org=org-default
default instances: circuit=circuit-1 app-layer=app-layer-1 org=org-1
```

## Walk through the struct tags

Start in [`internal/demo/config.go`](internal/demo/config.go):

| Env variables | Go config | What they mean |
| --- | --- | --- |
| `DB_HOSTS` | `registryConfig.AdditionalHosts` | Comma-separated names of **additional** hosts, not built-ins |
| `DB_HOST_APP_LAYER_1_*` | `hostConfig` | One host's address, credentials, and per-replica connection budget |
| `DB_INSTANCE_CIRCUIT_1_APP_LAYER_*` | `instanceConfig.AppLayer` | The address of the `circuit-1` app-layer endpoint |
| `DEFAULT_DB_HOST_*` | `registryConfig.DefaultHost` | Host defaults for placing new tenants |
| `DEFAULT_DB_INSTANCE_*` | `registryConfig.DefaultInstance` | Which named instance endpoint to use for each realm when none is selected |

The app turns `app-layer-1` into `APP_LAYER_1` and passes `DB_HOST_APP_LAYER_1_` to `envconfig.PrefixLookuper`. The library then parses the `hostConfig` tags, including the numeric `PORT` and `MAX_CONNS`. For named instance endpoints, the dynamic `DB_INSTANCE_<NAME>_` prefix combines with a nested tag such as `env:",prefix=APP_LAYER_"`; the `HOST` field reads `DB_INSTANCE_CIRCUIT_1_APP_LAYER_HOST`.

**Try it live:** change `DEFAULT_DB_INSTANCE_APP_LAYER` to `circuit-1` and rerun. The default instance changes, both endpoints stay configured, and `DEFAULT_DB_HOST_APP_LAYER` stays `app-layer-1`.

## Look up a client by instance and realm

Use the instance name (`acme-2`), not its environment-variable spelling (`ACME_2`), and specify which realm you need. For example, an application could expose this API:

```go
// Proposed API; not implemented by this demo.
db, err := registry.ClientForInstance(ctx, "acme-2", AppLayer)
```

That selects `DB_INSTANCE_ACME_2_APP_LAYER_HOST` and `DB_INSTANCE_ACME_2_APP_LAYER_PORT`, which resolve to `acme-2.example.invalid:1234` in `.env.test`. The demo resolves the address only; opening or reusing a connection pool also requires the database name and credentials, supplied separately.

Use `DEFAULT_DB_INSTANCE_APP_LAYER` only when no instance was specified. If the caller explicitly requests an unknown instance or a realm it doesn't have, return an error rather than connecting to the default database.

## Naming decisions to discuss

- `DEFAULT_DB_HOST_*` selects a connection host for new tenant placement. `DEFAULT_DB_INSTANCE_*` selects a named endpoint. The two can use the same name but refer to different config groups. If we want the distinction in the names themselves, consider `NEW_TENANT_DB_HOST_*` and `DEFAULT_DB_ENDPOINT_INSTANCE_*`.
- `DB_HOSTS` is an explicit list. Named instances are discovered from `DB_INSTANCE_*_{CIRCUIT,APP_LAYER,ORG}_{HOST,PORT}`, independently of both `DB_HOSTS` and the defaults. An explicit `DB_INSTANCES` list would make the configured set easier to audit, at the cost of another list to maintain.

[`internal/demo/clients.go`](internal/demo/clients.go) configures a lazy PostgreSQL pool for each additional host. The example doesn't provide a tenant database name, so the demo uses `postgres` to illustrate construction and does not ping or query it. Built-in hosts are recognized by name but are not wired up, instance endpoints are parsed but not opened, and the demo does not implement tenant placement. Real host addresses and credentials would come from the Crossplane and ESO secrets described in the example.

## Verify

```sh
go test ./...
go vet ./...
```
