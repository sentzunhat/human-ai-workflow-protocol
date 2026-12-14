import { readFileSync } from 'node:fs';
import test from 'node:test';
import assert from 'node:assert/strict';
import { buildDiscoverability } from './discoverability.mjs';

const template = readFileSync(new URL('../index.html', import.meta.url), 'utf8');
const synthetic = 'https://www.hawp-release.example.org';

test('default and explicit preview builds suppress release metadata, even with an origin present', () => {
  for (const env of [{}, { HAWP_SITE_MODE: 'preview', HAWP_SITE_ORIGIN: synthetic }, { HAWP_SITE_ORIGIN: synthetic }]) {
    const { html, sitemap } = buildDiscoverability(template, env);
    assert.match(html, /name="robots" content="noindex, follow"/);
    assert.doesNotMatch(html, /rel="canonical"|og:url|og:image|twitter:image/);
    assert.equal(sitemap, null);
  }
});

test('release emits matching canonical, absolute card, alt text, and sitemap', () => {
  const { html, sitemap, sitemapUrl } = buildDiscoverability(template, { HAWP_SITE_MODE: 'release', HAWP_SITE_ORIGIN: synthetic });
  assert.doesNotMatch(html, /noindex/);
  assert.ok(html.includes(`rel="canonical" href="${synthetic}/"`));
  assert.ok(html.includes(`property="og:url" content="${synthetic}/"`));
  for (const tag of ['property="og:image"', 'name="twitter:image"']) {
    assert.ok(html.includes(`${tag} content="${synthetic}/social-card.png"`));
  }
  for (const tag of ['property="og:image:alt"', 'name="twitter:image:alt"']) {
    assert.ok(html.includes(`${tag} content="HAWP: Shape the work`));
  }
  assert.match(html, /summary_large_image/);
  assert.ok(sitemap.includes(`<loc>${synthetic}/</loc>`));
  assert.equal(sitemapUrl, `${synthetic}/sitemap.xml`);
});

test('misconfigured modes and local/preview or decorated release origins fail closed', () => {
  for (const value of [undefined, '', 'http://example.org', 'https://dev.hawp.online', 'https://preview-hawp.example.org',
    'https://staging.example.org', 'https://localhost', 'https://127.0.0.1', 'https://example.org:443',
    'https://example.org/path', 'https://example.org?q=1', 'https://a@example.org', 'https://example.org#test',
    'https://example.org.', 'https://0x7f000001', 'https://[::1]']) {
    assert.throws(() => buildDiscoverability(template, { HAWP_SITE_MODE: 'release', HAWP_SITE_ORIGIN: value }));
  }
  assert.throws(() => buildDiscoverability(template, { HAWP_SITE_MODE: 'production' }));
});
