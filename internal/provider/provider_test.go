package provider

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/mediocregopher/radix/v4"
)

var protoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"redisdb": providerserver.NewProtocol6WithError(New("acctest")()),
}

var testClient radix.Client

func TestMain(m *testing.M) {
	if os.Getenv("TF_ACC") == "" {
		os.Exit(m.Run())
	}

	hostname := os.Getenv("REDISDB_HOSTNAME")
	port := os.Getenv("REDISDB_PORT")
	database := os.Getenv("REDISDB_DATABASE")

	cfg := radix.PoolConfig{
		Dialer: radix.Dialer{SelectDB: database},
	}

	client, err := cfg.New(context.Background(), "tcp", fmt.Sprintf("%s:%s", hostname, port))
	if err != nil {
		panic(err)
	}
	testClient = client

	os.Exit(m.Run())
}

func preCheck(t *testing.T) {
	for _, v := range []string{"REDISDB_HOSTNAME", "REDISDB_PORT", "REDISDB_DATABASE"} {
		if os.Getenv(v) == "" {
			t.Fatalf("`%s` must be set for acceptance tests!", v)
		}
	}
}

func seedRedis(command string, args ...string) {
	if err := testClient.Do(context.Background(), radix.Cmd(nil, command, args...)); err != nil {
		panic(err)
	}
}
