import { readFile, writeFile } from 'node:fs/promises';
import { resolve } from 'node:path';
import { pathToFileURL } from 'node:url';
import { buildDiscoverability } from './discoverability.mjs';

const outputDir = resolve('build');
const [template, { renderPage }] = await Promise.all([
  readFile(resolve(outputDir, 'index.html'), 'utf8'),
  import(pathToFileURL(resolve('server-dist/entry-server.js')).href)
]);

const markup = renderPage();
if (!template.includes('<div id="root"></div>')) {
  throw new Error('Static page template is missing the React root');
}
const { html, sitemap, sitemapUrl } = buildDiscoverability(template);
await writeFile(resolve(outputDir, 'index.html'), html.replace('<div id="root"></div>', `<div id="root">${markup}</div>`));
if (sitemap) {
  const robots = await readFile(resolve(outputDir, 'robots.txt'), 'utf8');
  await Promise.all([
    writeFile(resolve(outputDir, 'sitemap.xml'), sitemap),
    writeFile(resolve(outputDir, 'robots.txt'), `${robots.trimEnd()}\nSitemap: ${sitemapUrl}\n`),
  ]);
}
