'use strict';

// Stand-in xcodegen, xcodebuild, xcrun, plutil and UI test runner. No Xcode is used.
const { spawn, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const http = require('node:http');
const path = require('node:path');

const [tool, ...args] = process.argv.slice(2);
const env = process.env;
const BUNDLE = 'com.example.probe';

const log = (entry) => fs.appendFileSync(env.TOOL_LOG, `${JSON.stringify({ at: Date.now(), ...entry })}\n`);
const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
const outdirPresent = () => Boolean(env.OUT_DIR) && fs.existsSync(env.OUT_DIR);

function request(url, body) {
  return new Promise((resolve, reject) => {
    const sent = http.request(url, { method: body === undefined ? 'GET' : 'POST' }, (response) => {
      let data = '';
      response.setEncoding('utf8');
      response.on('data', (chunk) => { data += chunk; });
      response.on('end', () => resolve({ status: response.statusCode, data }));
    });
    sent.on('error', reject);
    sent.end(body);
  });
}

async function runner() {
  const base = env.TEST_RUNNER_SCREEN_CONTROL_URL;
  for (;;) {
    const next = await request(`${base}/next`);
    if (next.status === 204) {
      await sleep(20);
      continue;
    }
    const command = JSON.parse(next.data);
    log({ tool: 'runner', args: [command.action, command.screen || ''], outdir: outdirPresent() });
    if (command.action === 'quit') return;
    const reply = command.action === 'snapshot' && env.SNAPSHOT === 'not running'
      ? { id: command.id, error: `Application ${BUNDLE} is not running` }
      : { id: command.id, elements: [{ parent: -1, id: '', label: '', value: '', x: 0, y: 0, width: 393, height: 852 }] };
    await request(`${base}/result`, JSON.stringify(reply));
  }
}

async function xcodebuild() {
  if (args[0] === 'build') {
    if (env.HOLD) {
      fs.writeFileSync(env.HOLD, '');
      for (let i = 0; i < 1200 && fs.existsSync(env.HOLD); i++) await sleep(50);
    }
    if (env.BUILD === 'fails') {
      process.stderr.write("Compiling App.swift\nSources/App.swift:7:5: error: cannot find 'missing' in scope\n");
      process.exitCode = 65;
      return;
    }
    const app = path.join('build', 'Build', 'Products', 'Debug-iphonesimulator', 'probe.app');
    fs.mkdirSync(app, { recursive: true });
    fs.writeFileSync(path.join(app, 'Info.plist'), 'plist\n');
  } else if (args[0] === 'build-for-testing') {
    const products = path.join('build', 'screen-driver', 'derived', 'Build', 'Products');
    fs.mkdirSync(products, { recursive: true });
    fs.writeFileSync(path.join(products, 'ScreenDriver.xctestrun'), 'run\n');
  } else if (args[0] === 'test-without-building') {
    await runner();
  }
}

// One file checks the approved picture; three are picture, capture and side-by-side.
function swift() {
  const files = args.slice(2);
  const read = (file) => fs.readFileSync(file, 'utf8');
  if (files.length === 1) {
    if (read(files[0]).startsWith('unreadable')) {
      process.stderr.write(`Cannot read image: ${files[0]}\n`);
      process.exitCode = 1;
    }
    return;
  }
  const [picture, capture, side] = files;
  if (read(capture).startsWith('black')) {
    process.stderr.write(`The screen is black: ${capture}\n`);
    process.exitCode = 2;
    return;
  }
  fs.writeFileSync(side, `side-by-side of ${read(picture)} and ${read(capture)}`);
}

// The nth screenshot of a run writes the nth word of CAPTURES; the last word repeats.
function screenshot() {
  const taken = fs.readFileSync(env.TOOL_LOG, 'utf8').split('\n').filter(Boolean)
    .map((line) => JSON.parse(line))
    .filter((entry) => entry.tool === 'xcrun' && entry.args[1] === 'io').length;
  const words = (env.CAPTURES || 'lit').split(',');
  fs.writeFileSync(args[args.length - 1], words[Math.min(taken, words.length) - 1]);
}

function launch() {
  let pid = process.ppid;
  if (env.APP === 'exited') pid = spawnSync('true').pid;
  if (env.APP === 'quits') {
    const app = spawn('sleep', ['1'], { detached: true, stdio: 'ignore' });
    app.unref();
    pid = app.pid;
  }
  process.stdout.write(`${BUNDLE}: ${pid}\n`);
}

async function main() {
  log({ tool, args, outdir: outdirPresent() });
  if (tool === 'plutil') process.stdout.write(`${BUNDLE}\n`);
  if (tool === 'xcodebuild') await xcodebuild();
  if (tool !== 'xcrun') return;
  if (args[0] === 'swift') swift();
  else if (args[1] === 'launch') launch();
  else if (args[1] === 'io') screenshot();
  else if (args[1] === 'list') {
    process.stdout.write(JSON.stringify({
      devices: { 'com.apple.CoreSimulator.SimRuntime.iOS-18-0': [{ name: 'iPhone 17', udid: 'STANDIN-DEFAULT' }] },
    }));
  }
}

main().catch((error) => {
  process.stderr.write(`${error.message}\n`);
  process.exitCode = 1;
});
