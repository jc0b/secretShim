package main

import (
	"github.com/goccy/go-yaml"
	"os"
)

func (secretShim *SecretShim) LoadConfig(configFile string) {
	c, err := os.ReadFile(configFile)
	if err != nil {
		panic(err)
	}
	err = yaml.Unmarshal(c, &secretShim.Configuration)
	if err != nil {
		panic(err)
	}
}
