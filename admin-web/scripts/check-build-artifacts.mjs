import fs from 'node:fs';
import path from 'node:path';

const root = process.cwd();
const distRoot = path.join(root, 'dist');
const scannedExtensions = new Set(['.html', '.js', '.css', '.json', '.svg']);
const errors = [];

const forbiddenPatterns = [
  {
    pattern:
      /(?:https?:)?\/\/(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1\]|\[0:0:0:0:0:0:0:1\])(?::\d+)?(?:[/?#"'`\s]|$)/i,
    message: 'contains localhost or loopback URL'
  },
  {
    pattern:
      /https?:\/\/(?:10\.\d{1,3}\.\d{1,3}\.\d{1,3}|172\.(?:1[6-9]|2\d|3[01])\.\d{1,3}\.\d{1,3}|192\.168\.\d{1,3}\.\d{1,3})(?::\d+)?/i,
    message: 'contains private network URL'
  },
  {
    pattern: /https?:\/\/[^"'`\s]*example\.(?:com|net|org)\b/i,
    message: 'contains placeholder example domain'
  },
  {
    pattern: /https?:\/\/[^"'`\s]*(?:mock|apifox)[^"'`\s]*/i,
    message: 'contains mock API URL'
  }
];

if (!fs.existsSync(distRoot)) {
  errors.push('dist not found. Run pnpm build or pnpm build:test first.');
} else {
  for (const file of listArtifactFiles(distRoot)) {
    const content = fs.readFileSync(file, 'utf8');
    for (const item of forbiddenPatterns) {
      const sanitized = stripKnownVendorFallbacks(content);
      if (item.pattern.test(sanitized)) {
        errors.push(`${path.relative(root, file)} ${item.message}`);
      }
    }
  }
}

if (errors.length) {
  console.error('Admin web build artifact check failed:');
  for (const err of errors) {
    console.error(`- ${err}`);
  }
  process.exit(1);
}

console.log('Admin web build artifact check passed.');

function listArtifactFiles(dir) {
  const files = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const file = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      files.push(...listArtifactFiles(file));
      continue;
    }
    if (entry.isFile() && scannedExtensions.has(path.extname(entry.name))) {
      files.push(file);
    }
  }
  return files.sort();
}

function stripKnownVendorFallbacks(content) {
  // Axios embeds this URL fallback for non-browser URL parsing. It is not a configured service endpoint.
  return content.replaceAll('http://localhost`,Pk={', 'vendor-url-fallback`,Pk={');
}
