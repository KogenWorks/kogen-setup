'use strict';

const assert = require('node:assert/strict');
const { execFileSync, spawn, spawnSync } = require('node:child_process');
const crypto = require('node:crypto');
const fs = require('node:fs');
const http = require('node:http');
const net = require('node:net');
const os = require('node:os');
const path = require('node:path');
const { Given, When, Then, After } = require('@cucumber/cucumber');

const P = 'generated-ios-apps-show-one-screen: ';
const TAG = '@generated-ios-apps-show-one-screen';
const STEP = { timeout: 115 * 1000 };
const TOOL = path.join(__dirname, 'generated-ios-apps-show-one-screen__standins', 'tool.js');
const BUILD_TOOLS = ['xcodegen', 'xcodebuild', 'plutil'];

let binary = null;

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
const quote = (text) => `'${text.replaceAll("'", `'\\''`)}'`;
const tmp = (world, name) => fs.mkdtempSync(path.join(world.root, `${name}-`));
const udid = () => `ACCEPTANCE-${crypto.randomUUID()}`;
const read = (file) => (fs.existsSync(file) ? fs.readFileSync(file, 'utf8') : null);

function buildSetup() {
  if (binary) return binary;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-screen-bin-'));
  const out = path.join(dir, 'kogen-setup');
  execFileSync('go', ['build', '-o', out, './cmd/kogen-setup'], { stdio: ['ignore', 'pipe', 'pipe'] });
  process.on('exit', () => fs.rmSync(dir, { recursive: true, force: true }));
  binary = out;
  return binary;
}

function prepare(world) {
  world.root = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-screen-')));
  world.children = [];
  world.holds = [];
  world.servers = [];
  world.tools = tmp(world, 'tools');
  for (const name of ['xcodegen', 'xcodebuild', 'xcrun', 'plutil']) {
    fs.writeFileSync(path.join(world.tools, name),
      `#!/bin/sh\nexec ${quote(process.execPath)} ${quote(TOOL)} ${name} "$@"\n`, { mode: 0o755 });
  }
  fs.symlinkSync(process.execPath, path.join(world.tools, 'node'));
  buildSetup();
}

async function generate(world, stack) {
  const menu = http.createServer((request, response) => {
    response.end(JSON.stringify({
      starting_points: [{ commands: { create: 'mkdir -p {{app}}', build: 'true', test: 'true', run: 'true' } }],
    }));
  });
  await new Promise((resolve) => menu.listen(0, '127.0.0.1', resolve));
  const target = tmp(world, 'target');
  try {
    const child = spawn('/bin/sh', ['-c', 'umask 022; exec "$0" "$@"', binary, 'generate', '--menu',
      `http://127.0.0.1:${menu.address().port}/`, stack, 'probe', target], { stdio: ['ignore', 'pipe', 'pipe'] });
    let stdout = '';
    let stderr = '';
    child.stdout.on('data', (data) => { stdout += data; });
    child.stderr.on('data', (data) => { stderr += data; });
    const code = await new Promise((resolve) => child.on('close', resolve));
    assert.equal(code, 0, `generate ${stack}: ${stderr}`);
    return JSON.parse(stdout).path;
  } finally {
    menu.closeAllConnections();
    menu.close();
  }
}

function copyApp(world, app) {
  const copy = path.join(tmp(world, 'copy'), 'probe');
  fs.cpSync(app, copy, { recursive: true });
  return copy;
}

// One case folder holds the approved picture, the output folder and the tool log.
function workspace(world, { output = true, stale = false } = {}) {
  const dir = tmp(world, 'case');
  const work = { dir, picture: path.join(dir, 'approved.png'), out: path.join(dir, 'shots'), home: path.join(dir, 'home') };
  fs.mkdirSync(work.home);
  fs.writeFileSync(work.picture, 'approved');
  if (output) fs.mkdirSync(work.out);
  if (stale) fs.writeFileSync(path.join(work.out, 'taskDetail-side.png'), 'stale');
  return work;
}

function start(world, app, work, args, env = {}) {
  const logFile = path.join(tmp(world, 'log'), 'calls');
  fs.writeFileSync(logFile, '');
  const environment = {
    PATH: `${world.tools}:/usr/bin:/bin`,
    HOME: work.home,
    TOOL_LOG: logFile,
    OUT_DIR: work.out,
    KOGEN_SIMULATOR_UDID: udid(),
    ...env,
  };
  for (const key of Object.keys(environment)) {
    if (environment[key] === undefined) delete environment[key];
  }
  const script = path.join(app, 'scripts', 'screen');
  const run = { work, logFile, stderr: '', finished: false, missing: !fs.existsSync(script) };
  run.calls = () => fs.readFileSync(logFile, 'utf8').split('\n').filter(Boolean).map((line) => JSON.parse(line));
  const child = spawn(script, args, { cwd: work.dir, env: environment, stdio: ['ignore', 'ignore', 'pipe'] });
  run.child = child;
  world.children.push(child);
  child.stderr.on('data', (data) => { run.stderr += data; });
  const timer = setTimeout(() => child.kill('SIGKILL'), 45 * 1000);
  run.done = new Promise((resolve) => {
    const end = (code) => {
      clearTimeout(timer);
      run.finished = true;
      run.code = code;
      resolve(run);
    };
    child.on('error', (error) => { run.stderr += error.message; end(null); });
    child.on('close', end);
  });
  return run;
}

const screen = (world, app, work, env) => start(world, app, work, ['taskDetail', work.picture, work.out], env).done;

const ran = (run) => assert.ok(!run.missing, 'the generated app has no scripts/screen');
const isLaunch = (call) => call.tool === 'xcrun' && call.args[0] === 'simctl' && call.args[1] === 'launch';
const isShot = (call) => call.tool === 'xcrun' && call.args[1] === 'io';
const isRunner = (action) => (call) => call.tool === 'runner' && call.args[0] === action;
const isBuild = (call) => call.tool === 'xcodebuild' && call.args[0] === 'build';
const buildOrSimulator = (call) => BUILD_TOOLS.includes(call.tool) || call.tool === 'runner'
  || (call.tool === 'xcrun' && call.args[0] !== 'swift');
const side = (run) => path.join(run.work.out, 'taskDetail-side.png');

function assertPlain(run, label) {
  ran(run);
  assert.ok(run.code !== null && run.code !== 0, `${label}: exit ${run.code}, stderr ${run.stderr}`);
  assert.ok(run.stderr.trim(), `${label}: no error printed`);
  assert.doesNotMatch(run.stderr, /^\s+at /m, `${label}: not a plain message: ${run.stderr}`);
}

// Starts a run that stays in its build until release() is called.
async function hold(world, app, work, env = {}) {
  const until = Date.now() + 30 * 1000;
  for (;;) {
    const marker = path.join(tmp(world, 'hold'), 'building');
    world.holds.push(marker);
    const run = start(world, app, work, ['taskDetail', work.picture, work.out], { ...env, HOLD: marker });
    while (!fs.existsSync(marker) && !run.finished) await sleep(20);
    if (fs.existsSync(marker)) {
      run.release = () => fs.rmSync(marker, { force: true });
      return run;
    }
    // Another process on this host may hold the same user's default simulator for a moment.
    ran(run);
    assert.ok(Date.now() < until, `the first run never reached the build: exit ${run.code} ${run.stderr}`);
    await sleep(500);
  }
}

After({ tags: TAG }, async function () {
  for (const marker of this.holds || []) fs.rmSync(marker, { force: true });
  for (const child of this.children || []) {
    if (child.exitCode === null && child.signalCode === null) child.kill('SIGTERM');
  }
  for (const server of this.servers || []) server.close();
  await sleep(100);
  if (this.root) fs.rmSync(this.root, { recursive: true, force: true, maxRetries: 3 });
});

Given(`${P}kogen-setup built from this checkout with stand-in tools`, STEP, function () {
  prepare(this);
});

Given(`${P}a generated {string} app with stand-in tools`, STEP, async function (stack) {
  prepare(this);
  this.app = await generate(this, stack);
});

When(`${P}apps are generated from a stand-in menu for these stacks:`, STEP, async function (table) {
  this.apps = [];
  for (const { stack } of table.hashes()) this.apps.push({ stack, app: await generate(this, stack) });
});

Then(`${P}only the {string} app has an executable Node script {string} with mode 0755 and the file {string}`,
  STEP, function (ios, command, image) {
    for (const { stack, app } of this.apps) {
      const script = path.join(app, command);
      const swift = path.join(app, image);
      if (stack !== ios) {
        assert.ok(!fs.existsSync(script), `${stack} has ${command}`);
        assert.ok(!fs.existsSync(swift), `${stack} has ${image}`);
        continue;
      }
      assert.ok(fs.existsSync(script), `${stack} has no ${command}`);
      assert.equal(fs.lstatSync(script).mode & 0o777, 0o755, `${command} mode`);
      assert.match(fs.readFileSync(script, 'utf8').split('\n')[0], /^#!.*\bnode\b/, `${command} is not a Node script`);
      assert.ok(fs.existsSync(swift) && fs.lstatSync(swift).isFile(), `${stack} has no ${image}`);
    }
  });

Then(`${P}the repository README documents {string}`, function (command) {
  assert.ok(fs.readFileSync('README.md', 'utf8').includes(command), `README.md does not name ${command}`);
});

When(`${P}the screen command runs for {string} with a readable picture and a new output folder`,
  STEP, async function (id) {
    const work = workspace(this, { output: false });
    this.id = id;
    this.run = await start(this, this.app, work, [id, 'approved.png', 'shots']).done;
  });

Then(`${P}it exits with status {int}`, function (status) {
  ran(this.run);
  assert.equal(this.run.code, status, this.run.stderr);
});

Then(`${P}it built, installed, launched the app with that id, took a screenshot and quit the runner`, function () {
  const calls = this.run.calls();
  const steps = [
    ['build', isBuild],
    ['install', (call) => call.tool === 'xcrun' && call.args[1] === 'install'],
    ['plain simctl launch with -screen and the id',
      (call) => isLaunch(call) && call.args[call.args.indexOf('-screen') + 1] === this.id && call.args.includes('-screen')],
    ['runner launch with the id', (call) => isRunner('launch')(call) && call.args[1] === this.id],
    ['screenshot', isShot],
    ['runner quit', isRunner('quit')],
  ];
  let from = 0;
  for (const [name, matches] of steps) {
    const at = calls.findIndex((call, index) => index >= from && matches(call));
    assert.ok(at >= 0, `missing or out of order: ${name}\n${JSON.stringify(calls.map((c) => [c.tool, ...c.args]))}`);
    from = at + 1;
  }
});

Then(`${P}{string} checked the picture through {string} before any build or simulator call`,
  function (image, command) {
    const calls = this.run.calls();
    const at = calls.findIndex((call) => `${call.tool} ${call.args[0]}` === command && call.args.length === 3);
    assert.ok(at >= 0, 'the picture was not checked');
    assert.ok(!calls.slice(0, at).some(buildOrSimulator), 'a build or simulator call came before the picture check');
    const [, checker, picture] = calls[at].args;
    assert.ok(checker.endsWith(`/features/screen/${image}`), `checked with ${checker}`);
    assert.equal(fs.realpathSync(path.resolve(this.run.work.dir, picture)), this.run.work.picture);
  });

Then(`${P}the output folder, absent until the app had launched, holds {string} and {string}`,
  function (capture, combined) {
    const launched = this.run.calls().find(isRunner('launch'));
    assert.ok(launched, 'the runner never launched the app');
    assert.equal(launched.outdir, false, 'the output folder existed before the app launched');
    assert.equal(read(path.join(this.run.work.out, capture)), 'lit');
    assert.equal(read(path.join(this.run.work.out, combined)), 'side-by-side of approved and lit');
  });

When(`${P}the screen command runs for {string} over an old side-by-side once per case:`,
  STEP, async function (id, table) {
    assert.equal(id, 'taskDetail');
    // One case at a time: runs side by side could draw the same hold port by chance.
    this.cases = new Map();
    for (const row of table.hashes()) {
      const app = copyApp(this, this.app);
      this.cases.set(row.case, await screen(this, app, workspace(this, { stale: true }), {
        CAPTURES: row.captures,
        BUILD: row.build,
        SNAPSHOT: row.snapshot,
        KOGEN_SCREEN_WAIT_MS: row.wait === 'default' ? undefined : row.wait,
      }));
    }
  });

Then(`${P}only case {string} exits 0 and leaves a new side-by-side`, function (name) {
  const run = this.cases.get(name);
  ran(run);
  assert.equal(run.code, 0, `${name}: ${run.stderr}`);
  assert.equal(read(side(run)), 'side-by-side of approved and lit');
  assert.equal(run.calls().filter(isShot).length, 2, `${name}: screenshots`);
});

Then(`${P}every case but {string} exits non-zero and leaves no side-by-side`, function (name) {
  for (const [label, run] of this.cases) {
    if (label === name) continue;
    assertPlain(run, label);
    assert.equal(read(side(run)), null, `${label}: a side-by-side is left: ${run.stderr}`);
  }
});

Then(`${P}case {string} retried 250 ms apart for at least {int} ms and its error names black`,
  function (name, window) {
    const run = this.cases.get(name);
    const shots = run.calls().filter(isShot).map((call) => call.at);
    assert.ok(shots.length >= 3, `${name}: ${shots.length} screenshots`);
    for (let i = 1; i < shots.length; i++) {
      assert.ok(shots[i] - shots[i - 1] >= 240, `${name}: retried after ${shots[i] - shots[i - 1]} ms`);
    }
    // The last capture may start up to one attempt before the window closes.
    assert.ok(shots.at(-1) - shots[0] >= window - 1500, `${name}: gave up after ${shots.at(-1) - shots[0]} ms`);
    assert.match(run.stderr, /black/i);
  });

Then(`${P}case {string} took one screenshot`, function (name) {
  assert.equal(this.cases.get(name).calls().filter(isShot).length, 1);
});

Then(`${P}case {string} prints {string}`, function (name, line) {
  assert.ok(this.cases.get(name).stderr.includes(line), this.cases.get(name).stderr);
});

Then(`${P}every case that started the UI runner told it to quit`, function () {
  for (const [label, run] of this.cases) {
    const calls = run.calls();
    if (!calls.some((call) => call.tool === 'xcodebuild' && call.args[0] === 'test-without-building')) continue;
    assert.ok(calls.some(isRunner('quit')), `${label}: the runner was not told to quit`);
  }
});

When(`${P}the screen command runs for {string} with an app that exits at once and one that quits after 1 second`,
  STEP, async function (id) {
    assert.equal(id, 'taskDetail');
    this.id = id;
    this.runs = [];
    for (const app of ['exited', 'quits']) {
      this.runs.push(await screen(this, copyApp(this, this.app), workspace(this, { stale: true }), { APP: app }));
    }
  });

Then(`${P}each exits non-zero saying {string} and the id`, function (message) {
  for (const run of this.runs) {
    assertPlain(run, 'app quit');
    assert.ok(run.stderr.includes(message), run.stderr);
    assert.ok(run.stderr.includes(this.id), run.stderr);
  }
});

Then(`${P}neither asked the runner to launch, both told it to quit and neither left a side-by-side`, function () {
  for (const run of this.runs) {
    const calls = run.calls();
    assert.ok(!calls.some(isRunner('launch')), 'the runner was asked to launch');
    assert.ok(calls.some(isRunner('quit')), 'the runner was not told to quit');
    assert.equal(read(side(run)), null);
  }
});

Then(`${P}the launch the screen sentences use makes no plain simctl launch`, STEP, function () {
  const logFile = path.join(tmp(this, 'log'), 'calls');
  fs.writeFileSync(logFile, '');
  const driver = path.join(copyApp(this, this.app), 'features', 'screen', 'driver.js');
  const result = spawnSync(process.execPath, ['-e',
    'const d = require(process.argv[1]); d.launch("taskDetail").then(() => d.stop())'
      + '.catch((error) => { console.error(error.message); process.exit(1); })', driver], {
    encoding: 'utf8',
    timeout: 45 * 1000,
    env: { PATH: `${this.tools}:/usr/bin:/bin`, HOME: this.root, TOOL_LOG: logFile, KOGEN_SIMULATOR_UDID: udid() },
  });
  assert.equal(result.status, 0, result.stderr);
  const calls = fs.readFileSync(logFile, 'utf8').split('\n').filter(Boolean).map((line) => JSON.parse(line));
  assert.ok(calls.some(isRunner('launch')), 'the runner was not asked to launch');
  assert.ok(!calls.some(isLaunch), 'driver.launch ran simctl launch');
});

const built = (world) => assert.ok(!world.noCommand, 'the generated app has no scripts/screen');

When(`${P}one run is building and further runs start`, STEP, async function () {
  this.noCommand = !fs.existsSync(path.join(this.app, 'scripts', 'screen'));
  if (this.noCommand) return;
  const other = copyApp(this, this.app);
  const simulator = udid();
  const another = udid();
  const first = await hold(this, this.app, workspace(this), { KOGEN_SIMULATOR_UDID: simulator });
  this.sameSimulator = await screen(this, other, workspace(this), { KOGEN_SIMULATOR_UDID: simulator });
  this.sameRepository = await screen(this, this.app, workspace(this), { KOGEN_SIMULATOR_UDID: another });
  this.unrelated = await screen(this, other, workspace(this), { KOGEN_SIMULATOR_UDID: another, BUILD: 'fails' });
  first.release();
  this.first = await first.done;
});

Then(`${P}a run from another repository for the same simulator exits non-zero without building`, function () {
  built(this);
  assertPlain(this.sameSimulator, 'same simulator');
  assert.ok(!this.sameSimulator.calls().some(buildOrSimulator), 'the refused run built');
});

Then(`${P}a run in the same repository for another simulator exits non-zero without building`, function () {
  built(this);
  assertPlain(this.sameRepository, 'same repository');
  assert.ok(!this.sameRepository.calls().some(buildOrSimulator), 'the refused run built');
});

Then(`${P}a run from another repository for another simulator is not refused`, function () {
  built(this);
  assert.ok(this.unrelated.calls().some(isBuild), `it never built: ${this.unrelated.stderr}`);
});

Then(`${P}the first run still exits 0 with its side-by-side`, function () {
  built(this);
  assert.equal(this.first.code, 0, this.first.stderr);
  assert.equal(read(side(this.first)), 'side-by-side of approved and lit');
});

Then(`${P}with {string} unset, a second run of the same user is refused although its HOME differs`,
  STEP, async function (variable) {
    const unset = { [variable]: undefined };
    const first = await hold(this, this.app, workspace(this), unset);
    const second = await screen(this, copyApp(this, this.app), workspace(this), unset);
    first.release();
    await first.done;
    assertPlain(second, 'same user, simulator unset');
    assert.ok(!second.calls().some(isBuild), 'the refused run built');
    assert.equal(first.code, 0, first.stderr);
  });

Then(`${P}a killed run frees its local port, and another program on that port refuses a run`, STEP, async function () {
  const env = { KOGEN_SIMULATOR_UDID: udid() };
  const first = await hold(this, this.app, workspace(this), env);
  const listed = spawnSync('/usr/sbin/lsof', ['-n', '-P', '-a', '-p', String(first.child.pid), '-iTCP', '-sTCP:LISTEN', '-Fn'],
    { encoding: 'utf8' });
  const addresses = listed.stdout.split('\n').filter((line) => line.startsWith('n')).map((line) => {
    const at = line.lastIndexOf(':');
    const host = line.slice(1, at).replace(/^\[|\]$/g, '');
    return { host: host === '*' ? undefined : host, port: Number(line.slice(at + 1)) };
  });
  assert.ok(addresses.length, 'the building run holds no local port');
  first.child.kill('SIGKILL');
  await first.done;
  first.release();
  for (const { host, port } of addresses) {
    const server = net.createServer();
    await new Promise((resolve, reject) => {
      server.once('error', reject);
      server.listen(port, host, resolve);
    });
    this.servers.push(server);
  }
  const blocked = await screen(this, this.app, workspace(this), env);
  assertPlain(blocked, 'port taken by another program');
  assert.ok(!blocked.calls().some(isBuild), 'the refused run built');
  await Promise.all(this.servers.splice(0).map((server) => new Promise((resolve) => server.close(resolve))));
  const after = await screen(this, this.app, workspace(this), { ...env, BUILD: 'fails' });
  assert.ok(after.calls().some(isBuild), `the hold was not freed: ${after.stderr}`);
});

When(`${P}the screen command is given each refused input:`, STEP, async function (table) {
  this.refused = [];
  for (const { input } of table.hashes()) {
    const work = workspace(this);
    const old = { 'taskDetail.png': 'old capture', 'taskDetail-side.png': 'old side' };
    for (const [name, body] of Object.entries(old)) fs.writeFileSync(path.join(work.out, name), body);
    let args = ['taskDetail', work.picture, work.out];
    const env = {};
    if (input === 'two arguments') args = args.slice(0, 2);
    else if (input === 'four arguments') args = [...args, 'extra'];
    else if (input === 'id with a path') args[0] = '../escape';
    else if (input === 'id starting with a dot') args[0] = '.hidden';
    else if (input === 'missing picture') args[1] = path.join(work.dir, 'absent.png');
    else if (input === 'unreadable picture') fs.writeFileSync(work.picture, 'unreadable');
    else if (input === 'picture is the capture') args[1] = path.join(work.out, 'taskDetail.png');
    else if (input === 'picture is the side-by-side') args[1] = path.join(work.out, 'taskDetail-side.png');
    else if (input === 'picture is an output in other letter case') {
      const other = path.join(work.out, 'TaskDetail-side.png');
      // On a case-sensitive file system this is a different file, so there is nothing to refuse.
      if (!fs.existsSync(other)) continue;
      args[1] = other;
    } else if (input === 'output path is a file') args[2] = work.picture;
    else if (input === 'wait is a word') env.KOGEN_SCREEN_WAIT_MS = 'soon';
    else if (input === 'wait is negative') env.KOGEN_SCREEN_WAIT_MS = '-1';
    else assert.fail(`unknown input ${input}`);
    const run = await start(this, this.app, work, args, env).done;
    this.refused.push({ input, run, old });
  }
});

Then(`${P}each exits non-zero with a plain message and no build or simulator call`, function () {
  for (const { input, run } of this.refused) {
    assertPlain(run, input);
    assert.deepEqual(run.calls().filter(buildOrSimulator).map((c) => [c.tool, ...c.args]), [], input);
  }
});

Then(`${P}none of them wrote, changed or removed a file`, function () {
  for (const { input, run, old } of this.refused) {
    ran(run);
    assert.deepEqual(fs.readdirSync(run.work.dir).sort(), ['approved.png', 'home', 'shots'], input);
    assert.deepEqual(fs.readdirSync(run.work.out).sort(), Object.keys(old).sort(), input);
    for (const [name, body] of Object.entries(old)) assert.equal(read(path.join(run.work.out, name)), body, input);
  }
});
