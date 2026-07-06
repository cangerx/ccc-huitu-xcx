import fs from 'node:fs';
import path from 'node:path';

const root = process.cwd();
const scanRoots = ['src', 'scripts', 'package.json'].map(item => path.join(root, item));
const errors = [];
const legacyTokens = [
	['美', '图', '设计室'].join(''),
	['美', '图'].join(''),
	['美', '豆'].join(''),
	['mei', 'tu'].join(''),
	['Mei', 'tu'].join(''),
	['MEI', 'TU'].join(''),
	['MT', 'DesignAI'].join(''),
	['mt', '-design.cn'].join(''),
	['MT', '新品'].join(''),
	['MT', '美术'].join('')
];
const requiredTokens = [
	'苍图设计室',
	'苍豆',
	'cangtu',
	'CangtuDesignAI',
	'cangtu-design.cn'
];
const textExtensions = new Set(['.vue', '.ts', '.js', '.json', '.scss', '.css']);
let combinedSource = '';

for (const file of scanFiles(scanRoots)) {
	if (!textExtensions.has(path.extname(file)) && path.basename(file) !== 'package.json') continue;
	const relative = path.relative(root, file);
	const text = fs.readFileSync(file, 'utf8');
	combinedSource += `\n/* ${relative} */\n${text}`;
	for (const token of legacyTokens) {
		if (text.includes(token)) {
			errors.push(`${relative} still contains legacy brand token: ${token}`);
		}
	}
}

for (const token of requiredTokens) {
	if (!combinedSource.includes(token)) {
		errors.push(`missing updated brand token in app source: ${token}`);
	}
}

if (errors.length) {
	console.error('Brand prototype check failed:');
	for (const err of errors) {
		console.error(`- ${err}`);
	}
	process.exit(1);
}

console.log('Brand prototype check passed.');

function* scanFiles(items) {
	for (const item of items) {
		if (!fs.existsSync(item)) continue;
		const stat = fs.statSync(item);
		if (stat.isDirectory()) {
			yield* walk(item);
		} else if (stat.isFile()) {
			yield item;
		}
	}
}

function* walk(dir) {
	for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
		const fullPath = path.join(dir, entry.name);
		if (entry.isDirectory()) {
			yield* walk(fullPath);
		} else if (entry.isFile()) {
			yield fullPath;
		}
	}
}
