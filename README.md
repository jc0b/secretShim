# secretShim
A Golang binary for if you need to load injected secrets in a Kubernetes pod, but you want to use distroless.

> [!NOTE]
> I wrote this primarily because I was dealing with distroless the other week, and wanted to see if you could write a Golang entrypoint script and not copy a shell in to your image.
> There may be rough edges - it's just an experiment.

## Why?
Distroless images don't (typically) include a shell, which makes running an entrypoint script that `source`s them a bit of a pain.

## How?
Create a config file like this:
```yaml
---
secretPaths:
  - ./secrets1
  - ./secrets2
mappings:
  MY_TEST_ALIAS: SHELL
  MY_NEXT_TEST_ALIAS: MY_TEST_VAR
```

Then, run secretShim: `secretShim <program> <args>`

By default, secretShim will go looking in `/opt/secretshim/config.yaml`, but you can adjust this with the `SECRETSHIM_CONFIG_FILE` environment variable.
You could use e.g. a ConfigMap to inject the configuration into your pod.

secretShim will then go ahead and parse all the envvars out of these files, and add them into the execution context of the program you have passed to it.
You can additionally use the `mappings` field to create new envvars from existing ones.
This may be useful if injected secret envvars have a standardized format, that doesn't match the format your application may expect.

## What else?
You can also set `SECRETSHIM_STRICT_MODE=true`.
In this mode, if you try and map an alias to a non-existent envvar, secretShim will error and exit.
This is just additional functionality for if you want to make sure that you don't end up with empty envvars in places you don't expect.