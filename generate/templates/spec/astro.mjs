import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';

test('build emits the starter home page', () => {
  const baseDir = path.resolve('.astro');
  fs.mkdirSync(baseDir, { recursive: true });
  const outDir = fs.mkdtempSync(path.join(baseDir, 'spec-'));
  try {
    execFileSync(path.resolve('node_modules/.bin/astro'), ['build', '--outDir', outDir], {
      stdio: 'pipe',
      env: { ...process.env, ASTRO_TELEMETRY_DISABLED: '1' },
    });
    const html = fs.readFileSync(path.join(outDir, 'index.html'), 'utf8');
    const bodyStart = html.indexOf('<body');
    assert.ok(html.includes('<html'));
    assert.ok(bodyStart >= 0);
    assert.ok(html.slice(bodyStart).includes('Astro'));
  } finally {
    fs.rmSync(outDir, { recursive: true, force: true });
  }
});
