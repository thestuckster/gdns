# GDNS

A lightweight DNS server written in Go with a web UI for managing local records. Answers A record queries for configured local records and forwards everything else to upstream resolvers.

## How it works

- Listens for DNS queries over UDP (default port `8053`)
- Responds directly to A record queries that match local records stored in SQLite
- Forwards all other queries to configured upstream DNS servers
- Returns NXDOMAIN if all upstreams fail
- Serves a web UI for managing records (default port `8080`)

## Configuration

All configuration is done via environment variables.

| Variable | Required | Default | Description |
|---|---|---|---|
| `UPSTREAM` | Yes | — | Comma-separated upstream DNS servers. Addresses without a port default to `:53`. |
| `PORT` | No | `8053` | UDP port the DNS server listens on. |
| `WEB_PORT` | No | `8080` | TCP port the web UI listens on. |

### DNS port: 8053 vs 53

By default GDNS listens on port **8053**, which is an unprivileged port and works without elevated permissions — good for local development and testing.

For production use you'll want port **53** (the standard DNS port), but binding to ports below 1024 requires root/sudo on most systems:

```bash
# Local development — no sudo needed
PORT=8053 UPSTREAM=8.8.8.8 go run .

# Production — requires sudo (or CAP_NET_BIND_SERVICE on Linux)
sudo PORT=53 UPSTREAM=8.8.8.8 go run .
```

## Running locally

Requires Go 1.25+.

```bash
UPSTREAM=8.8.8.8,1.1.1.1 go run .
```

The DNS server and web UI start together. Open `http://localhost:8080` to manage records.

To use non-default ports:

```bash
PORT=53 WEB_PORT=9000 UPSTREAM=8.8.8.8,1.1.1.1 go run .
```

## Running with Docker

### Build the image

```bash
docker build -t gdns .
```

### Run the container

```bash
docker run \
  -e UPSTREAM=8.8.8.8,1.1.1.1 \
  -p 8053:8053/udp \
  -p 8080:8080 \
  gdns
```

To use the standard DNS port inside the container:

```bash
docker run \
  -e UPSTREAM=8.8.8.8,1.1.1.1 \
  -e PORT=53 \
  -p 53:53/udp \
  -p 8080:8080 \
  gdns
```

### Known issue: UDP port forwarding in Docker

`dig` queries sent to the container are currently not forwarded correctly — Docker's UDP port mapping appears to drop or not route the packets as expected, so DNS queries never reach the server inside the container. The web UI (TCP) works fine, but DNS resolution via Docker does not.

**The recommended approach is to build and run the binary directly:**

```bash
go build -o gdns .
UPSTREAM=8.8.8.8,1.1.1.1 ./gdns
```

This works reliably and avoids the Docker networking issue entirely. The Docker setup remains in this repo for reference and may be revisited once the UDP forwarding problem is diagnosed.

### Test DNS resolution (local binary only)

```bash
# Test a local record
dig @127.0.0.1 -p 8053 router.home.

# Test upstream forwarding
dig @127.0.0.1 -p 8053 google.com
```

## Web UI

Open `http://localhost:8080` (or whatever `WEB_PORT` is set to) to add, edit, and delete local DNS records without restarting the server.

![frontend](docs/frontend.png)

### Tip: add the server itself to its own records

If you're running GDNS on a machine with a stable IP or hostname, it's a good idea to add an entry pointing to the web UI so you can reach it by name rather than by IP. For example, if the server's IP is `192.168.1.10`:

| Hostname | IP |
|---|---|
| `gdns.home.` | `192.168.1.10` |

That way any device using GDNS as its DNS resolver can reach the management UI at `http://gdns.home:8080` instead of needing to remember the IP address.

## Local records

Records are stored in `gdns.db` (SQLite) in the same directory as the binary. The database is created automatically on first run.
