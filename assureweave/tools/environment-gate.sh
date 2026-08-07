#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# G-01 Environment. Two separable obligations, reported separately because they
# fail for different reasons and carry different consequences:
#
#   1. Capability floor  - Linux x86-64, >=2 CPU, >=2 GiB, working Docker with
#      isolation controls. A miss here means the verification program cannot be
#      trusted to have run at all, so it is a hard failure.
#
#   2. Pin conformance   - every pinned tool/image/engine from
#      docs/declared-pins.json matches the declared version exactly. A miss here
#      does not invalidate the run, but it does mean "exact versions/digests
#      recorded" is not satisfied, so market-release-ready is not claimable.
#      Each miss must be attributed to an ADR that exists in
#      docs/decision-log.md. An unattributed miss is undeclared drift and fails.
#
# The gate never reports exact-pin conformance it did not observe.
set -uo pipefail

PINS="${PINS:-docs/declared-pins.json}"
LOG="${LOG:-docs/decision-log.md}"
ENVJSON="${ENVJSON:-validation/raw/environment.json}"

[ -r "$PINS" ] || { echo "FAIL: cannot read $PINS"; exit 1; }
[ -r "$LOG" ]  || { echo "FAIL: cannot read $LOG"; exit 1; }

echo "== capability floor =="
python3 - "$PINS" "$ENVJSON" <<'PY'
import json, os, platform, shutil, subprocess, sys

pins = json.load(open(sys.argv[1]))
floor = pins["capability_floor"]
fail = []

osname = platform.system().lower()
print(f"  os                    {osname} (require {floor['os']})")
if osname != floor["os"]:
    fail.append(f"os {osname} != {floor['os']}")

arch = platform.machine()
print(f"  arch                  {arch} (require {floor['arch']})")
if arch != floor["arch"]:
    fail.append(f"arch {arch} != {floor['arch']}")

cpus = os.cpu_count() or 0
print(f"  cpus                  {cpus} (require >={floor['min_cpus']})")
if cpus < floor["min_cpus"]:
    fail.append(f"cpus {cpus} < {floor['min_cpus']}")

mem_gib = 0.0
try:
    for line in open("/proc/meminfo"):
        if line.startswith("MemTotal:"):
            mem_gib = int(line.split()[1]) / (1024 * 1024)
            break
except OSError:
    pass
print(f"  memory                {mem_gib:.1f} GiB (require >={floor['min_memory_gib']})")
if mem_gib < floor["min_memory_gib"]:
    fail.append(f"memory {mem_gib:.1f} GiB < {floor['min_memory_gib']} GiB")

if floor.get("requires_docker"):
    ok = shutil.which("docker") is not None and subprocess.run(
        ["docker", "info"], capture_output=True).returncode == 0
    print(f"  docker daemon         {'reachable' if ok else 'UNREACHABLE'}")
    if not ok:
        fail.append("docker daemon unreachable")

    if ok and floor.get("requires_container_isolation_controls"):
        r = subprocess.run(
            ["docker", "info", "--format",
             "{{.MemoryLimit}} {{.CPUCfsQuota}} {{.PidsLimit}}"],
            capture_output=True, text=True)
        got = r.stdout.split()
        controls = got == ["true", "true", "true"]
        print(f"  isolation controls    mem/cpu/pids = {' '.join(got) or 'unknown'}")
        if not controls:
            fail.append(f"container isolation controls not all present: {got}")

if fail:
    print("\nFAIL: capability floor not met:")
    for f in fail:
        print(f"  - {f}")
    sys.exit(1)
print("  capability floor met")
PY
CAP=$?
[ "$CAP" -eq 0 ] || exit "$CAP"

echo
echo "== pin conformance =="
python3 - "$PINS" "$LOG" <<'PY'
import json, re, subprocess, sys

pins = json.load(open(sys.argv[1]))
adr_text = open(sys.argv[2]).read()

def probe(entry):
    """Return the observed version string, or None if the tool is absent."""
    try:
        r = subprocess.run(entry["probe"], capture_output=True, text=True, timeout=60)
    except (FileNotFoundError, subprocess.TimeoutExpired, PermissionError):
        return None
    if r.returncode != 0:
        return None
    m = re.search(entry["extract"], (r.stdout or "") + (r.stderr or ""))
    return m.group(1) if m else None

matched, deviations, undeclared = [], [], []

for e in pins["pins"]:
    observed = probe(e)
    declared = e["declared"]
    if observed is not None and observed == declared:
        matched.append(e)
        print(f"  MATCH      {e['id']:<18} {declared}")
        continue

    shown = observed if observed is not None else "ABSENT"
    adr = e.get("adr")
    # An ADR only counts if it actually exists in the decision log. A dangling
    # reference is the same defect as no reference at all.
    if adr and re.search(rf"^## {re.escape(adr)}\b", adr_text, re.M):
        deviations.append((e, shown, adr))
        print(f"  DEVIATION  {e['id']:<18} declared {declared}, observed {shown}  [{adr}]")
    else:
        undeclared.append((e, shown, adr))
        why = f"{adr} not found in decision log" if adr else "no ADR attributed"
        print(f"  UNDECLARED {e['id']:<18} declared {declared}, observed {shown}  ({why})")

total = len(pins["pins"])
print()
print(f"  pins declared {total}, exact match {len(matched)}, "
      f"recorded deviation {len(deviations)}, undeclared {len(undeclared)}")

if undeclared:
    print("\nFAIL: environment drift with no recorded decision:")
    for e, shown, _ in undeclared:
        print(f"  - {e['id']}: declared {e['declared']}, observed {shown}")
    print("Record an ADR in docs/decision-log.md or restore the pinned input.")
    sys.exit(1)

if deviations:
    print("\nNOTICE: exact pin conformance is NOT asserted by this gate run.")
    print("Every deviation below is attributed to a decision-log entry, so the")
    print("build is not blocked, but G-01's 'exact versions/digests recorded'")
    print("criterion is not met and market-release-ready is not claimable:")
    for e, shown, adr in deviations:
        print(f"  - {e['id']}: declared {e['declared']}, observed {shown} ({adr})")
    print("\nThis gate reports the environment it actually verified; it does not")
    print("assert conformance to pins this environment could not supply.")
else:
    print("\nAll declared pins matched exactly.")
PY
