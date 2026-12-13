const fs = require('node:fs');
const http = require('node:http');

const LIFETIME = 15000;

if (require.main === module) {
  const [port, pidfile, mode, delay, fifo] = process.argv.slice(2);

  fs.writeFileSync(pidfile, String(process.pid));
  if (fifo) fs.writeFileSync(fifo, 'started\n');

  setTimeout(() => {
    fs.writeFileSync(pidfile + '.expired', '');
    process.exit(0);
  }, Number(delay) + LIFETIME);

  if (mode === 'never') {
    setInterval(() => {}, 1 << 30);
  } else {
    const server = http.createServer((req, res) => {
      if (mode === 'ok') {
        res.setHeader('content-type', 'text/plain');
        res.end('ok');
        return;
      }
      if (mode === 'wrong') {
        res.end('nope', () => process.exit(0));
        return;
      }
      res.writeHead(302, { location: mode.slice('redirect='.length) });
      res.end('', () => process.exit(0));
    });
    setTimeout(() => server.listen(Number(port), '127.0.0.1'), Number(delay));
  }
}
