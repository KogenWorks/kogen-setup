'use strict';

const assert = require('node:assert/strict');
const { spawn: rawSpawn, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const http = require('node:http');
const path = require('node:path');

const APP = '{{app}}';
const ROOT = path.resolve(__dirname, '..', '..');
const BUILD = path.join(ROOT, 'build');
const PRODUCTS = path.join(BUILD, 'Build', 'Products', 'Debug-iphonesimulator');
const RUNNER = path.join(BUILD, 'screen-driver');
const RUNNER_PRODUCTS = path.join(RUNNER, 'derived', 'Build', 'Products');

const procs = new Set();
let stopping = false;

function descendants(rootPid) {
  const result = spawnSync('ps', ['-axo', 'pid=,ppid='], { encoding: 'utf8' });
  if (result.status !== 0) return [];
  const byParent = new Map();
  for (const line of result.stdout.split('\n')) {
    const parts = line.trim().split(/\s+/);
    if (parts.length !== 2) continue;
    const pid = Number(parts[0]);
    const ppid = Number(parts[1]);
    if (!Number.isInteger(pid) || !Number.isInteger(ppid)) continue;
    let list = byParent.get(ppid);
    if (!list) {
      list = [];
      byParent.set(ppid, list);
    }
    list.push(pid);
  }
  const found = [];
  const queue = [rootPid];
  while (queue.length) {
    const current = queue.shift();
    for (const next of byParent.get(current) || []) {
      found.push(next);
      queue.push(next);
    }
  }
  return found;
}

function killTree(proc, signal = 'SIGKILL') {
  if (!proc || !proc.pid) return;
  try {
    process.kill(-proc.pid, signal);
  } catch {}
  const pids = [proc.pid, ...descendants(proc.pid)];
  for (const pid of pids) {
    try {
      process.kill(pid, signal);
    } catch {}
  }
}

function terminateApp() {
  if (!udid || !appBundleId) return;
  spawnSync('xcrun', ['simctl', 'terminate', udid, appBundleId], { stdio: 'ignore', timeout: 5000 });
}

function killAll() {
  const hadRunner = child && procs.has(child);
  for (const proc of Array.from(procs)) {
    killTree(proc, 'SIGKILL');
  }
  procs.clear();
  if (hadRunner) terminateApp();
}

for (const signal of ['SIGINT', 'SIGTERM']) {
  process.once(signal, () => {
    stopping = true;
    killAll();
    process.exit(signal === 'SIGINT' ? 130 : 143);
  });
}
process.on('exit', killAll);

function spawn(command, args, options) {
  if (stopping) throw new Error('The screen driver is stopping');
  const proc = rawSpawn(command, args, { ...options, detached: true });
  procs.add(proc);
  proc.once('close', () => procs.delete(proc));
  proc.once('error', () => procs.delete(proc));
  return proc;
}

function run(command, args) {
  return new Promise((resolve, reject) => {
    const proc = spawn(command, args, { cwd: ROOT, stdio: ['ignore', 'pipe', 'pipe'] });
    let stdout = '';
    let output = '';
    proc.stdout.on('data', (data) => { stdout += data; output += data; });
    proc.stderr.on('data', (data) => { output += data; });
    proc.on('error', (error) => {
      killTree(proc, 'SIGKILL');
      reject(error);
    });
    proc.on('close', (code, signal) => {
      if (code === 0) return resolve(stdout);
      killTree(proc, 'SIGKILL');
      const errors = output.split('\n').filter((line) => line.includes('error:'));
      const reason = errors.length ? errors.join('\n') : output.slice(-3000);
      const status = code === null ? `signal ${signal}` : `${code}`;
      reject(new Error(`${command} ${args.join(' ')} exited ${status}:\n${reason}`));
    });
  });
}

const simctl = (...args) => run('xcrun', ['simctl', ...args]);

async function device() {
  if (process.env.KOGEN_SIMULATOR_UDID) return process.env.KOGEN_SIMULATOR_UDID;
  const { devices } = JSON.parse(await simctl('list', 'devices', 'available', '--json'));
  const version = (runtime) => runtime.split('.').pop().replace(/^iOS-/, '').replaceAll('-', '.');
  const phones = Object.keys(devices)
    .filter((runtime) => runtime.includes('.iOS-'))
    .sort((a, b) => version(b).localeCompare(version(a), 'en', { numeric: true }))
    .flatMap((runtime) => devices[runtime])
    .filter((entry) => entry.name === 'iPhone 17');
  assert.ok(phones.length, 'No iPhone 17 simulator; name another in KOGEN_SIMULATOR_UDID');
  return phones[0].udid;
}

async function resolveProduct(destination) {
  const named = path.join(PRODUCTS, `${APP}.app`);
  if (fs.existsSync(path.join(named, 'Info.plist'))) return named;
  const settings = await run('xcodebuild', ['-showBuildSettings', '-project', `${APP}.xcodeproj`,
    '-scheme', APP, '-destination', destination, '-derivedDataPath', BUILD]);
  const builtDir = (settings.match(/^\s*BUILT_PRODUCTS_DIR\s*=\s*(.+)$/m)
    || settings.match(/^\s*TARGET_BUILD_DIR\s*=\s*(.+)$/m))?.[1]?.trim();
  const fullName = (settings.match(/^\s*FULL_PRODUCT_NAME\s*=\s*(.+)$/m)
    || settings.match(/^\s*WRAPPER_NAME\s*=\s*(.+)$/m))?.[1]?.trim();
  assert.ok(builtDir && fullName, `Could not find built app for scheme ${APP}`);
  return path.join(builtDir, fullName);
}

async function buildApp(destination) {
  await run('xcodegen', ['generate', '--quiet']);
  await run('xcodebuild', ['build', '-project', `${APP}.xcodeproj`, '-scheme', APP,
    '-destination', destination, '-derivedDataPath', BUILD]);
  const product = await resolveProduct(destination);
  const id = await run('plutil', ['-extract', 'CFBundleIdentifier', 'raw', path.join(product, 'Info.plist')]);
  return { bundleId: id.trim(), product };
}

const testRuns = () => (fs.existsSync(RUNNER_PRODUCTS) ? fs.readdirSync(RUNNER_PRODUCTS) : [])
  .filter((name) => name.endsWith('.xctestrun'))
  .map((name) => path.join(RUNNER_PRODUCTS, name));

async function buildRunner(destination) {
  for (const file of testRuns()) fs.rmSync(file);
  fs.cpSync(path.join(__dirname, 'driver'), RUNNER, { recursive: true, preserveTimestamps: true });
  await run('xcodegen', ['generate', '--quiet', '--spec', path.join(RUNNER, 'project.yml')]);
  await run('xcodebuild', ['build-for-testing', '-project', path.join(RUNNER, 'ScreenDriver.xcodeproj'),
    '-scheme', 'ScreenDriver', '-destination', destination, '-derivedDataPath', path.join(RUNNER, 'derived')]);
  const [testRun] = testRuns();
  return testRun || null;
}

let preparing = null;
let server = null;
let child = null;
let udid = null;
let appBundleId = null;
let exited = null;
let pending = null;
let nextCommandId = 1;

function serve(request, response) {
  let body = '';
  request.setEncoding('utf8');
  request.on('data', (data) => { body += data; });
  request.on('end', () => {
    if (request.url === '/next' && pending && !pending.sent) {
      pending.sent = true;
      response.writeHead(200);
      response.end(JSON.stringify(pending.command));
      return;
    }
    response.writeHead(204);
    response.end();
    if (request.url === '/result' && pending && pending.sent) {
      let parsed;
      try {
        parsed = JSON.parse(body);
      } catch {
        return;
      }
      if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
        const current = pending;
        pending = null;
        current.resolve({ error: 'invalid reply from UI test runner' });
        return;
      }
      if (parsed.id !== undefined && parsed.id !== pending.command.id) {
        return;
      }
      if (!parsed.error && !Array.isArray(parsed.elements)) {
        const current = pending;
        pending = null;
        current.resolve({ error: 'invalid reply from UI test runner' });
        return;
      }
      if (parsed.id !== pending.command.id) {
        return;
      }
      const current = pending;
      pending = null;
      current.resolve(parsed);
    }
  });
}

async function startRunner(testRun, destination, app) {
  if (stopping) throw new Error('The screen driver is stopping');
  server = http.createServer(serve);
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
  let output = '';
  const targetArgs = testRun
    ? ['-xctestrun', testRun]
    : ['-project', path.join(RUNNER, 'ScreenDriver.xcodeproj'), '-scheme', 'ScreenDriver',
      '-derivedDataPath', path.join(RUNNER, 'derived')];
  child = spawn('xcodebuild', ['test-without-building', ...targetArgs, '-destination', destination], {
    cwd: ROOT,
    stdio: ['ignore', 'pipe', 'pipe'],
    env: {
      ...process.env,
      TEST_RUNNER_SCREEN_CONTROL_URL: `http://127.0.0.1:${server.address().port}`,
      TEST_RUNNER_SCREEN_APP_ID: app,
    },
  });
  const keep = (data) => { output = (output + data).slice(-3000); };
  child.stdout.on('data', keep);
  child.stderr.on('data', keep);
  child.on('error', (error) => keep(error.message));
  child.on('close', (code, signal) => {
    const status = code === null ? `signal ${signal}` : `${code}`;
    exited = `The UI test runner exited ${status}:\n${output}`;
    if (pending) {
      const current = pending;
      pending = null;
      current.resolve({ error: exited });
    }
  });
}

function prepare() {
  preparing ||= (async () => {
    udid = await device();
    const destination = `platform=iOS Simulator,id=${udid}`;
    const [app, testRun] = await Promise.all([
      buildApp(destination),
      buildRunner(destination),
      simctl('bootstatus', udid, '-b'),
    ]).catch((error) => {
      stopping = true;
      killAll();
      throw error;
    });
    if (stopping) throw new Error('The screen driver is stopping');
    appBundleId = app.bundleId;
    await simctl('uninstall', udid, app.bundleId);
    await simctl('install', udid, app.product);
    await startRunner(testRun, destination, app.bundleId);
  })();
  return preparing;
}

async function drive(command) {
  await prepare();
  assert.ok(!exited, exited);
  const numbered = { ...command, id: nextCommandId++ };
  const result = await new Promise((resolve) => {
    pending = { command: numbered, sent: false, resolve };
  });
  assert.ok(!result.error, `UI test runner: ${command.action} failed: ${result.error}`);
  return result.elements;
}

async function launch(screen) {
  await drive({ action: 'launch', screen });
}

async function assertStarts(screen) {
  await prepare();
  const started = await simctl('launch', '--terminate-running-process', udid, appBundleId, '-screen', screen);
  await new Promise((resolve) => setTimeout(resolve, 2000));
  try {
    process.kill(Number(started.split(':').pop()), 0);
  } catch {
    throw new Error(`The app quit when started with -screen ${screen}.`);
  }
}

function snapshot() {
  return drive({ action: 'snapshot' });
}

async function screenshot(file) {
  await snapshot();
  await simctl('io', udid, 'screenshot', '--type=png', file);
}

async function stop() {
  stopping = true;
  if (!preparing) return;
  if (!child) killAll();
  await preparing.catch(() => {});
  if (child && !exited) {
    const closed = new Promise((resolve) => child.once('close', resolve));
    pending = { command: { action: 'quit', id: nextCommandId++ }, sent: false, resolve: () => {} };
    const timer = setTimeout(() => { killTree(child, 'SIGKILL'); terminateApp(); }, 30 * 1000);
    await closed;
    clearTimeout(timer);
  }
  killAll();
  if (server) {
    server.closeAllConnections();
    await new Promise((resolve) => server.close(resolve));
  }
}

module.exports = { assertStarts, launch, snapshot, screenshot, stop };
