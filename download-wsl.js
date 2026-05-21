const fs = require('fs');
const net = require('net');
const tls = require('tls');

const proxyHost = '127.0.0.1';
const proxyPort = 63845;
const host = 'releases.ubuntu.com';
const path = '/24.04.4/ubuntu-24.04.4-wsl-amd64.wsl';
const out = 'ubuntu-24.04.4-wsl-amd64.wsl';
const total = 391541571;
const chunkSize = 8 * 1024 * 1024;

function requestRange(start, end) {
  return new Promise((resolve, reject) => {
    const socket = net.connect(proxyPort, proxyHost, () => {
      socket.write(`CONNECT ${host}:443 HTTP/1.1\r\nHost: ${host}:443\r\n\r\n`);
    });

    let connectBuffer = Buffer.alloc(0);
    socket.on('data', function onConnect(data) {
      connectBuffer = Buffer.concat([connectBuffer, data]);
      const boundary = connectBuffer.indexOf('\r\n\r\n');
      if (boundary < 0) return;

      const header = connectBuffer.slice(0, boundary).toString();
      if (!header.startsWith('HTTP/1.1 200')) {
        reject(new Error(header));
        socket.destroy();
        return;
      }

      socket.removeListener('data', onConnect);
      const tlsSocket = tls.connect(
        { socket, servername: host, rejectUnauthorized: false },
        () => {
          tlsSocket.write(
            `GET ${path} HTTP/1.1\r\n` +
              `Host: ${host}\r\n` +
              `Range: bytes=${start}-${end}\r\n` +
              `Accept-Encoding: identity\r\n` +
              `Connection: close\r\n\r\n`,
          );
        },
      );

      let responseBuffer = Buffer.alloc(0);
      let bodyStarted = false;
      const chunks = [];

      tlsSocket.on('data', (chunk) => {
        if (!bodyStarted) {
          responseBuffer = Buffer.concat([responseBuffer, chunk]);
          const responseBoundary = responseBuffer.indexOf('\r\n\r\n');
          if (responseBoundary < 0) return;

          const responseHeader = responseBuffer.slice(0, responseBoundary).toString();
          if (!responseHeader.startsWith('HTTP/1.1 206')) {
            reject(new Error(responseHeader));
            tlsSocket.destroy();
            return;
          }

          bodyStarted = true;
          const firstBody = responseBuffer.slice(responseBoundary + 4);
          if (firstBody.length) chunks.push(firstBody);
        } else {
          chunks.push(chunk);
        }
      });

      tlsSocket.on('end', () => resolve(Buffer.concat(chunks)));
      tlsSocket.on('error', reject);
    });

    socket.on('error', reject);
  });
}

(async () => {
  const fd = fs.openSync(out, 'w');
  fs.ftruncateSync(fd, total);

  for (let start = 0; start < total; start += chunkSize) {
    const end = Math.min(total - 1, start + chunkSize - 1);
    let data;

    for (let attempt = 1; attempt <= 5; attempt += 1) {
      try {
        data = await requestRange(start, end);
        if (data.length !== end - start + 1) {
          throw new Error(`short range ${start}-${end}: ${data.length}`);
        }
        break;
      } catch (error) {
        if (attempt === 5) throw error;
        await new Promise((resolve) => setTimeout(resolve, 1000 * attempt));
      }
    }

    fs.writeSync(fd, data, 0, data.length, start);
    process.stdout.write(`\r${((end + 1) / total * 100).toFixed(1)}%`);
  }

  fs.closeSync(fd);
  process.stdout.write('\n');
})();
