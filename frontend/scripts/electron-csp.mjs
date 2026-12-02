import { readFile, writeFile } from 'node:fs/promises';
import { createHash } from 'node:crypto';
for (const name of ['index.html','hud.html']) {
  const file = new URL(`../dist-electron/${name}`, import.meta.url);
  let html = await readFile(file,'utf8');
  const hashes = [...html.matchAll(/<script\b([^>]*)>([\s\S]*?)<\/script>/gi)]
    .filter(([,attributes])=>!(/\bsrc\s*=/.test(attributes)))
    .map(([, ,source])=>`'sha256-${createHash('sha256').update(source).digest('base64')}'`);
  const policy = `default-src 'none'; script-src 'self' ${hashes.join(' ')}; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self'; connect-src 'none'; base-uri 'none'; form-action 'none'; frame-src 'none'`;
  html = html.replace(/<head>/i,`<head><meta http-equiv="Content-Security-Policy" content="${policy}">`);
  await writeFile(file,html);
}
