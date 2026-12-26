// The generated Node 22 build runs this probe before npm, never at runtime.
const os = require('node:os');
const v8 = require('node:v8');
const mib = 1024 * 1024;
const memory = Math.floor(Math.min(os.totalmem(), process.constrainedMemory() || Infinity) / mib);
const current = Math.ceil(v8.getHeapStatistics().heap_size_limit / mib);
// Keep room for native compilers, npm and the OS. Never lower V8's default.
const target = Math.min(3072, Math.floor(memory * 0.70));
console.error('Build memory (MiB):', memory, 'V8 default heap (MiB):', current);
if (target > current) {
  console.error('Build-only Node old space (MiB):', target);
  console.log('--max-old-space-size=' + target);
}
