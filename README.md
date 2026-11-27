# Practical Go apps

A collection of small Go exercises for learning and practice.

The whole repo is **one Go module**. Every directory below is its own
`package main`, so each exercise still builds and runs on its own.

## Running

Exercises with no data files can be run from the repo root:

```bash
go run ./concurrency
go run ./rate-limiter
```


## Checking the whole repo

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./...   
```
