// GitHub falso para las pruebas de punta a punta: publica la versión v9.9.9
// con una verificación que no coincide, así se prueba la búsqueda y el aviso
// de descarga dañada sin reemplazar el programa de las pruebas.
import { createServer } from 'node:http';

const puerto = Number(process.argv[2] ?? 8498);
const base = `http://127.0.0.1:${puerto}`;

createServer((req, res) => {
  if (req.url === '/repos/x/y/releases/latest') {
    res.setHeader('Content-Type', 'application/json');
    res.end(
      JSON.stringify({
        tag_name: 'v9.9.9',
        published_at: '2026-12-10T15:00:00Z',
        body: '### Agregado\n\n- Botón para buscar actualizaciones,\n  con las novedades de cada versión.\n',
        assets: [
          { name: 'cicles-merlone-linux-amd64', browser_download_url: `${base}/programa` },
          { name: 'cicles-merlone-linux-arm64', browser_download_url: `${base}/programa` },
          { name: 'CiclesMerlone-windows-amd64.exe', browser_download_url: `${base}/programa` },
          { name: 'SHA256SUMS.txt', browser_download_url: `${base}/sumas` },
        ],
      }),
    );
  } else if (req.url === '/programa') {
    res.end('no es un programa');
  } else if (req.url === '/sumas') {
    const cero = '0'.repeat(64);
    res.end(
      `${cero}  cicles-merlone-linux-amd64\n${cero}  cicles-merlone-linux-arm64\n${cero}  CiclesMerlone-windows-amd64.exe\n`,
    );
  } else if (req.url === '/salud') {
    res.end('ok');
  } else {
    res.statusCode = 404;
    res.end();
  }
}).listen(puerto, '127.0.0.1');
