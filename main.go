package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
)

const defaultConfigFilePath = "/opt/secretshim/config.yaml"

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: secretshim [command] [args]")
	}
	configFilePath := os.Getenv("SECRETSHIM_CONFIG_FILE")
	if configFilePath == "" {
		configFilePath = defaultConfigFilePath
	}
	shim := SecretShim{}
	strictMode := os.Getenv("SECRETSHIM_STRICT_MODE")
	if strings.ToLower(strictMode) == "true" {
		shim.Configuration.StrictMode = true
	}
	shim.LoadConfig(configFilePath)
	shim.LoadEnvs()
	shim.LoadAliases()

	shim.Cmd = os.Args[1:]
	myTestCommand := exec.Cmd{
		Env:    shim.Envs,
		Path:   shim.Cmd[0],
		Args:   shim.Cmd[1:],
		Stderr: os.Stderr,
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
	}
	myTestCommand.Run()
}

func (shim *SecretShim) LoadEnvs() {
	shim.EnvMap = make(map[string]string)
	for _, secretFile := range shim.Configuration.SecretPaths {
		fp, err := os.Open(secretFile)
		if err != nil {
			log.Fatal(err)
		}
		defer fp.Close()

		scanner := bufio.NewScanner(fp)
		for scanner.Scan() {
			line := scanner.Text()
			keyVal := strings.Split(line, "=")
			//load them into a map to make aliasing easier later
			shim.EnvMap[keyVal[0]] = strings.Join(keyVal[1:], "=")
		}

		if err = scanner.Err(); err != nil {
			panic(err)
		}
	}
	//load them out of the map
	for key, value := range shim.EnvMap {
		shim.Envs = append(shim.Envs, fmt.Sprintf("%s=%s", key, value))
	}
	existingEnv := os.Environ()
	shim.Envs = append(shim.Envs, existingEnv...)
}

func (shim *SecretShim) LoadAliases() {
	for alias, dest := range shim.Configuration.SecretMappings {
		if os.Getenv(dest) != "" {
			aliasString := alias + "=" + os.Getenv(dest)
			shim.Envs = append(shim.Envs, aliasString)
		} else if shim.EnvMap[dest] != "" {
			shim.Envs = append(shim.Envs, fmt.Sprintf("%s=%s", alias, shim.EnvMap[dest]))
		}

		if os.Getenv(dest) == "" && shim.EnvMap[dest] == "" && shim.Configuration.StrictMode {
			log.Fatalf("Tried to alias %s to non-existent environment variable %s", alias, dest)
		}
	}
}
