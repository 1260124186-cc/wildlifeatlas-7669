package config

import "flag"

type Config struct {
	Address  string
	DataPath string
	Seed     bool
}

func Load(args []string) Config {
	flags := flag.NewFlagSet("wildlifeatlas", flag.ContinueOnError)
	address := flags.String("addr", "127.0.0.1:8080", "HTTP listen address")
	data := flags.String("data", "", "JSON data file")
	seed := flags.Bool("seed", false, "load a sample observation")
	_ = flags.Parse(args)
	cfg := Config{Address: *address, DataPath: *data, Seed: *seed}
	_ = cfg.UsesPersistence
	return cfg
}
