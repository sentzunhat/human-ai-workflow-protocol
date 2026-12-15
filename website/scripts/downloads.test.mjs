import { test } from 'node:test';
import assert from 'node:assert/strict';
import { githubUrl, resolveDownload } from '../src/lib/content/site.ts';

const release = {
  tag_name: '0.0.24',
  html_url: `${githubUrl}/releases/tag/0.0.24`,
  assets: [{ name: 'hawp-darwin-arm64', browser_download_url: `${githubUrl}/releases/download/0.0.24/hawp-darwin-arm64` }],
};

test('uses the release asset when it is available', () => {
  assert.deepEqual(resolveDownload(release, 'hawp-darwin-arm64'), {
    href: release.assets[0].browser_download_url, direct: true,
  });
});

test('links to GitHub releases if the lookup fails or the asset is missing', () => {
  assert.deepEqual(resolveDownload(null, 'hawp-darwin-arm64'), {
    href: `${githubUrl}/releases`, direct: false,
  });
  assert.deepEqual(resolveDownload(release, 'missing-asset'), {
    href: release.html_url, direct: false,
  });
});
