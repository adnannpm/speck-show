# Spek

[![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**Spek** is a fast, lightweight Go CLI tool for grabbing quick system specs, hardware stats, and real-time sensor temperatures. Whether you just want a quick hardware snapshot in your terminal or need to expose host metrics over a lightweight REST API, Spek gets out of your way and does the job.

Optimized primarily for **Linux**.

---

## 🚀 Features

- **Instant Hardware Snapshots**: OS, kernel, uptime, CPU model, core breakdown, physical/logical usage, RAM, Swap, and disk space.
- **Real-Time Sensor Temps**: Fetches CPU and hardware temperature sensors on supported platforms.
- **Built-in REST API Server**: Optionally serve system stats as JSON for external dashboards, monitoring tools, or agent integrations.
- **Config Management**: Simple configuration initialization for sync files and daemon defaults.

---

## 📦 Getting Started

### Prerequisites

- [Go](https://go.dev/doc/install) 1.22 or higher installed on your machine.
- Linux environment recommended (for full hardware sensor and temperature reading capabilities).

### Installation

**1. Clone the repository:**
```bash
git clone https://github.com/adnannpm/speck-show.git
cd speck-show
```

**2. Build or Install:**

- **Option A: Build local binary**
  ```bash
  go build -o spek .
  ./spek speck
  ```

- **Option B: Install globally**
  ```bash
  go install
  spek speck
  ```

- **Option C: Run directly without installing**
  ```bash
  go run ./main.go speck
  ```

---

## 🛠 Usage & Commands

### 1. View System Specs (`spek speck`)

Run `spek speck` to view a clean overview of your system hardware and temperatures right in your terminal.

```bash
spek speck
```

**Sample Output:**
```text
=== System Specifications ===
OS             : Linux 6.8.0-generic
Hostname       : dev-box
Kernel         : 6.8.0-40-generic
Uptime         : 4h 12m
Shell          : /bin/bash

=== CPU & Temperatures ===
CPU            : AMD Ryzen 7 5800H with Radeon Graphics
Cores          : 8 Physical / 16 Logical
CPU Usage      : 12.4%
CPU Temp       : 48.5°C
Sensors        :
  - cpu_thermal              : 48.5°C
  - nvme_composite           : 41.0°C

=== Memory & Storage ===
RAM Usage      : 6.12 GB / 15.40 GB (39.7%)
Swap Usage     : 0.00 GB / 2.00 GB (0.0%)
Disk Usage (/) : 45.20 GB / 240.50 GB (18.8%)
```

---

### 2. Run API Server (`spek run --api`)

Expose system metrics over HTTP using an integrated REST API endpoint built with Gin.

```bash
spek run --api --api-bind 127.0.0.1 --api-port 5005
```

**Flags:**
- `--api`: Enables the API server (disabled by default).
- `--api-bind`: IP address to bind (default: `127.0.0.1`).
- `--api-port`: Port to listen on (default: `5005`).

#### Fetch Metrics via REST:

```bash
curl http://127.0.0.1:5005/api/speck-checker/scan
```

**Sample Response:**
```json
[
  {
    "os": "Linux 6.8.0-generic",
    "hostname": "dev-box",
    "kernel": "6.8.0-40-generic",
    "uptime": "4h 12m",
    "shell": "/bin/bash",
    "cpu": "AMD Ryzen 7 5800H with Radeon Graphics",
    "physical_cores": 8,
    "logical_cores": 16,
    "cpu_usage": 12.4,
    "cpu_temp": 48.5,
    "ram_used_gb": 6.12,
    "ram_total_gb": 15.4,
    "ram_percent": 39.7,
    "disk_used_gb": 45.2,
    "disk_total_gb": 240.5,
    "disk_percent": 18.8
  }
]
```

---

### 3. Initialize Configuration (`spek init`)

Sets up default configuration directories and the sync configuration file (`sync.yml`).

```bash
spek init
```

By default, this sets up config files located at `/etc/ojtguardian/plugins/speck-checker/sync.yml` (or custom path passed via `--config`).

---

## ⚙️ Global Options

| Flag | Short | Description | Default |
| --- | --- | --- | --- |
| `--config` | `-c` | Path to custom configuration file | `/etc/speck-checker/sync.yml` |
| `--version` | `-v` | Display version information | — |
| `--help` | `-h` | Display help menu | — |

---

## 📜 License

Distributed under the [MIT License](LICENSE).

