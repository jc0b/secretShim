package main

type Config struct {
	SecretPaths    []string          `yaml:"secretPaths"`
	SecretMappings map[string]string `yaml:"mappings"`
	StrictMode     bool
}

type SecretShim struct {
	Configuration Config
	Cmd           []string
	Envs          []string
	EnvMap        map[string]string
}
