// The generated Node 22 build runs this probe before npm, never at runtime.
const os = require('node:os');
const v8 = require('node:v8');
const mib = 1024 * 1024;
const memory = Math.floor(Math.min(os.totalmem(), process.constrainedMemory() || Infinity) / mib);
const current = Math.ceil(v8.getHeapStatistics().heap_size_limit / mib);
const fs = require('node:fs');
function read(path) {
  try { return fs.readFileSync(path, 'utf8').trim(); } catch { return ''; }
}
function swapBudget() {
  const free = Number(read('/proc/meminfo').match(/^SwapFree:\s+(\d+)/m)?.[1] || 0) / 1024;
  const max = read('/sys/fs/cgroup/memory.swap.max');
  if (max === 'max') return free;
  if (max) {
    const used = read('/sys/fs/cgroup/memory.swap.current');
    return used ? Math.min(free, Math.max(0, Number(max) - Number(used)) / mib) : 0;
  }
  // Legacy cgroups report a combined RAM + swap limit.
  const path = '/sys/fs/cgroup/memory/memory.';
  const total = Number(read(path + 'memsw.limit_in_bytes'));
  const ram = Number(read(path + 'limit_in_bytes'));
  return total && ram ? Math.min(free, Math.max(0, total - ram) / mib) : 0;
}
const low = memory < 2048;
const swap = low ? Math.floor(swapBudget()) : 0;
// Use at most half the available swap. Old space is a per-process ceiling.
const target = Math.min(low ? 1536 : 3072, Math.floor(memory * 0.70 + swap * 0.5));
console.error('Build memory (MiB):', memory, 'V8 default heap (MiB):', current);
if (low) {
  fs.writeFileSync('/tmp/autodeploy-low-memory', '1');
  console.error('Low-memory build: reduced parallelism, usable swap (MiB):', swap);
}
if (target > current) {
  console.error('Build-only Node old space (MiB):', target);
  console.log('--max-old-space-size=' + target);
}
