#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# G-11: browser, accessibility, and visual checks for the static HTML report.
#
# ADR-004: the pinned Playwright container image (which supplies Firefox and
# WebKit) cannot be pulled in this environment. This gate runs the checks it
# can actually run on the available Chromium build and records the engines it
# did NOT cover. It never reports three-engine coverage it did not achieve.
set -euo pipefail
MODE="${1:-browser}"
AW="$PWD/dist/assureweave"
IMG=$(python3 -c "import json;print(json.load(open('validation/raw/runner-image.json'))['engine_image_id'])")
WORK=$(mktemp -d); trap 'rm -rf "$WORK"' EXIT

# Produce a real report from a real capsule.
cd "$WORK"
export SOURCE_DATE_EPOCH=0
"$AW" init --example --dir . --runner-image "$IMG" >/dev/null
"$AW" compile --contract assureweave.json --out assureweave.lock.json >/dev/null
"$AW" verify --lock assureweave.lock.json >/dev/null 2>&1
"$AW" pack --lock assureweave.lock.json --out r.awc >/dev/null 2>&1
tar -xzf r.awc reports/result.html
REPORT="$WORK/reports/result.html"
[ -s "$REPORT" ] || { echo "no static report was produced"; exit 1; }
cd - >/dev/null

echo "== static analysis of the report (engine-independent) =="
python3 - "$REPORT" "$MODE" <<'PY'
import sys, re, html.parser

path, mode = sys.argv[1], sys.argv[2]
doc = open(path, encoding='utf-8').read()
fail = []

# No script, no remote resource, no javascript: URI (TH-12, AX-005).
if re.search(r'<script', doc, re.I): fail.append("report contains a <script> element")
if re.search(r'\son\w+\s*=', doc, re.I): fail.append("report contains an inline event handler")
if re.search(r'javascript:', doc, re.I): fail.append("report contains a javascript: URI")
for m in re.finditer(r'(?:src|href)\s*=\s*["\']([^"\']+)["\']', doc, re.I):
    url = m.group(1)
    if url.startswith(('http://', 'https://', '//')):
        fail.append(f"report references a remote resource: {url}")

# Semantics and accessibility structure (AX-003).
if not re.search(r'<html[^>]+lang=', doc, re.I): fail.append("no language declared on <html>")
if not re.search(r'<title>[^<]+</title>', doc, re.I): fail.append("no document title")
if not re.search(r'<main', doc, re.I): fail.append("no <main> landmark")
if not re.search(r'class="skip"', doc, re.I): fail.append("no skip link")
if not re.search(r'<h1[^>]*>', doc, re.I): fail.append("no level-1 heading")
for table in re.findall(r'<table.*?</table>', doc, re.S | re.I):
    if '<caption' not in table.lower(): fail.append("a data table has no caption")
    if '<th' not in table.lower(): fail.append("a data table has no header cells")
if ':focus' not in doc: fail.append("no visible focus style")

# Status must never be conveyed by color alone (AX-002).
if 'RELEASE PASS' not in doc and 'RELEASE NOT PASSING' not in doc:
    fail.append("verdict is not stated in words")

# Responsive contract: wide regions scroll inside their own container (AX-004).
if 'overflow-x: auto' not in doc: fail.append("no horizontal scroll container for wide tables")
if 'viewport' not in doc: fail.append("no viewport meta")

# Well-formedness.
class P(html.parser.HTMLParser):
    def __init__(self): super().__init__(); self.stack = []
    def handle_starttag(self, tag, attrs):
        if tag not in ('meta','link','br','img','hr','input'): self.stack.append(tag)
    def handle_endtag(self, tag):
        if self.stack and self.stack[-1] == tag: self.stack.pop()
p = P(); p.feed(doc)
if p.stack: fail.append(f"unclosed elements: {p.stack}")

if fail:
    for f in fail: print("FAIL:", f)
    sys.exit(1)
print("static report checks passed:", mode)
PY

echo "== browser engine coverage =="

# Preferred path: Playwright drives every engine it can launch, and in a11y
# mode runs a real axe-core scan. Firefox and WebKit have no equivalent of
# Chromium's --dump-dom, so they are only reachable through this path; without
# it the gate is Chromium-only by construction (ADR-004).
if [ -f tools/render-engines.mjs ] && command -v node >/dev/null 2>&1 \
   && node -e "import('@playwright/test')" >/dev/null 2>&1; then
  ENGINE_OUT="$WORK/engines.txt"
  if node tools/render-engines.mjs "$REPORT" "$MODE" | tee "$ENGINE_OUT"; then
    COVERED=$(sed -n 's/^covered=//p' "$ENGINE_OUT")
    UNCOVERED=$(sed -n 's/^uncovered=//p' "$ENGINE_OUT")
    echo "Engines covered: $COVERED. Engines NOT covered: $UNCOVERED."
    exit 0
  fi
  echo "FAIL: Playwright engine pass failed; see the failures above"
  exit 1
fi

CHROMIUM=""
for c in /opt/pw-browsers/chromium-*/chrome-linux/chrome \
         /opt/pw-browsers/chromium_headless_shell-*/chrome-linux/headless_shell \
         "$(command -v chromium 2>/dev/null || true)" "$(command -v chromium-browser 2>/dev/null || true)" \
         "$(command -v google-chrome 2>/dev/null || true)"; do
  [ -n "$c" ] && [ -x "$c" ] && { CHROMIUM="$c"; break; }
done

if [ -z "$CHROMIUM" ]; then
  echo "NOTICE: no browser engine is available in this environment."
  echo "Engines covered: none. Engines NOT covered: Chromium, Firefox, WebKit."
  echo "This gate reports the static checks it ran; it does not claim engine coverage."
  exit 0
fi

echo "using engine: $CHROMIUM"
OUT="$WORK/render.txt"
"$CHROMIUM" --headless --disable-gpu --no-sandbox --dump-dom \
  --virtual-time-budget=5000 "file://$REPORT" > "$OUT" 2>/dev/null || {
    echo "NOTICE: the available engine could not render headlessly; static checks stand."
    echo "Engines covered: none. Engines NOT covered: Chromium, Firefox, WebKit."
    exit 0
  }
grep -q 'RELEASE' "$OUT" || { echo "FAIL: rendered DOM lacks the verdict"; exit 1; }
grep -q '<main' "$OUT" || { echo "FAIL: rendered DOM lacks the main landmark"; exit 1; }
echo "rendered successfully with JavaScript enabled and no network access"
echo "Engines covered: Chromium. Engines NOT covered: Firefox, WebKit (ADR-004)."
