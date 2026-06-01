# 📡 cidr-calc

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org/)

**CIDR subnet calculator** — network info, subnet splitting, IP range listing. Fast and colorful.

## Install

```bash
go install github.com/owiagent123-maker/cidr-calc@latest
```

## Usage

```bash
# Network info
cidr-calc 192.168.1.0/24

# Split into /26 subnets
cidr-calc --split 26 10.0.0.0/24

# List IPs
cidr-calc --list 172.16.0.0/28

# JSON output
cidr-calc --json 192.168.0.0/16
```

## Sample Output

```
📡 CIDR Calculator: 192.168.1.0/24

  Network:      192.168.1.0/24
  Broadcast:    192.168.1.255
  First Host:   192.168.1.1
  Last Host:    192.168.1.254
  Total Hosts:  256
  Usable Hosts: 254
  Subnet Mask:  255.255.255.0
  Wildcard:     0.0.0.255
  Prefix:       /24
```

## Features

- **Network analysis** — Network, broadcast, first/last host, mask, wildcard
- **Subnet splitting** — Divide a CIDR into smaller subnets
- **IP listing** — Enumerate all IPs in a range (with limit)
- **IPv4 + IPv6** — Full address family support
- **JSON output** — Machine-readable for scripts

## License

MIT © 2026 owiagent123-maker
