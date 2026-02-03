```
 ____                  _        ____  _
/ ___| _ __ ___   ___ | | _____|  _ \(_)_ __   __ _
\___ \| '_ ` _ \ / _ \| |/ / _ \ |_) | | '_ \ / _` |
 ___) | | | | | | (_) |   <  __/  __/| | | | | (_| |
|____/|_| |_| |_|\___/|_|\_\___|_|   |_|_| |_|\__, |
                                              |___/
```

Original Authors:  Tobias Oetiker <tobi of oetiker.ch> and Niko Tyni <ntyni with iki.fi>

[![Build Test](https://github.com/oetiker/SmokePing/actions/workflows/build-test.yaml/badge.svg)](https://github.com/oetiker/SmokePing/actions/workflows/build-test.yaml)

SmokePing is a latency logging and graphing and
alerting system. It consists of a daemon process which
organizes the latency measurements and a CGI which
presents the graphs.

SmokePing is ...
================

 * extensible through plug-in modules

 * easy to customize through a webtemplate and an extensive
   configuration file.

 * written in perl and should readily port to any unix system

 * an RRDtool frontend

 * able to deal with DYNAMIC IP addresses as used with
   Cable and ADSL internet.


cheers
tobi

---

## SmokePing Go MVP

This repository now includes a minimal Go-based SmokePing MVP that focuses on probing targets, storing data in RRD, and serving a JSON API.

### Build

```bash
go build -o smokeping-go ./cmd/smokeping-go
```

### Configuration

Create a `config.yaml` like:

```yaml
interval: 5s
data_dir: ./data
targets:
  - name: google
    host: 8.8.8.8
    count: 20
    timeout: 1s
    interval: 1s
  - name: cloudflare
    host: 1.1.1.1
    count: 20
    timeout: 1s
    interval: 1s
```

### Run

```bash
./smokeping-go -config config.yaml
```

### API

```bash
curl http://localhost:8080/health
curl http://localhost:8080/targets
curl "http://localhost:8080/series?target=google&from=1700000000&to=1700003600&cf=AVERAGE"
```

### Metrics

```bash
curl http://localhost:8080/metrics
```
