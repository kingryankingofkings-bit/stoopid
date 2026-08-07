#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Runs one release gate, preserving the exact command, exit status, duration,
# and bounded raw output. A gate never reports success it did not observe.
set -uo pipefail
GATE="$1"; shift
VAL="${VAL:-validation/raw}"
mkdir -p "$VAL/logs"
OUT="$VAL/logs/$GATE.stdout"
ERR="$VAL/logs/$GATE.stderr"
START_EPOCH=$(date -u +%s)
START=$(date -u +%FT%TZ)
"$@" >"$OUT" 2>"$ERR"
STATUS=$?
END=$(date -u +%FT%TZ)
END_EPOCH=$(date -u +%s)
python3 - "$GATE" "$STATUS" "$START" "$END" "$((END_EPOCH-START_EPOCH))" "$OUT" "$ERR" "$*" <<'PY' > "$VAL/$GATE.json"
import json, sys, os
gate, status, start, end, dur, out, err, cmd = sys.argv[1:9]
def tail(p, n=8000):
    try:
        d = open(p, 'rb').read()
        return d[-n:].decode('utf-8', 'replace')
    except OSError:
        return ""
doc = {
  "schema_version": "1.0", "gate": gate, "command": cmd,
  "working_directory": os.getcwd(),
  "exit_status": int(status), "started_at": start, "ended_at": end,
  "duration_seconds": int(dur),
  "stdout_path": out, "stderr_path": err,
  "stdout_tail": tail(out), "stderr_tail": tail(err),
  "pass": int(status) == 0,
}
print(json.dumps(doc, indent=2, sort_keys=True))
PY
if [ "$STATUS" -eq 0 ]; then
  printf '  %-28s PASS  (%ss)\n' "$GATE" "$((END_EPOCH-START_EPOCH))"
else
  printf '  %-28s FAIL  exit=%s  see %s\n' "$GATE" "$STATUS" "$ERR"
  tail -5 "$ERR" | sed 's/^/      /'
fi
exit $STATUS
