import fs from 'node:fs';
import path from 'node:path';

const root = process.cwd();
const prototypeDir = path.resolve(root, '../原型图');
const contactDir = path.join(root, 'docs/prototype-contact');
const errors = [];

const sourceFiles = listJpegs(prototypeDir);
const thumbs = listJpegs(path.join(contactDir, 'thumbs'));
const rows = listJpegs(path.join(contactDir, 'rows'));
const crops = listJpegs(path.join(contactDir, 'crops')).filter(file => path.basename(file).endsWith('-375.jpg'));
const hashPreviews = listJpegs(path.join(contactDir, 'hash-previews'));
const allPrototypes = path.join(contactDir, 'all-prototypes.jpg');

if (sourceFiles.length !== 22) {
	errors.push(`expected 22 source prototype images, found ${sourceFiles.length}`);
}
if (thumbs.length !== sourceFiles.length) {
	errors.push(`expected ${sourceFiles.length} prototype thumbs, found ${thumbs.length}`);
}
if (crops.length !== sourceFiles.length) {
	errors.push(`expected ${sourceFiles.length} 375px crops, found ${crops.length}`);
}
if (hashPreviews.length < 12) {
	errors.push(`expected at least 12 hash previews, found ${hashPreviews.length}`);
}
if (rows.length !== 6) {
	errors.push(`expected 6 prototype overview row slices, found ${rows.length}`);
}
if (!fs.existsSync(allPrototypes)) {
	errors.push('docs/prototype-contact/all-prototypes.jpg not found');
} else {
	const size = readJpegSize(allPrototypes);
	if (!size) {
		errors.push('all-prototypes.jpg is not a readable baseline JPEG');
	} else if (size.width !== 720 || size.height !== 2400) {
		errors.push(`all-prototypes.jpg must be 720x2400, got ${size.width}x${size.height}`);
	}
}

for (let index = 0; index < thumbs.length; index += 1) {
	const expected = `${String(index).padStart(2, '0')}.jpg`;
	if (path.basename(thumbs[index]) !== expected) {
		errors.push(`prototype thumb order must be contiguous: expected ${expected}, got ${path.basename(thumbs[index])}`);
	}
}

for (let index = 0; index < rows.length; index += 1) {
	const expected = `row${String(index).padStart(2, '0')}.jpg`;
	if (path.basename(rows[index]) !== expected) {
		errors.push(`prototype row order must be contiguous: expected ${expected}, got ${path.basename(rows[index])}`);
	}
}

if (errors.length) {
	console.error('Prototype contact check failed:');
	for (const err of errors) {
		console.error(`- ${err}`);
	}
	process.exit(1);
}

console.log('Prototype contact check passed.');

function listJpegs(dir) {
	if (!fs.existsSync(dir)) {
		return [];
	}
	return fs.readdirSync(dir)
		.filter(name => name.toLowerCase().endsWith('.jpg') || name.toLowerCase().endsWith('.jpeg'))
		.map(name => path.join(dir, name))
		.sort((a, b) => path.basename(a).localeCompare(path.basename(b), 'zh-Hans-CN', { numeric: true }));
}

function readJpegSize(file) {
	const buffer = fs.readFileSync(file);
	if (buffer.length < 4 || buffer[0] !== 0xff || buffer[1] !== 0xd8) {
		return null;
	}
	let offset = 2;
	while (offset + 9 < buffer.length) {
		if (buffer[offset] !== 0xff) {
			offset += 1;
			continue;
		}
		const marker = buffer[offset + 1];
		const length = buffer.readUInt16BE(offset + 2);
		if (marker >= 0xc0 && marker <= 0xc3) {
			return {
				height: buffer.readUInt16BE(offset + 5),
				width: buffer.readUInt16BE(offset + 7)
			};
		}
		offset += 2 + length;
	}
	return null;
}
