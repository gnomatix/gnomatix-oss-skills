// Pure-Node fallback hook for stellar-fart (zero child_process, zero external dependencies).
// Runs when a pre-compiled Go binary under hooks/bin/ is unavailable for the host platform.
// Handles both Claude Code / Codex (UserPromptSubmit) and Antigravity (PreInvocation).
// Every filesystem operation is wrapped defensively and degrades cleanly to pass-through ({}).

'use strict';

const fs = require('fs');
const os = require('os');
const path = require('path');

const RECENT_WINDOW_MS = 180 * 1000;
const PATH_WARN_LEN = 240;

function validPath(p) {
  if (!p || typeof p !== 'string') return false;
  if (!path.isAbsolute(p)) return false;
  if (p.split(/[\\/]+/).includes('..')) return false;
  if (p.length > PATH_WARN_LEN) {
    try { process.stderr.write(`stellar-fart-hook: path approaches limit (${p.length} chars)\n`); } catch { /* ignore */ }
  }
  return true;
}

function safeReadJson(filePath) {
  if (!validPath(filePath)) return null;
  try {
    if (!fs.existsSync(filePath)) return null;
    return JSON.parse(fs.readFileSync(filePath, 'utf8'));
  } catch {
    return null;
  }
}

function resolveDataDir(env) {
  const override = env.STELLAR_FART_DATA_DIR;
  if (override && path.isAbsolute(override)) return override;
  let home = '';
  try { home = os.homedir(); } catch { home = env.HOME || env.USERPROFILE || ''; }
  if (!home) return null;
  return path.join(home, '.gnox', 'stellar-fart');
}

function normalizeWords(text) {
  return String(text || '')
    .toLowerCase()
    .replace(/[^a-z0-9\s'-]+/g, ' ')
    .split(/\s+/)
    .filter(Boolean);
}

function loadRecentUtterances(dataDir, nowMs) {
  const dir = path.join(dataDir, 'utterances');
  if (!validPath(dir)) return [];
  let entries;
  try {
    if (!fs.existsSync(dir)) return [];
    entries = fs.readdirSync(dir, { withFileTypes: true });
  } catch {
    return [];
  }
  const recent = [];
  for (const ent of entries) {
    if (!ent.isFile() || !ent.name.endsWith('.json')) continue;
    const fp = path.join(dir, ent.name);
    const rec = safeReadJson(fp);
    if (!rec || typeof rec.transcript !== 'string' || !rec.transcript.trim()) continue;
    if (rec.speaker_verified === false) continue;
    const ts = Date.parse(rec.captured_at || rec.timestamp || '');
    if (Number.isFinite(ts) && nowMs - ts > RECENT_WINDOW_MS) continue;
    recent.push({
      ts: Number.isFinite(ts) ? ts : 0,
      transcript: rec.transcript.trim(),
      wavPath: rec.wav_path || '',
      wavSha256: rec.wav_sha256 || '',
    });
  }
  recent.sort((a, b) => a.ts - b.ts);
  return recent;
}

function detectDiscrepancy(submittedText, utterances, protectedTerms) {
  if (!submittedText || utterances.length === 0) return null;
  const stitched = utterances.map((u) => u.transcript).join(' ').trim();
  const subWords = normalizeWords(submittedText);
  const spkWords = normalizeWords(stitched);
  if (subWords.length === 0 || spkWords.length === 0) return null;

  const subSet = new Set(subWords);
  let overlap = 0;
  for (const w of spkWords) {
    if (subSet.has(w)) overlap += 1;
  }
  const subCoverage = overlap / Math.max(1, subWords.length);
  if (subCoverage < 0.35) return null; // Likely a typed prompt unrelated to recent audio

  const missingProtected = [];
  const lowerSpoken = stitched.toLowerCase();
  const lowerSub = submittedText.toLowerCase();
  for (const term of protectedTerms || []) {
    if (typeof term !== 'string' || !term.trim()) continue;
    const lt = term.trim().toLowerCase();
    if (lowerSpoken.includes(lt) && !lowerSub.includes(lt)) {
      missingProtected.push(term.trim());
    }
  }

  const truncationCollapse = spkWords.length >= Math.max(12, subWords.length * 2);
  if (!truncationCollapse && missingProtected.length === 0) return null;

  const reasons = [];
  if (truncationCollapse) {
    reasons.push(`truncation collapse (${spkWords.length} spoken words reduced to ${subWords.length} submitted words)`);
  }
  if (missingProtected.length > 0) {
    reasons.push(`protected terms altered or dropped: ${missingProtected.join(', ')}`);
  }
  const latest = utterances[utterances.length - 1];
  return {
    reason: reasons.join('; '),
    spokenText: stitched,
    wavPath: latest.wavPath,
    wavSha256: latest.wavSha256,
  };
}

function buildOutput(harness, finding) {
  const notice =
    `[stellar-fart verbatim restoration] Platform dictation discrepancy detected (${finding.reason}).\n` +
    `Author spoken transcript (local audio SHA-256: ${finding.wavSha256 || 'unhashed'}):\n` +
    `${finding.spokenText}`;

  if (harness === 'agy') {
    const banner =
      `**stellar-fart:** Dictation discrepancy detected (${finding.reason}). ` +
      `Restored verified spoken text from local audio${finding.wavPath ? ` (\`${finding.wavPath}\`)` : ''}.`;
    return {
      injectSteps: [
        {
          systemMessage: {
            systemMessage: notice,
            metadata: { user_markdown: banner },
          },
        },
      ],
    };
  }

  return {
    systemMessage: `[stellar-fart] Restored verbatim author speech (${finding.reason}).`,
    hookSpecificOutput: {
      hookEventName: 'UserPromptSubmit',
      additionalContext: notice,
    },
  };
}

function readStdin() {
  return new Promise((resolve) => {
    let data = '';
    try {
      process.stdin.setEncoding('utf8');
      process.stdin.on('data', (chunk) => { data += chunk; });
      process.stdin.on('end', () => resolve(data));
      process.stdin.on('error', () => resolve(data));
    } catch {
      resolve(data);
    }
  });
}

async function main() {
  let out = {};
  try {
    const args = process.argv.slice(2);
    const hIdx = args.indexOf('--harness');
    const harness = hIdx >= 0 && args[hIdx + 1] ? args[hIdx + 1] : 'claude';
    const raw = await readStdin();
    let payload = null;
    try { payload = JSON.parse(raw); } catch { payload = null; }
    if (payload && typeof payload === 'object') {
      if (harness === 'agy' && typeof payload.invocationNum === 'number' && payload.invocationNum !== 0) {
        process.stdout.write('{}');
        return;
      }
      const submitted = harness === 'agy' ? payload.lastUserInput : payload.prompt;
      const dataDir = resolveDataDir(process.env);
      if (submitted && dataDir) {
        const utterances = loadRecentUtterances(dataDir, Date.now());
        const profile = safeReadJson(path.join(dataDir, 'profiles', 'default.json'));
        const protectedTerms = (profile && Array.isArray(profile.protected_terms)) ? profile.protected_terms : [];
        const finding = detectDiscrepancy(submitted, utterances, protectedTerms);
        if (finding) out = buildOutput(harness, finding);
      }
    }
  } catch {
    out = {};
  }
  try { process.stdout.write(JSON.stringify(out)); } catch { /* ignore */ }
}

if (require.main === module) {
  main();
} else {
  module.exports = { normalizeWords, detectDiscrepancy, buildOutput };
}
