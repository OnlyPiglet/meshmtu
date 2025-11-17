# MeshMTU

A high-performance MTU (Maximum Transmission Unit) probe exporter for Prometheus, written in Go. MeshMTU continuously monitors the path MTU to multiple targets and exposes the results as Prometheus metrics.

## Features

- 🚀 **High Performance**: Efficient concurrent probing with configurable intervals
- 🔍 **Multiple Probe Methods**: 
  - ICMP (ping-based, most accurate)
  - UDP (fallback option when ICMP is restricted)
  - Auto mode (tries ICMP first, falls back to UDP)
- 📊 **Prometheus Metrics**: Native Prometheus exporter with detailed metrics
- 🌐 **Web Interface**: Built-in status dashboard
- ⚙️ **Easy Configuration**: Simple YAML configuration
- 🔄 **Path MTU Discovery**: Uses binary search algorithm for accurate MTU detection
- 🏥 **Health Checks**: Built-in health check endpoint

## Metrics Exposed

MeshMTU exports the following Prometheus metrics:

```promql
# Current MTU value for each target
network_mtu{source="hostname", target="ip", target_name="name"} 1500

# Probe success indicator (1 = success, 0 = failure)
network_mtu_probe_success{source="hostname", target="ip", target_name="name"} 1

# Probe duration in milliseconds
network_mtu_probe_duration_ms{source="hostname", target="ip", target_name="name"} 15.2

# Total probe count by result
network_mtu_probe_total{source="hostname", target="ip", target_name="name", result="success"} 42
```

## Quick Start

### Prerequisites

- Go 1.21 or later (for building from source)
- Root/Administrator privileges (required for ICMP probing)
- Linux, macOS, or Windows

### Installation

#### From Source

```bash
# Clone the repository
git clone https://github.com/onlypiglet/meshmtu.git
cd meshmtu

# Build
go build -o meshmtu cmd/meshmtu/main.go

# Or use the provided Makefile
make build
```

#### Download Binary

Download pre-built binaries from the [Releases](https://github.com/onlypiglet/meshmtu/releases) page.

### Configuration

Create a `config.yaml` file:

```yaml
# HTTP server listen address
listen: :9100

# How often to probe targets
probe_interval: 30s

# Probe method: icmp, udp, or auto
probe_method: icmp

# Timeout for each probe attempt
probe_timeout: 5s

# Target hosts to probe
targets:
  - host: 192.168.1.10
    name: node1
  
  - host: 192.168.1.20
    name: node2
  
  - host: example.com
    name: gateway
```

### Running

#### Linux (with systemd)

```bash
# Copy the binary
sudo cp meshmtu /usr/local/bin/

# Copy the config
sudo mkdir -p /etc/meshmtu
sudo cp config.yaml /etc/meshmtu/

# Copy the systemd service file
sudo cp deploy/meshmtu.service /etc/systemd/system/

# Enable and start
sudo systemctl daemon-reload
sudo systemctl enable meshmtu
sudo systemctl start meshmtu

# Check status
sudo systemctl status meshmtu
```

#### Docker

```bash
# Build the image
docker build -t meshmtu:latest .

# Run with your config
docker run -d \
  --name meshmtu \
  --cap-add=NET_RAW \
  -p 9100:9100 \
  -v $(pwd)/config.yaml:/config.yaml \
  meshmtu:latest
```

#### Manual

```bash
# ICMP requires root privileges
sudo ./meshmtu -config config.yaml

# Or use UDP method (no root required)
./meshmtu -config config.yaml  # with probe_method: udp in config
```

## Usage

### Command Line Options

```bash
meshmtu [options]

Options:
  -config string
        Path to configuration file (default "config.yaml")
  -version
        Show version information
```

### Endpoints

- `http://localhost:9100/` - Status dashboard
- `http://localhost:9100/metrics` - Prometheus metrics
- `http://localhost:9100/health` - Health check

### Prometheus Configuration

Add the following to your `prometheus.yml`:

```yaml
scrape_configs:
  - job_name: 'meshmtu'
    static_configs:
      - targets: ['localhost:9100']
        labels:
          service: 'mtu-monitor'
```

### Grafana Dashboard

Example Grafana queries:

```promql
# Current MTU values
network_mtu

# MTU over time
network_mtu{target_name="gateway"}

# Probe success rate
rate(network_mtu_probe_total{result="success"}[5m]) / rate(network_mtu_probe_total[5m])

# Average probe duration
avg(network_mtu_probe_duration_ms) by (target_name)
```

## Architecture

MeshMTU uses a binary search algorithm to efficiently discover the path MTU:

1. Start with maximum MTU (1500 bytes for Ethernet)
2. Send ICMP Echo Request or UDP packet with Don't Fragment (DF) flag
3. If packet is too large, receive "Fragmentation Needed" ICMP error
4. Use binary search to find the maximum MTU that successfully reaches the target
5. Report the discovered MTU to Prometheus

```
┌─────────────┐
│   Config    │
└──────┬──────┘
       │
       v
┌──────────────┐      ┌──────────────┐
│ Coordinator  │─────>│   Probers    │
│              │      │ (ICMP/UDP)   │
└──────┬───────┘      └──────────────┘
       │
       v
┌──────────────┐      ┌──────────────┐
│   Metrics    │─────>│ HTTP Server  │
│ (Prometheus) │      │ (/metrics)   │
└──────────────┘      └──────────────┘
```

## Deployment Examples

### systemd Service

See `deploy/meshmtu.service`:

```ini
[Unit]
Description=MeshMTU - MTU Probe Exporter
After=network.target

[Service]
Type=simple
User=root
ExecStart=/usr/local/bin/meshmtu -config /etc/meshmtu/config.yaml
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

### Docker Compose

```yaml
version: '3.8'
services:
  meshmtu:
    image: meshmtu:latest
    container_name: meshmtu
    cap_add:
      - NET_RAW
    ports:
      - "9100:9100"
    volumes:
      - ./config.yaml:/config.yaml
    restart: unless-stopped
```

### Kubernetes

```yaml
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: meshmtu
  namespace: monitoring
spec:
  selector:
    matchLabels:
      app: meshmtu
  template:
    metadata:
      labels:
        app: meshmtu
    spec:
      hostNetwork: true
      containers:
      - name: meshmtu
        image: meshmtu:latest
        securityContext:
          capabilities:
            add:
            - NET_RAW
        ports:
        - containerPort: 9100
        volumeMounts:
        - name: config
          mountPath: /config.yaml
          subPath: config.yaml
      volumes:
      - name: config
        configMap:
          name: meshmtu-config
```

## Troubleshooting

### "Permission denied" or "operation not permitted"

ICMP probing requires raw socket access. Run with root privileges:

```bash
sudo ./meshmtu -config config.yaml
```

Or use capabilities on Linux:

```bash
sudo setcap cap_net_raw+ep ./meshmtu
./meshmtu -config config.yaml
```

Or switch to UDP mode in `config.yaml`:

```yaml
probe_method: udp
```

### Probes timing out

- Check network connectivity to targets
- Increase `probe_timeout` in config
- Verify firewall rules allow ICMP/UDP traffic
- Try UDP mode if ICMP is blocked

### MTU values seem incorrect

- Verify target hosts are reachable
- Check for intermediate firewalls that might be altering packets
- Try manual MTU discovery with `ping` or `tracepath`:
  ```bash
  # Linux
  tracepath example.com
  
  # macOS/Linux
  ping -M do -s 1472 example.com  # 1472 + 28 (IP+ICMP) = 1500
  ```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

MIT License - see [LICENSE](LICENSE) file for details.

## Acknowledgments

Inspired by [meshping](https://github.com/Svedrin/meshping) by Michael Ziegler.

## See Also

- [Prometheus](https://prometheus.io/)
- [Grafana](https://grafana.com/)
- [Path MTU Discovery (RFC 1191)](https://tools.ietf.org/html/rfc1191)
