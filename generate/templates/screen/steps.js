'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { AfterAll, Given, Then } = require('@cucumber/cucumber');
const driver = require('./driver');

const STEP = { timeout: 115 * 1000 };
const CAPTURE_NAME = /^[A-Za-z0-9][A-Za-z0-9._-]*$/;

function parseWait(raw) {
  if (raw === undefined || raw === '') return 8 * 1000;
  const ms = Number(raw);
  assert.ok(
    raw.trim() !== '' && Number.isFinite(ms) && ms >= 0,
    `KOGEN_SCREEN_WAIT_MS must be a non-negative number, not ${raw}`,
  );
  return ms;
}

const WAIT = parseWait(process.env.KOGEN_SCREEN_WAIT_MS);

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

async function until(met) {
  let deadline = null;
  for (;;) {
    const elements = await driver.snapshot();
    if (met(elements)) return;
    if (deadline === null) deadline = Date.now() + WAIT;
    if (Date.now() >= deadline) {
      const shown = elements.filter((e) => e.id || e.label || e.value)
        .map(({ id, label, value, x, y, width, height }) => ({ id, label, value, frame: [x, y, width, height] }));
      assert.fail(`The screen did not reach this; on it: ${JSON.stringify(shown)}`);
    }
    await sleep(250);
  }
}

const visible = (element) => element.width > 0 && element.height > 0;

function matches(elements, id) {
  if (!id) return [];
  return elements.slice(1).filter((element) => element.id === id && visible(element));
}

function find(elements, id) {
  const found = matches(elements, id);
  return found.length === 1 ? found[0] : undefined;
}

function isAncestor(elements, outer, inner) {
  const seen = new Set();
  let index = inner.parent;
  while (Number.isInteger(index) && index >= 0 && index < elements.length && !seen.has(index)) {
    seen.add(index);
    if (elements[index] === outer) return true;
    index = elements[index].parent;
  }
  return false;
}

const one = (id, met) => {
  assert.ok(id !== '', 'Accessibility identifier must not be empty');
  return until((elements) => {
    const element = find(elements, id);
    return element !== undefined && met(element, elements[0]);
  });
};

const two = (firstId, secondId, met) => {
  assert.ok(firstId !== '' && secondId !== '', 'Accessibility identifier must not be empty');
  return until((elements) => {
    const first = find(elements, firstId);
    const second = find(elements, secondId);
    return first !== undefined && second !== undefined && met(first, second, elements);
  });
};

const about = (a, b) => Math.abs(a - b) <= 1;
const between = (value, least, most) => value >= least - 0.5 && value <= most + 0.5;
const right = (e) => e.x + e.width;
const bottom = (e) => e.y + e.height;
const middle = (e) => e.y + e.height / 2;
const within = (a, b) => a.x >= b.x - 0.5 && a.y >= b.y - 0.5
  && right(a) <= right(b) + 0.5 && bottom(a) <= bottom(b) + 0.5;
const overlapsVertically = (a, b) => bottom(a) > b.y && bottom(b) > a.y;

const fromEdge = {
  left: (e, screen) => e.x - screen.x,
  right: (e, screen) => right(screen) - right(e),
  top: (e, screen) => e.y - screen.y,
  bottom: (e, screen) => bottom(screen) - bottom(e),
};

AfterAll(STEP, () => driver.stop());

Given('the app starts showing {string}', STEP, (screen) => driver.launch(screen));

Then('{string} is shown', STEP, (id) => {
  assert.ok(id !== '', 'Accessibility identifier must not be empty');
  return until((elements) => find(elements, id) !== undefined);
});

Then('{string} is not shown', STEP, (id) => {
  assert.ok(id !== '', 'Accessibility identifier must not be empty');
  return until((elements) => matches(elements, id).length === 0);
});

Then('{string} is inside {string}', STEP, (id, outer) => two(
  id,
  outer,
  (a, b, elements) => a !== b && !isAncestor(elements, a, b) && within(a, b),
));

Then('{string} is below {string}', STEP, (id, upper) => two(id, upper, (a, b) => a.y >= bottom(b) - 0.5));

Then('{string} is on the first screenful', STEP, (id) => one(id, within));

Then('{string} is {int} points wide', STEP, (id, points) => one(id, (e) => about(e.width, points)));

Then('{string} is {int} points tall', STEP, (id, points) => one(id, (e) => about(e.height, points)));

Then('{string} is at most {int} points tall', STEP, (id, points) => one(id, (e) => e.height <= points + 0.5));

Then('{string} is {int} points from the {word} edge of the screen', STEP, (id, points, edge) => {
  assert.ok(Object.hasOwn(fromEdge, edge), `The edge is left, right, top or bottom, not ${edge}`);
  return one(id, (e, screen) => about(fromEdge[edge](e, screen), points));
});

Then('{string} starts at the same left edge as {string}', STEP,
  (id, other) => two(id, other, (a, b) => about(a.x, b.x)));

Then('the top of {string} is {int} points below the top of {string}', STEP,
  (id, points, upper) => two(id, upper, (a, b) => about(a.y - b.y, points)));

Then('the top of {string} is {int} to {int} points below the bottom of {string}', STEP,
  (id, least, most, upper) => two(id, upper, (a, b) => between(a.y - bottom(b), least, most)));

Then('the gap from {string} to {string} on its right is {int} to {int} points', STEP,
  (id, next, least, most) => two(
    id,
    next,
    (a, b) => overlapsVertically(a, b) && between(b.x - right(a), least, most),
  ));

Then('the middle of {string} is level with the middle of {string}', STEP,
  (id, other) => two(id, other, (a, b) => Math.abs(middle(a) - middle(b)) <= 3));

Then('the screen is captured as {string}', STEP, async (name) => {
  assert.match(name, CAPTURE_NAME, `Invalid capture name: ${name}`);
  const folder = process.env.KOGEN_CAPTURE_DIR;
  if (!folder) return;
  fs.mkdirSync(folder, { recursive: true });
  await driver.screenshot(path.resolve(folder, `${name}.png`));
});
