// Borra la interfaz compilada anterior (internal/web/dist) conservando
// .gitkeep, que tiene que existir para que Go compile aunque no haya interfaz.
import { readdirSync, rmSync } from 'node:fs';
import { join } from 'node:path';

const dist = new URL('../../internal/web/dist/', import.meta.url).pathname;
for (const nombre of readdirSync(dist)) {
  if (nombre !== '.gitkeep') rmSync(join(dist, nombre), { recursive: true, force: true });
}
