import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const ROOT = path.resolve(__dirname, '..');

const ALL_TARGETS = [
  { goos: 'linux', goarch: 'amd64', filename: 'gridlogic-linux-amd64' },
  { goos: 'linux', goarch: 'arm64', filename: 'gridlogic-linux-arm64' },
  { goos: 'windows', goarch: 'amd64', filename: 'gridlogic-windows-amd64.exe' },
  { goos: 'windows', goarch: 'arm64', filename: 'gridlogic-windows-arm64.exe' },
  { goos: 'darwin', goarch: 'amd64', filename: 'gridlogic-darwin-amd64' },
  { goos: 'darwin', goarch: 'arm64', filename: 'gridlogic-darwin-arm64' },
];

function parseArgs(argv) {
  let all = false;
  let skipWeb = false;
  let outDir = path.join(ROOT, 'release', 'portable');

  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i];
    if (arg === '--all') {
      all = true;
    } else if (arg === '--current') {
      all = false;
    } else if (arg === '--skip-web') {
      skipWeb = true;
    } else if (arg === '--out') {
      const next = argv[++i];
      if (!next) {
        throw new Error('--out requires a directory path');
      }
      outDir = path.resolve(process.cwd(), next);
    } else {
      throw new Error(`Unknown flag: ${arg}`);
    }
  }

  return { all, skipWeb, outDir };
}

function getCurrentGoTarget() {
  const goos = execFileSync('go', ['env', 'GOOS'], { encoding: 'utf8' }).trim();
  const goarch = execFileSync('go', ['env', 'GOARCH'], { encoding: 'utf8' }).trim();
  const ext = goos === 'windows' ? '.exe' : '';
  return {
    goos,
    goarch,
    filename: `gridlogic-${goos}-${goarch}${ext}`,
  };
}

function runCommand(cmd, args, opts = {}) {
  const isWinNpm = process.platform === 'win32' && cmd === 'npm';
  if (isWinNpm) {
    execFileSync('cmd.exe', ['/c', 'npm', ...args], { stdio: 'inherit', ...opts });
    return;
  }
  execFileSync(cmd, args, { stdio: 'inherit', ...opts });
}

function main() {
  const { all, skipWeb, outDir } = parseArgs(process.argv.slice(2));
  const pkg = JSON.parse(fs.readFileSync(path.join(ROOT, 'package.json'), 'utf8'));
  const version = pkg.version || '1.0.0';

  if (!skipWeb) {
    console.log('Building GridLogic web bundle...');
    runCommand('npm', ['run', 'build'], { cwd: ROOT });
  }

  const distIndexPath = path.join(ROOT, 'dist', 'index.html');
  if (!fs.existsSync(distIndexPath)) {
    throw new Error(`Missing built bundle at ${distIndexPath}`);
  }
  const indexHtml = fs.readFileSync(distIndexPath, 'utf8');
  if (!indexHtml.includes('<title>GridLogic</title>')) {
    throw new Error('dist/index.html validation failed: missing <title>GridLogic</title>');
  }

  const portableAssetsDir = path.join(ROOT, 'portable', 'assets');
  fs.mkdirSync(portableAssetsDir, { recursive: true });
  fs.copyFileSync(distIndexPath, path.join(portableAssetsDir, 'index.html'));

  fs.mkdirSync(outDir, { recursive: true });
  const targets = all ? ALL_TARGETS : [getCurrentGoTarget()];
  const portableDir = path.join(ROOT, 'portable');
  const ldflags = `-s -w -X main.version=${version}`;

  const checksumLines = [];
  console.log(`\nBuilding portable GridLogic binaries (version ${version}) into ${outDir}...`);

  for (const target of targets) {
    const outPath = path.join(outDir, target.filename);
    runCommand(
      'go',
      ['build', '-trimpath', `-ldflags=${ldflags}`, '-o', outPath, '.'],
      {
        cwd: portableDir,
        env: {
          ...process.env,
          CGO_ENABLED: '0',
          GOOS: target.goos,
          GOARCH: target.goarch,
        },
      }
    );

    const bytes = fs.readFileSync(outPath);
    const sha256 = createHash('sha256').update(bytes).digest('hex');
    const sizeMb = (bytes.length / (1024 * 1024)).toFixed(2);
    checksumLines.push(`${sha256}  ${target.filename}`);
    console.log(`  ✓ ${target.filename} (${sizeMb} MB)`);
  }

  const checksumsPath = path.join(outDir, 'SHA256SUMS.txt');
  fs.writeFileSync(checksumsPath, checksumLines.join('\n') + '\n', 'utf8');
  console.log(`  ✓ SHA256SUMS.txt\n`);
}

main();
