# Requirements Document

## Introduction

The Cloudflare Edge Accelerator is a Go-based daemon service that automatically optimizes access to Cloudflare-hosted domains by discovering and maintaining the fastest Cloudflare edge IP addresses. The tool periodically tests available Cloudflare IPs, selects the optimal one, and updates the system's `/etc/hosts` file to redirect configured domains to the fastest endpoint. This provides transparent acceleration for users accessing Cloudflare-protected services without requiring application-level changes.

**Value Proposition:**
- Automatic optimization of Cloudflare CDN access speeds
- Zero-configuration acceleration after installation
- Continuous monitoring and adaptation to network conditions
- Simplified deployment through one-click installation

## Alignment with Product Vision

This tool addresses the common need for optimizing access to Cloudflare-protected services in regions with varying CDN performance. By automating the discovery and maintenance of optimal edge IPs, it removes manual intervention and provides consistent performance improvements.

## Requirements

### Requirement 1: Multi-Domain DNS Resolution and Hosts Management

**User Story:** As a system administrator, I want to configure multiple domains for acceleration and have them automatically mapped to the optimal Cloudflare IP, so that all my Cloudflare-hosted services benefit from acceleration without individual configuration.

#### Acceptance Criteria

1. WHEN the program starts with a domain list configuration (e.g., "a.com b.com") THEN the system SHALL perform DNS resolution on the first domain in the list
2. WHEN DNS resolution succeeds THEN the system SHALL obtain the IP address (e.g., "1.1.1.1") for use as the base IP
3. WHEN updating `/etc/hosts` THEN the system SHALL check for existing entries matching any configured domain
4. IF existing entries are found THEN the system SHALL remove them before adding new entries
5. WHEN writing to `/etc/hosts` THEN the system SHALL map all configured domains to the single resolved IP address (format: "1.1.1.1 a.com b.com")
6. IF the program lacks permissions to modify `/etc/hosts` THEN the system SHALL report an error indicating root privileges are required

### Requirement 2: Automated Cloudflare IP Speed Testing and Optimization

**User Story:** As a system administrator, I want the service to automatically discover the fastest Cloudflare IP address at regular intervals, so that my domains always point to the optimal endpoint without manual intervention.

#### Acceptance Criteria

1. WHEN the system initializes THEN it SHALL check for the existence of the `cfst` (CloudflareSpeedTest) binary
2. IF `cfst` does not exist THEN the system SHALL download it from `https://github.com/XIU2/CloudflareSpeedTest/releases/download/v2.3.4/cfst_linux_amd64.tar.gz`
3. WHEN downloading `cfst` THEN the system SHALL extract the binary to a designated location (e.g., `/usr/local/bin/`)
4. IF `cfst` already exists THEN the system SHALL skip the download and installation process
5. WHEN the configured testing interval is reached THEN the system SHALL execute `cfst` to discover the fastest available Cloudflare IP
6. WHEN `cfst` returns results THEN the system SHALL update `/etc/hosts` with the new optimal IP address
7. IF a new version identifier is detected (beyond v2.3.4) THEN the system SHALL be capable of updating to the newer version
8. WHEN `cfst` execution fails THEN the system SHALL log the error and retry at the next scheduled interval

### Requirement 3: Daemon Process with Cron-based Scheduling

**User Story:** As a system administrator, I want the accelerator to run as a background daemon with configurable scheduling, so that IP optimization happens automatically without requiring active management.

#### Acceptance Criteria

1. WHEN the service is started THEN it SHALL run as a daemon process in the background
2. WHEN configured with a cron schedule (e.g., "*/30 * * * *" for every 30 minutes) THEN the system SHALL execute IP optimization tasks according to that schedule
3. WHEN the daemon is running THEN it SHALL automatically restart after system reboots (via systemd or init.d configuration)
4. WHEN the daemon encounters an error THEN it SHALL log the error and continue running
5. WHEN the daemon process is stopped THEN it SHALL gracefully shut down without leaving orphaned processes
6. IF the daemon crashes THEN the system SHALL automatically restart it (via service manager configuration)

### Requirement 4: One-Click Installation and Uninstallation

**User Story:** As a system administrator, I want a simple installation script that handles all setup and configuration, so that I can deploy the service quickly without manual configuration steps.

#### Acceptance Criteria

1. WHEN the installation script is executed with required environment variables THEN it SHALL download and install the accelerator binary
2. WHEN installing THEN the script SHALL create and enable a systemd service for automatic startup
3. WHEN environment variables are provided (e.g., domain list, cron schedule) THEN the script SHALL inject them into the service configuration
4. WHEN the installation completes THEN the service SHALL start automatically
5. WHEN the installation script is run with an uninstall flag THEN it SHALL stop the service, disable autostart, remove binaries, and clean up configuration files
6. IF the system lacks systemd THEN the installation SHALL provide appropriate error messaging or alternative init system support
7. WHEN uninstalling THEN the script SHALL preserve or restore the original `/etc/hosts` file if modifications were made

## Non-Functional Requirements

### Code Architecture and Modularity
- **Single Responsibility Principle**: Separate modules for DNS resolution, cfst management, hosts file manipulation, and daemon scheduling
- **Modular Design**: Create isolated packages for core functions (e.g., `pkg/dns`, `pkg/speedtest`, `pkg/hosts`, `pkg/daemon`)
- **Dependency Management**: Use Go modules with minimal external dependencies; prefer standard library where possible
- **Clear Interfaces**: Define interfaces for testability (e.g., `HostsManager`, `SpeedTester`, `DNSResolver`)
- **Configuration**: Support both environment variables and configuration file (YAML/TOML) for flexibility

### Performance
- DNS resolution SHALL complete within 5 seconds
- Hosts file updates SHALL complete within 1 second
- The daemon SHALL consume less than 50MB of memory during idle state
- Speed test execution SHALL not block other daemon operations

### Security
- The program SHALL validate domain names to prevent injection attacks
- File operations SHALL use atomic writes to prevent corruption of `/etc/hosts`
- Downloaded binaries (cfst) SHALL verify checksums before execution
- Sensitive operations SHALL require explicit root/sudo privileges
- Configuration files SHALL have appropriate permissions (0600 for sensitive data)

### Reliability
- The service SHALL recover gracefully from network failures
- Failed speed tests SHALL not prevent scheduled retries
- The daemon SHALL implement exponential backoff for repeated failures
- Critical errors SHALL be logged with sufficient detail for troubleshooting

### Usability
- Installation SHALL complete in under 60 seconds on a standard system
- Error messages SHALL be clear and actionable
- Logs SHALL use structured logging (JSON format recommended) for easy parsing
- The service SHALL provide status commands to check current IP and last update time

### Compatibility
- Support Linux systems with kernel 3.10+ (RHEL 7+, Ubuntu 16.04+, Debian 9+)
- Support both systemd and traditional init systems where feasible
- The program SHALL be distributed as a single static binary with no runtime dependencies
