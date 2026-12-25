import assert from 'node:assert/strict';
import { execFileSync, spawn } from 'node:child_process';
import fs from 'node:fs';
import net from 'node:net';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';

function freePort() {
  return new Promise((resolve, reject) => {
    const srv = net.createServer();
    srv.on('error', reject);
    srv.listen(0, '127.0.0.1', () => {
      const { port } = srv.address();
      srv.close(() => resolve(port));
    });
  });
}

test('GET / serves the starter home page', async () => {
  const nextBin = path.resolve('node_modules/.bin/next');
  const mockDir = fs.mkdtempSync(path.join(os.tmpdir(), 'next-spec-'));
  const mockFile = path.join(mockDir, 'fonts.cjs');
  fs.writeFileSync(
    mockFile,
    `module.exports = ${JSON.stringify({
      'https://fonts.googleapis.com/css2?family=Geist:wght@100..900&display=swap': "@font-face { font-family: 'Geist'; src: local('sans-serif'); }",
      'https://fonts.googleapis.com/css2?family=Geist+Mono:wght@100..900&display=swap': "@font-face { font-family: 'Geist Mono'; src: local('monospace'); }",
    })};\n`,
  );
  const env = {
    ...process.env,
    NEXT_TELEMETRY_DISABLED: '1',
    NEXT_FONT_GOOGLE_MOCKED_RESPONSES: mockFile,
  };
  let child;
  let exited = false;
  let exitedPromise;
  try {
    execFileSync(nextBin, ['build'], { stdio: 'pipe', env });
    const port = await freePort();
    child = spawn(nextBin, ['start', '-H', '127.0.0.1', '-p', String(port)], { stdio: 'pipe', env });
    exitedPromise = new Promise((resolve) => {
      child.once('exit', () => {
        exited = true;
        resolve();
      });
    });
    const deadline = Date.now() + 30000;
    let response;
    while (Date.now() < deadline && !exited) {
      try {
        response = await fetch(`http://127.0.0.1:${port}/`, { redirect: 'manual' });
        break;
      } catch {
        await new Promise((r) => setTimeout(r, 100));
      }
    }
    assert.ok(response, 'server did not respond before timeout');
    const body = await response.text();
    assert.equal(response.status, 200);
    assert.ok(body.includes('To get started'));
  } finally {
    if (child && !exited) {
      child.kill('SIGTERM');
    }
    if (exitedPromise) {
      await exitedPromise;
    }
    fs.rmSync(mockDir, { recursive: true, force: true });
  }
});
