# GDNS

A lightweight DNS server written in Go. Answers A record queries for configured local records and forwards everything else to upstream resolvers.

## How it works

- Listens for DNS queries over UDP on port 5353
- Responds directly to A record queries that match local records
- Forwards all other queries to configured upstream DNS servers
- Returns NXDOMAIN if all upstreams fail

## Configuration

| Environment Variable | Required | Description |
|---|---|---|
| `UPSTREAM` | Yes | Comma-separated list of upstream DNS servers. Addresses without a port default to `:53`. |

**Example:** `UPSTREAM=8.8.8.8:53,1.1.1.1:53`

## Local records

Local records are hardcoded in `main.go`:

```go
var localRecords = map[string]string{
    "router.home.": "192.168.1.1",
}
```

## Running with Docker

### Build the image

```bash
docker build -t gdns .
```

### Run the container

```bash
docker run -e UPSTREAM=8.8.8.8:53,1.1.1.1:53 -p 5353:5353/udp gdns
```

### Test it

```bash
dig @127.0.0.1 -p 5353 google.com
```

## Running locally

Requires Go 1.25+.

```bash
UPSTREAM=8.8.8.8:53,1.1.1.1:53 go run .
```
