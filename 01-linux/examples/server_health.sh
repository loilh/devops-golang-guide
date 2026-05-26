#!/bin/bash
# server_health.sh
# ─────────────────
# Quick server health check script.
# Checks CPU, memory, disk, services, and open ports.
# Outputs colored status and exits 0 (healthy) or 1 (issues found).
#
# Usage:
#   chmod +x server_health.sh
#   ./server_health.sh
#   ./server_health.sh --services "nginx redis postgres" --ports "80 443 5432"

set -euo pipefail

# ── Config ─────────────────────────────────────────────────────────────────────
CPU_WARN=80       # % CPU usage threshold
MEM_WARN=85       # % memory usage threshold
DISK_WARN=85      # % disk usage threshold
SERVICES=${SERVICES:-"nginx"}       # space-separated service names
PORTS=${PORTS:-""}                  # space-separated ports to check

# ── Colors ────────────────────────────────────────────────────────────────────
RED='\033[0;31m'; GREEN='\033[0;32m'; YELLOW='\033[1;33m'
BLUE='\033[0;34m'; BOLD='\033[1m'; RESET='\033[0m'

ISSUES=0

ok()   { echo -e "  ${GREEN}✅ $*${RESET}"; }
warn() { echo -e "  ${YELLOW}⚠️  $*${RESET}"; ISSUES=$((ISSUES + 1)); }
fail() { echo -e "  ${RED}❌ $*${RESET}"; ISSUES=$((ISSUES + 1)); }
info() { echo -e "  ${BLUE}ℹ️  $*${RESET}"; }
header() { echo -e "\n${BOLD}── $* ──${RESET}"; }

# ── Parse Args ────────────────────────────────────────────────────────────────
while [[ $# -gt 0 ]]; do
    case $1 in
        --services) SERVICES="$2"; shift 2 ;;
        --ports)    PORTS="$2";    shift 2 ;;
        *) shift ;;
    esac
done

# ── Header ────────────────────────────────────────────────────────────────────
echo -e "\n${BOLD}🖥️  Server Health Check${RESET}"
echo -e "   Host: $(hostname)"
echo -e "   Time: $(date -u '+%Y-%m-%d %H:%M:%S UTC')"
echo -e "   Uptime: $(uptime -p 2>/dev/null || uptime)"

# ── CPU ───────────────────────────────────────────────────────────────────────
header "CPU"
# Get 3-second average CPU idle %
CPU_IDLE=$(top -bn3 -d1 | grep "Cpu(s)" | tail -1 | awk -F',' '{print $4}' | tr -d '% id' | xargs)
CPU_IDLE=${CPU_IDLE:-$(vmstat 1 3 | tail -1 | awk '{print $15}')}
CPU_USED=$((100 - ${CPU_IDLE%.*}))

info "CPU usage: ${CPU_USED}%"
if [ "$CPU_USED" -ge "$CPU_WARN" ]; then
    warn "High CPU: ${CPU_USED}% (threshold: ${CPU_WARN}%)"
    echo "  Top 5 CPU processes:"
    ps aux --sort=-%cpu | head -6 | tail -5 | awk '{printf "    %-8s %-5s %s\n", $1, $3, $11}'
else
    ok "CPU normal: ${CPU_USED}%"
fi

# ── Memory ────────────────────────────────────────────────────────────────────
header "Memory"
MEM_TOTAL=$(free -m | awk '/^Mem:/{print $2}')
MEM_USED=$(free -m | awk '/^Mem:/{print $3}')
MEM_AVAIL=$(free -m | awk '/^Mem:/{print $7}')
MEM_PCT=$((MEM_USED * 100 / MEM_TOTAL))

info "Memory: ${MEM_USED}MB / ${MEM_TOTAL}MB used (${MEM_AVAIL}MB available)"
if [ "$MEM_PCT" -ge "$MEM_WARN" ]; then
    warn "High memory: ${MEM_PCT}% (threshold: ${MEM_WARN}%)"
    echo "  Top 5 memory processes:"
    ps aux --sort=-%mem | head -6 | tail -5 | awk '{printf "    %-8s %-5s %s\n", $1, $4, $11}'
else
    ok "Memory normal: ${MEM_PCT}%"
fi

# ── Disk ──────────────────────────────────────────────────────────────────────
header "Disk"
while IFS= read -r line; do
    PCT=$(echo "$line" | awk '{print $5}' | tr -d '%')
    MOUNT=$(echo "$line" | awk '{print $6}')
    USED=$(echo "$line" | awk '{print $3}')
    SIZE=$(echo "$line" | awk '{print $2}')
    info "Disk $MOUNT: ${USED} / ${SIZE} (${PCT}%)"
    if [ "$PCT" -ge "$DISK_WARN" ]; then
        warn "Disk $MOUNT almost full: ${PCT}% (threshold: ${DISK_WARN}%)"
    else
        ok "Disk $MOUNT: ${PCT}%"
    fi
done < <(df -h | grep "^/dev" | grep -v "tmpfs")

# ── Services ──────────────────────────────────────────────────────────────────
if [ -n "$SERVICES" ]; then
    header "Services"
    for svc in $SERVICES; do
        if command -v systemctl &>/dev/null; then
            if systemctl is-active "$svc" &>/dev/null; then
                ok "systemd service: $svc"
            else
                fail "systemd service DOWN: $svc"
            fi
        elif pgrep -x "$svc" &>/dev/null; then
            ok "Process running: $svc"
        else
            fail "Process not found: $svc"
        fi
    done
fi

# ── Ports ─────────────────────────────────────────────────────────────────────
if [ -n "$PORTS" ]; then
    header "Ports"
    for port in $PORTS; do
        if ss -tulpn | grep -q ":${port} "; then
            PROC=$(ss -tulpn | grep ":${port} " | awk '{print $7}' | head -1)
            ok "Port $port open ($PROC)"
        else
            fail "Port $port NOT listening"
        fi
    done
fi

# ── Load Average ──────────────────────────────────────────────────────────────
header "Load Average"
LOAD=$(cat /proc/loadavg | awk '{print $1, $2, $3}')
CPUS=$(nproc)
LOAD1=$(echo "$LOAD" | awk '{print $1}')
info "Load (1m 5m 15m): $LOAD | CPUs: $CPUS"
LOAD1_INT=${LOAD1%.*}
if [ "$LOAD1_INT" -gt "$((CPUS * 2))" ]; then
    warn "High load average: $LOAD1 (CPUs: $CPUS)"
else
    ok "Load average normal: $LOAD1"
fi

# ── Network Connections ────────────────────────────────────────────────────────
header "Network"
ESTABLISHED=$(ss -t | grep -c ESTAB 2>/dev/null || echo "0")
TIME_WAIT=$(ss -t | grep -c TIME-WAIT 2>/dev/null || echo "0")
info "TCP connections: ${ESTABLISHED} ESTABLISHED, ${TIME_WAIT} TIME_WAIT"
ok "Network stats collected"

# ── Summary ───────────────────────────────────────────────────────────────────
echo ""
echo -e "${BOLD}── Summary ──${RESET}"
if [ "$ISSUES" -eq 0 ]; then
    echo -e "  ${GREEN}${BOLD}✅ All checks passed — server is healthy${RESET}"
    exit 0
else
    echo -e "  ${RED}${BOLD}⚠️  ${ISSUES} issue(s) found — review above${RESET}"
    exit 1
fi
