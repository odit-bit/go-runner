## About

CLI app for ci/cd.

---

## How

This is automation (ci/cd) uses Go with the Docker SDK to create isolated environments for running build and test steps defined in a YAML file.

- clone the project
- download the image
- running command
- repeat

## Pre-requisited

- Docker installed in host
- Git installed in host

## QuickStart

Define step inside yaml file, see `def.yaml` for example.

```
go run ./main run github.com/myRepo/myProject -f "<path-to-def.yaml>"
```

that's it.
