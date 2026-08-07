// SPDX-License-Identifier: Apache-2.0
// Renders the static report in every Playwright engine this environment can
// actually launch, and asserts the same DOM invariants the Chromium CLI path
// asserts. In a11y mode it additionally runs a real axe-core scan.
//
// Reports only engines it genuinely drove. An engine whose binary is present
// but fails to launch is reported as NOT covered, because a pin that matches
// on presence while the gate exercises one engine would be an overclaim --
// exactly what G-01 exists to catch.
//
// usage: node tools/render-engines.mjs <report.html> [browser|a11y|visual]
import { chromium, firefox, webkit } from '@playwright/test';
import { readFileSync } from 'node:fs';

const report = process.argv[2];
const mode = process.argv[3] || 'browser';
if (!report) {
  console.error('usage: render-engines.mjs <report.html> [mode]');
  process.exit(2);
}

const engines = [['chromium', chromium], ['firefox', firefox], ['webkit', webkit]];
const covered = [];
const uncovered = [];
const failures = [];

// axe-core is optional: when absent the scan is reported as not run, never as
// clean. Loaded once so a missing package does not abort the render pass.
let axeSource = null;
if (mode === 'a11y') {
  try {
    const req = (await import('node:module')).createRequire(import.meta.url);
    axeSource = readFileSync(req.resolve('axe-core/axe.min.js'), 'utf8');
  } catch {
    axeSource = null;
  }
}

for (const [name, type] of engines) {
  let browser;
  try {
    browser = await type.launch();
  } catch (e) {
    uncovered.push(`${name} (cannot launch: ${String(e.message).split('\n')[0]})`);
    continue;
  }
  try {
    // The report must render with no network at all. Enforced by aborting any
    // remote request rather than by context offline emulation, and by matching
    // on a predicate so the file:// navigation is never intercepted at all.
    //
    // Both details are load-bearing for WebKit: `offline: true` plus a '**'
    // route made page.goto fail with "WebKit encountered an internal error"
    // on CI, where Chromium and Firefox were fine. Intercepting the main
    // document was never needed -- only subresources can reach the network.
    const context = await browser.newContext();
    const escaped = [];
    await context.route(
      (url) => {
        const s = url.toString();
        return !s.startsWith('file:') && !s.startsWith('data:');
      },
      (route) => {
        escaped.push(route.request().url());
        return route.abort();
      });

    const page = await context.newPage();
    await page.goto('file://' + report, { waitUntil: 'load' });
    const dom = await page.content();

    if (!dom.includes('RELEASE')) failures.push(`${name}: rendered DOM lacks the verdict`);
    if (!dom.includes('<main')) failures.push(`${name}: rendered DOM lacks the main landmark`);
    for (const u of escaped) failures.push(`${name}: report attempted a network request to ${u}`);

    if (mode === 'a11y' && axeSource) {
      await page.addScriptTag({ content: axeSource });
      const result = await page.evaluate(async () => {
        // eslint-disable-next-line no-undef
        return await axe.run(document, {
          resultTypes: ['violations'],
          runOnly: { type: 'tag', values: ['wcag2a', 'wcag2aa'] },
        });
      });
      const serious = result.violations.filter(
        (v) => v.impact === 'serious' || v.impact === 'critical');
      console.log(`  axe-core ${name}: ${result.violations.length} violation(s), ` +
                  `${serious.length} serious or critical`);
      for (const v of serious) {
        failures.push(`${name}: axe-core ${v.id} (${v.impact}) - ${v.help}`);
      }
    }

    covered.push(name);
  } finally {
    await browser.close();
  }
}

if (mode === 'a11y') {
  console.log(axeSource
    ? '  axe-core scan: executed'
    : '  axe-core scan: NOT RUN (package absent); no accessibility claim is made');
}
console.log('covered=' + (covered.join(',') || 'none'));
console.log('uncovered=' + (uncovered.join('; ') || 'none'));

if (failures.length) {
  for (const f of failures) console.error('FAIL: ' + f);
  process.exit(1);
}
if (!covered.length) {
  console.error('FAIL: Playwright is installed but no engine could be launched');
  process.exit(1);
}
