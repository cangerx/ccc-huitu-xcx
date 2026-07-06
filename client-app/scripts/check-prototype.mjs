import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import path from 'node:path';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const checks = [
	['home prototype', 'scripts/check-home-prototype.mjs'],
	['catalog prototype', 'scripts/check-catalog-prototype.mjs'],
	['intro/canvas prototype', 'scripts/check-intro-canvas-prototype.mjs'],
	['profile/vip prototype', 'scripts/check-profile-vip-prototype.mjs'],
	['prototype contact assets', 'scripts/check-prototype-contact.mjs'],
	['quality prototype', 'scripts/check-quality-prototype.mjs'],
	['generate prototype', 'scripts/check-generate-prototype.mjs'],
	['academy prototype', 'scripts/check-academy-prototype.mjs'],
	['template detail prototype', 'scripts/check-template-detail-prototype.mjs'],
	['space/asset prototype', 'scripts/check-space-asset-prototype.mjs'],
	['engagement prototype', 'scripts/check-engagement-prototype.mjs'],
	['brand prototype', 'scripts/check-brand-prototype.mjs'],
	['UI icon quality', 'scripts/check-ui-icon-quality.mjs']
];

for (const [label, script] of checks) {
	console.log(`\n> ${label}`);
	const result = spawnSync(process.execPath, [script], {
		cwd: root,
		stdio: 'inherit'
	});
	if (result.error) {
		console.error(`Failed to run ${label}: ${result.error.message}`);
		process.exit(1);
	}
	if (result.status !== 0) {
		console.error(`Prototype aggregate check failed at: ${label}`);
		process.exit(result.status ?? 1);
	}
}

console.log('\nPrototype aggregate check passed.');
