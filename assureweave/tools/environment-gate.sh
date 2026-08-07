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
DOSSIER="${DOSSIER:-dossier/12-technical-architecture.md}"

[ -r "$PINS" ] || { echo "FAIL: cannot read $PINS"; exit 1; }
[ -r "$LOG" ]  || { echo "FAIL: cannot read $LOG"; exit 1; }

# The declaration is checked against the dossier before anything is compared
# against it. Found by the G-16 independent pass: without this, editing
# declared-pins.json to name the version this environment happens to have
# turns a deviation into a MATCH and the release report claims conformance
# the dossier contradicts. The gate must not trust its own input.
echo "== declaration provenance =="
python3 - "$PINS" "$DOSSIER" <<'PY'
import json, sys

pins = json.load(open(sys.argv[1]))
try:
    dossier = open(sys.argv[2]).read()
except OSError:
    print(f"FAIL: cannot read {sys.argv[2]}; the declaration cannot be checked")
    sys.exit(1)

rows = [ln for ln in dossier.splitlines() if ln.lstrip().startswith("|")]
bad = []


def anchored(declared, row):
    """Is this exact declared value pinned by this dossier row?

    Checks `declared` itself, never a parallel 'expected' field. An earlier
    version of this check validated a separate dossier_expect string, which
    left the bypass wide open: edit `declared` alone, leave the hint alone,
    and provenance passed while the comparison used the weakened value.
    """
    import re
    row_l = row.lower()
    want = {t for t in re.split(r"[^a-z0-9.]+", declared.lower()) if t}

    # Whether a pin is list-valued is decided by the DOSSIER, never by the
    # declared string. Keying off a comma in `declared` left the obvious
    # bypass: weaken "chromium,firefox,webkit" to "chromium", and with no
    # comma left the list rule never ran while plain containment passed it.
    # So: if the row enumerates a set that strictly contains what is declared,
    # the declaration has dropped members and is not an anchor.
    for run in re.findall(r"[a-z][a-z0-9.]*(?:[/,][a-z][a-z0-9.]*)+", row_l):
        have = {t for t in re.split(r"[/,]", run) if t}
        if want and want <= have and want != have:
            return False

    if declared.lower() in row_l:
        return True
    return bool(want) and all(t in row_l for t in want)


for e in pins["pins"]:
    row_key = e.get("dossier_row")
    declared = e["declared"]
    if not row_key:
        bad.append(f"{e['id']}: no dossier_row, so the declaration is unanchored")
        continue
    matching = [r for r in rows if row_key in r]
    if not matching:
        bad.append(f"{e['id']}: no dossier row containing {row_key!r}")
        continue
    if not any(anchored(declared, r) for r in matching):
        bad.append(f"{e['id']}: dossier row {row_key!r} does not pin {declared!r}")
    else:
        print(f"  anchored   {e['id']:<18} {declared}")

# Correctness is not enough: the declaration must also be COMPLETE. Deleting
# an entry outright was the most damaging attack of the set -- dropping the
# govulncheck pin made the missing vulnerability scanner disappear from the
# tally, and the report claimed conformance over a smaller universe without
# ever naming what had gone.
#
# Row coverage cannot catch this, because one row carries several pins: the
# @playwright/test row pins a package version, an image digest, and an engine
# set, so deleting one still leaves the row "covered". The dossier therefore
# states the required id set outright, and it must match exactly. Widening or
# narrowing G-01's universe is an architecture change that has to be made in
# the dossier, where it is reviewable.
import re as _re

m = _re.search(r"Required G-01 pin ids:\s*([a-z0-9,\s-]+?)\n\s*\n", dossier, _re.S)
if not m:
    bad.append("the dossier does not state the required G-01 pin ids")
else:
    required = {t.strip() for t in m.group(1).replace("\n", " ").split(",") if t.strip()}
    declared_ids = {e["id"] for e in pins["pins"]}
    for missing in sorted(required - declared_ids):
        bad.append(f"dossier requires pin {missing!r} but the declaration omits it")
    for extra in sorted(declared_ids - required):
        bad.append(f"declaration adds pin {extra!r} that the dossier does not require")
    if required == declared_ids:
        print(f"  complete   all {len(required)} dossier-required pin ids declared")

if bad:
    print("\nFAIL: the pin declaration disagrees with the dossier:")
    for b in bad:
        print(f"  - {b}")
    print("declared-pins.json must restate the dossier's pinned baseline, not")
    print("replace it. Update the dossier first if the pin genuinely changed.")
    sys.exit(1)
print(f"  all {len(pins['pins'])} declarations match the dossier's pinned baseline")
PY
PROV=$?
[ "$PROV" -eq 0 ] || exit "$PROV"
echo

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

    # The runner image is built as an OCI layout and loaded with `docker load`,
    # which only accepts an OCI layout when the engine uses the containerd
    # image store. An engine on the classic store satisfies every other line of
    # this floor and still cannot build the product: CI hit exactly that on
    # Docker 28.0.4 and died deep inside the build with a bare tmp-path error.
    # Declared and checked here so the requirement fails loudly and by name.
    if ok and floor.get("requires_oci_layout_load"):
        r = subprocess.run(
            ["docker", "info", "--format", "{{json .DriverStatus}}"],
            capture_output=True, text=True)
        containerd = "io.containerd.snapshotter" in (r.stdout or "")
        print(f"  OCI layout load       {'supported' if containerd else 'UNSUPPORTED'}"
              f" (image store: {'containerd' if containerd else 'classic'})")
        if not containerd:
            fail.append(
                "engine cannot load an OCI layout: the containerd image store is "
                "off, so `docker load` will reject the runner image. Enable it "
                'with {"features":{"containerd-snapshotter":true}} in '
                "/etc/docker/daemon.json and restart the engine")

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
