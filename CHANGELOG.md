# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2024-11-17

### Added
- Initial release of MeshMTU
- ICMP-based MTU discovery with binary search algorithm
- UDP-based MTU discovery as fallback option
- Auto mode that tries ICMP first, falls back to UDP
- Prometheus metrics exporter
- Built-in web dashboard for status monitoring
- Health check endpoint
- Configurable probe intervals and timeouts
- Support for multiple target hosts
- Concurrent probing with goroutine pools
- Graceful shutdown handling
- systemd service file
- Docker support with Dockerfile
- Docker Compose configuration
- Kubernetes DaemonSet example
- Prometheus configuration examples
- Alerting rules examples
- Comprehensive documentation
- Makefile for easy building
- Support for Linux, macOS, and Windows

### Metrics Exposed
- `network_mtu` - Current MTU value for each target
- `network_mtu_probe_success` - Probe success indicator
- `network_mtu_probe_duration_ms` - Probe duration in milliseconds
- `network_mtu_probe_total` - Total probe count by result

### Documentation
- README.md with full documentation
- QUICKSTART.md for quick setup
- Example configurations
- Deployment guides
- Troubleshooting section

## [Unreleased]

### Planned Features
- IPv6 support
- Service discovery (Consul, Kubernetes)
- Historical data persistence
- Advanced web UI with topology graph
- Distributed mesh mode (agent-to-agent probing)
- TLS support for web interface
- Authentication for web interface
- More probe methods (TCP-based)
- Configurable MTU ranges per target
- Automatic MTU optimization suggestions

[1.0.0]: https://github.com/onlypiglet/meshmtu/releases/tag/v1.0.0

