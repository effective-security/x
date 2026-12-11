package configloader_test

import (
	"fmt"
	"os"

	"github.com/effective-security/x/configloader"
)

func Example() {
	// all formats use `yaml` tags
	type Config struct {
		Environment string `yaml:"environment"`
		Name        string `yaml:"name"`
		LogDir      string `yaml:"log_dir"`
		DB          struct {
			URL      string `yaml:"url"`
			MaxConns int    `yaml:"max_conns"`
		} `yaml:"db"`
	}

	os.Setenv("EXAMPLE_LOGS", "/var/log")
	defer os.Unsetenv("EXAMPLE_LOGS")
	defer os.Unsetenv("EXAMPLE_CONFIG_DIR") // it's set by Load

	f, err := configloader.NewFactory(nil, []string{"testdata/example"}, "EXAMPLE_")
	if err != nil {
		fmt.Println(err)
		return
	}
	f.WithSecretProvider(secretMap{
		"orders-db#password": "pa$$w0rd",
	})
	f.WithOverride("prod.yaml")

	var cfg Config
	_, err = f.Load("config.toml", &cfg)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(cfg.Environment)
	fmt.Println(cfg.Name)
	fmt.Println(cfg.LogDir)
	fmt.Println(cfg.DB.URL)
	fmt.Println(cfg.DB.MaxConns)

	// Output:
	// prod
	// orders-prod
	// /var/log/orders
	// postgres://orders:pa$$w0rd@prod.db:5432/orders
	// 100
}
