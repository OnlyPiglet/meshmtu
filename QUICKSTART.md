# Quick Start Guide

Get MeshMTU up and running in 5 minutes!

## Step 1: Build

```bash
# Clone the repository
git clone https://github.com/onlypiglet/meshmtu.git
cd meshmtu

# Build the binary
make build
```

## Step 2: Configure

Create or edit `config.yaml`:

```bash
cp config.yaml.example config.yaml
```

Edit the targets section:

```yaml
targets:
  - host: 8.8.8.8
    name: google-dns
  
  - host: 1.1.1.1
    name: cloudflare-dns
```

## Step 3: Run

```bash
# Run with sudo (required for ICMP)
sudo ./meshmtu -config config.yaml

# Or use UDP mode (no sudo required)
# Edit config.yaml: probe_method: udp
./meshmtu -config config.yaml
```

## Step 4: View Results

Open your browser:

- **Dashboard**: http://localhost:9100/
- **Metrics**: http://localhost:9100/metrics

## Step 5: Add to Prometheus

Add to your `prometheus.yml`:

```yaml
scrape_configs:
  - job_name: 'meshmtu'
    static_configs:
      - targets: ['localhost:9100']
```

Restart Prometheus and query:

```promql
network_mtu
```

## Example Queries

```promql
# Current MTU values
network_mtu

# MTU for specific target
network_mtu{target_name="google-dns"}

# Probe success rate
rate(network_mtu_probe_total{result="success"}[5m]) / rate(network_mtu_probe_total[5m])

# Average probe duration
avg(network_mtu_probe_duration_ms) by (target_name)
```

## Troubleshooting

### "Permission denied"

```bash
# Option 1: Run with sudo
sudo ./meshmtu -config config.yaml

# Option 2: Add capability (Linux only)
sudo setcap cap_net_raw+ep ./meshmtu
./meshmtu -config config.yaml

# Option 3: Use UDP mode
# Edit config.yaml: probe_method: udp
./meshmtu -config config.yaml
```

### Targets not responding

1. Check network connectivity: `ping <target>`
2. Verify firewall rules
3. Increase timeout in config.yaml: `probe_timeout: 10s`

## Next Steps

- [Full Documentation](README.md)
- [Deployment Guide](README.md#deployment-examples)
- [Prometheus Alerts](deploy/meshmtu_alerts.yml)
- [Docker Deployment](deploy/docker-compose.yml)

