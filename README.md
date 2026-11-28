# Directory Structure

- cmd/api:

## Test

```sh
curl -s http://localhost:4000/v1/healthcheck | jq 
curl -s -X POST http://localhost:4000/v1/movies # text 
```

## How to run

```sh
go run ./cmd/api
go run ./cmd/api/\*
cd into and go run \*
```
