package demo

import (
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type clients map[string]*sql.DB

// The host block does not identify a tenant database. The caller supplies a
// database name; main uses the maintenance DB just to demonstrate pool wiring.
func openHostClients(hosts map[string]hostConfig, database string) (clients, error) {
	opened := make(clients, len(hosts))
	for _, name := range sortedNames(hosts) {
		host := hosts[name]
		dsn := url.URL{
			Scheme:   "postgres",
			User:     url.UserPassword(host.Username, host.Password),
			Host:     net.JoinHostPort(host.Host, strconv.Itoa(int(host.Port))),
			Path:     "/" + database,
			RawQuery: "sslmode=verify-full",
		}

		// sql.Open constructs the pool without contacting the sample hosts.
		db, err := sql.Open("pgx", dsn.String())
		if err != nil {
			// Driver parse errors can contain the connection string.
			return nil, errors.Join(fmt.Errorf("host %s: could not initialize PostgreSQL pool", name), opened.close())
		}
		db.SetMaxOpenConns(host.MaxConns)
		opened[name] = db
	}
	return opened, nil
}

func (c clients) close() error {
	var err error
	for name, db := range c {
		if db.Close() != nil {
			err = errors.Join(err, fmt.Errorf("host %s: could not close pool", name))
		}
	}
	return err
}
