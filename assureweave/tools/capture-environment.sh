#!/usr/bin/env bash
# Captures the build environment as machine-readable JSON with real command outputs.
# Output: validation/raw/environment.json
set -u
OUT="${1:-validation/raw/environment.json}"
mkdir -p "$(dirname "$OUT")"

run() { # run <name> <cmd...> -> emits JSON object fragment on fd 3
  local name="$1"; shift
  local out rc
  out="$("$@" 2>&1)"; rc=$?
  python3 - "$name" "$rc" "$*" <<'EOF' >>"$TMP"
import json,sys
name, rc, cmd = sys.argv[1], int(sys.argv[2]), sys.argv[3]
data = sys.stdin.read() if not sys.stdin.isatty() else ""
EOF
  # simpler: use python once at end; store raw
  printf '%s\x1f%s\x1f%s\x1f%s\x1e' "$name" "$*" "$rc" "$out" >> "$RAW"
}

RAW="$(mktemp)"; TMP="$(mktemp)"
: > "$RAW"

run os_release cat /etc/os-release
run kernel uname -a
run arch uname -m
run nproc nproc
run meminfo grep MemTotal /proc/meminfo
run disk_repo df -Pk .
run disk_tmp df -Pk /tmp
run go_version go version
run docker_client docker --version
run docker_server docker info --format '{{.ServerVersion}} rootless={{.SecurityOptions}} cgroup={{.CgroupDriver}}/{{.CgroupVersion}}'
run docker_isolation_probe docker info --format '{{.MemoryLimit}} {{.CPUCfsQuota}} {{.PidsLimit}}'
run node_version node --version
run npm_version npm --version
run git_version git --version
run id id
run umask_val bash -c umask
run env_secrets bash -c 'env | grep -iE "token|secret|password|api_key|credential" | grep -v "^AWS_REGION" | wc -l'

python3 - "$RAW" "$OUT" <<'EOF'
import json, sys, datetime
raw = open(sys.argv[1], 'rb').read().decode('utf-8', 'replace')
entries = {}
for rec in raw.split('\x1e'):
    if not rec.strip('\n'):
        continue
    name, cmd, rc, out = rec.split('\x1f', 3)
    entries[name] = {"command": cmd, "exit_status": int(rc), "output": out.strip()}
doc = {
    "schema_version": "1.0",
    "captured_at": datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
    "purpose": "G-01 environment inventory for AssureWeave build",
    "checks": entries,
}
open(sys.argv[2], 'w').write(json.dumps(doc, indent=2, sort_keys=True) + "\n")
print("wrote", sys.argv[2])
EOF
rm -f "$RAW" "$TMP"
