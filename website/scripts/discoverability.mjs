import { isIP } from 'node:net';

const previewBlock = '<!-- hawp-discoverability -->\n    <meta name="robots" content="noindex, follow" />\n    <!-- /hawp-discoverability -->';
const cardAlt = 'HAWP: Shape the work before execution begins. A five-node diagram sits beside the Human-AI Workflow Protocol title.';

const releaseOrigin = (value) => {
  if (!value || !/^https:\/\/[a-z0-9.-]+\/?$/i.test(value)) {
    throw new Error('HAWP_SITE_ORIGIN must be an owner-verified HTTPS origin with no port or path.');
  }
  const { hostname } = new URL(value);
  const labels = hostname.split('.');
  if (
    labels.length < 2 ||
    isIP(hostname) ||
    labels.some((x) => !/^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/.test(x)) ||
    /(?:^|[.-])(?:localhost|local|internal|test|invalid|dev|development|preview|staging|sandbox|qa)(?:[.-]|$)/.test(hostname)
  ) {
    throw new Error('HAWP_SITE_ORIGIN cannot be a local, IP-address, or preview host.');
  }
  return `https://${hostname}/`;
};

export const buildDiscoverability = (template, env = process.env) => {
  if (!template.includes(previewBlock)) throw new Error('Static page template is missing the HAWP preview metadata.');
  const mode = env.HAWP_SITE_MODE ?? 'preview';
  if (mode === 'preview') return { html: template, sitemap: null };
  if (mode !== 'release') throw new Error('HAWP_SITE_MODE must be preview or release.');
  const site = releaseOrigin(env.HAWP_SITE_ORIGIN);
  const card = `${site}social-card.png`;
  const releaseBlock = [
    `<link rel="canonical" href="${site}" />`,
    `<meta property="og:url" content="${site}" />`,
    `<meta property="og:image" content="${card}" />`,
    '<meta property="og:image:type" content="image/png" />',
    '<meta property="og:image:width" content="1200" />',
    '<meta property="og:image:height" content="630" />',
    `<meta property="og:image:alt" content="${cardAlt}" />`,
    `<meta name="twitter:image" content="${card}" />`,
    `<meta name="twitter:image:alt" content="${cardAlt}" />`,
  ].join('\n    ');
  const html = template.replace(previewBlock, releaseBlock)
    .replace('<meta name="twitter:card" content="summary" />', '<meta name="twitter:card" content="summary_large_image" />');
  const sitemap = '<?xml version="1.0" encoding="UTF-8"?>\n'
    + '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n'
    + `  <url><loc>${site}</loc></url>\n</urlset>\n`;
  return { html, sitemap, sitemapUrl: `${site}sitemap.xml` };
};
