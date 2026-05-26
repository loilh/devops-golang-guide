# 🐧 Linux Fundamentals for DevOps

> **Difficulty:** Beginner → Intermediate  
> **Last updated:** 2026-05-26

---

## 🔴 Why Linux Matters for DevOps

Every server, container, and Kubernetes pod runs Linux. If you can't navigate and debug Linux, you can't do DevOps. This is the most important foundation.

---

## 📁 Filesystem

```
/
├── bin/    ← essential binaries (ls, cat, bash)
├── etc/    ← system config files (/etc/nginx/nginx.conf)
├── home/   ← user home dirs (/home/loi/)
├── var/    ← variable data (logs: /var/log/)
├── tmp/    ← temp files (cleared on reboot)
├── usr/    ← user programs (/usr/bin/, /usr/local/)
├── proc/   ← virtual fs: kernel/process info (/proc/cpuinfo)
├── sys/    ← virtual fs: hardware/kernel settings
└── dev/    ← device files (/dev/sda, /dev/null)
```

**Key paths to memorize:**
- `/etc/hosts` — local DNS overrides
- `/etc/fstab` — disk mounts
- `/etc/cron.d/` — cron jobs
- `/var/log/syslog` or `/var/log/messages` — system logs
- `~/.bashrc`, `~/.zshrc` — shell config

---

## 🔧 Essential Commands

### File Operations
```bash
ls -la              # list with permissions + hidden files
find / -name "*.log" -mtime -1   # files modified in last 1 day
find . -name "*.py" -exec grep -l "TODO" {} \;
du -sh *            # disk usage per item
df -h               # disk usage per filesystem
stat file.txt       # file metadata (size, permissions, inode)
lsof +D /var/log    # files open in a directory
```

### Text Processing (the power tools)
```bash
grep -rn "ERROR" /var/log/     # recursive search with line numbers
grep -v "DEBUG" app.log        # exclude lines
awk '{print $2, $5}' file      # print columns 2 and 5
awk -F',' '$3 > 100' data.csv  # filter CSV rows where col3 > 100
sed 's/localhost/127.0.0.1/g' nginx.conf   # replace in file
cut -d: -f1 /etc/passwd        # cut field 1 with : delimiter
sort -k2 -n file               # sort by column 2 numerically
uniq -c | sort -rn             # count unique + sort by frequency
xargs -P4 -I{} curl -s {}      # parallel execution (4 threads)
```

### Process Management
```bash
ps aux                    # all processes with CPU/mem
ps aux | grep nginx       # find process by name
top / htop                # live process monitor
kill -9 PID               # force kill
pkill -f "python main.py" # kill by command name
nohup python app.py &     # run in background, survive logout
jobs / fg / bg            # manage background jobs
systemctl status nginx    # service status
systemctl start|stop|restart|enable nginx
journalctl -u nginx -f    # follow service logs
journalctl --since "1 hour ago"
```

### Networking
```bash
ip addr show              # IP addresses
ip route show             # routing table
ss -tulpn                 # all listening ports with process
netstat -tulpn            # alternative (older)
curl -v https://api.example.com     # HTTP request with headers
wget -O file.tar.gz https://...     # download
traceroute google.com     # trace network path
dig google.com            # DNS lookup
nslookup google.com       # another DNS tool
nc -zv host 8080          # test if port is open
tcpdump -i eth0 port 80   # capture HTTP traffic
```

### Disk & Memory
```bash
free -h                   # memory usage
vmstat 1 5                # system stats every 1s for 5 samples
iostat -x 1               # disk I/O stats
lsblk                     # list block devices
mount /dev/sdb1 /mnt/data # mount a disk
umount /mnt/data
fdisk -l                  # list disk partitions
```

---

## 🔐 Permissions

```
-rwxr-xr-- 1 loi devs 4096 May 26 file.sh
 │││││││││
 ││││││││└── other: r-- (read only)
 │││││││└─── group (devs): r-x (read+execute)
 ││││││└──── owner (loi): rwx (all)
 │││││└───── special bits (setuid/setgid/sticky)
 ││││└────── file type: - (file), d (dir), l (symlink)
```

```bash
chmod 755 script.sh       # rwxr-xr-x
chmod u+x script.sh       # add execute for owner
chown loi:devs file.txt   # change owner:group
chmod -R 644 /var/www/    # recursive

# Special bits
chmod +s /usr/bin/sudo    # setuid (run as owner)
chmod +t /tmp/            # sticky bit (only owner can delete)
```

---

## 📜 Shell Scripting

```bash
#!/bin/bash
set -euo pipefail   # e=exit on error, u=undef vars fail, o pipefail

# Variables
NAME="DevOps"
echo "Hello, ${NAME}"

# Arrays
SERVICES=("nginx" "redis" "postgres")
for svc in "${SERVICES[@]}"; do
    systemctl status "$svc" || echo "⚠️  $svc not running"
done

# Functions
check_port() {
    local host=$1
    local port=$2
    nc -zv "$host" "$port" 2>/dev/null && echo "✅ $host:$port open" || echo "❌ $host:$port closed"
}
check_port localhost 8080
check_port localhost 5432

# Conditionals
if [ -f "/etc/nginx/nginx.conf" ]; then
    echo "nginx config found"
elif command -v nginx &>/dev/null; then
    echo "nginx installed but config missing"
else
    echo "nginx not installed"
fi

# Error handling
cleanup() {
    echo "Cleaning up…"
    rm -f /tmp/myapp.lock
}
trap cleanup EXIT INT TERM
```

---

## ⚡ Performance Debugging

The **USE Method** for any resource:
- **U**tilization — how busy is the resource?
- **S**aturation — is there a queue building up?
- **E**rrors — are errors happening?

```bash
# CPU bottleneck?
top                      # look for %cpu > 80
perf top                 # which functions use CPU

# Memory bottleneck?
free -h                  # is "available" near 0?
cat /proc/meminfo        # detailed breakdown

# Disk bottleneck?
iostat -x 1              # %util > 80 = saturated disk
iotop                    # which process uses disk

# Network bottleneck?
iftop                    # bandwidth per connection
nethogs                  # bandwidth per process

# The golden command for instant server health check:
echo "=CPU="; mpstat 1 3; echo "=MEM="; free -h; echo "=DISK="; df -h; echo "=NET="; ss -s
```

---

## 🔑 Interview Questions

1. What's the difference between a process and a thread?
2. How does `fork()` work and what does it return?
3. What happens when you type `ls` in a shell? (fork → exec → wait)
4. Explain Linux file permissions — what is `chmod 777` and why is it dangerous?
5. How does `sudo` work? What is setuid?
6. What is an inode? What happens to a file when you `rm` it?
7. Explain the difference between `kill -9` and `kill -15`.
8. What is the difference between `/dev/null` and `/dev/zero`?
9. How would you find what process is listening on port 8080?
10. What does `2>&1` mean in a shell command?
