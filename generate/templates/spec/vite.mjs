import assert from 'node:assert/strict';
import test from 'node:test';
import { createServer } from 'vite';

test('GET / serves the root HTML shell', async () => {
  const server = await createServer({ server: { host: '127.0.0.1', port: 0 } });
  try {
    await server.listen();
    const { port } = server.httpServer.address();
    const response = await fetch(`http://127.0.0.1:${port}/`, { redirect: 'manual' });
    const body = await response.text();
    assert.equal(response.status, 200);
    assert.ok(body.includes('id="root"'));
  } finally {
    await server.close();
  }
});
