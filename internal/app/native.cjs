// Runs in the disposable Debian build stage before npm ci.
const fs = require('node:fs');
const { execFileSync } = require('node:child_process');
const lock = JSON.parse(fs.readFileSync('package-lock.json','utf8'));
const packages = lock.packages || {};
const linux = new RegExp('(?:^|[-/])linux-' + process.arch + '(?:-gnu)?$');
const exact = /^\d+\.\d+\.\d+(?:-[\w.-]+)?$/;
const valid = /^(?:@[a-z0-9._-]+\/)?[a-z0-9][a-z0-9._-]*$/;
let changed = false;
const restored = {};
for (const [parent, entry] of Object.entries(packages)) {
  for (const [name, version] of Object.entries(entry.optionalDependencies || {})) {
    if (!linux.test(name) || !valid.test(name) || !exact.test(version)) continue;
    const root = 'node_modules/' + name;
    const nested = parent ? parent + '/' + root : root;
    if (packages[nested] || packages[root]?.version === version) continue;
    const key = packages[root] ? nested : root;
    const spec = name + '@' + version;
    console.log('Restoring missing Linux dependency', spec);
    const meta = JSON.parse(execFileSync('npm', ['view', spec, '--json'], {encoding:'utf8'}));
    if (meta.name !== name || meta.version !== version || !meta.dist?.integrity ||
        !meta.dist.tarball?.startsWith('https://') || Object.keys(meta.dependencies || {}).length) {
      throw Error('Cannot restore exact native binary for ' + spec + '. Regenerate the project lockfile.');
    }
    packages[key] = {
      version, resolved: meta.dist.tarball, integrity: meta.dist.integrity,
      optional: true, cpu: meta.cpu, os: meta.os, libc: meta.libc,
      optionalDependencies: meta.optionalDependencies
    };
    restored[key] = version;
    changed = true;
  }
}
if (changed) fs.writeFileSync('package-lock.json', JSON.stringify(lock));
fs.writeFileSync('/tmp/native-pins.json', JSON.stringify(restored));
