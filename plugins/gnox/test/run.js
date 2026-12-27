// gnox — automated V&V suite for router command generation, synced pure-Node lib
// helpers, and the SessionStart GNOMATIX Namespacing & Topology hook.
//
//   node plugins/gnox/test/run.js

'use strict';

const fs = require('fs');
const os = require('os');
const path = require('path');
const { spawnSync } = require('child_process');

const PLUGIN_DIR = path.resolve(__dirname, '..');
const REPO_ROOT = path.resolve(PLUGIN_DIR, '..', '..');
const BUILD_SCRIPT = path.join(PLUGIN_DIR, 'scripts', 'build-commands.js');
const SYNC_LIB_SCRIPT = path.join(REPO_ROOT, 'scripts', 'sync-lib.js');
const HOOK_SCRIPT = path.join(PLUGIN_DIR, 'hooks', 'session-namespace.js');
const HOOKS_JSON = path.join(PLUGIN_DIR, 'hooks', 'hooks.json');

let failures = 0;

function check(ok, what) {
  console.log(`${ok ? 'ok  ' : 'FAIL'} ${what}`);
  if (!ok) failures += 1;
}

// 1. Check hooks.json structure & CLAUDE.md cross-platform hook compliance (including hooks/lib/*)
{
  const hooksCfg = JSON.parse(fs.readFileSync(HOOKS_JSON, 'utf8'));
  check(
    Boolean(hooksCfg.hooks && hooksCfg.hooks.SessionStart && !hooksCfg.hooks.PostCompact),
    'hooks/hooks.json registers SessionStart and no PostCompact (PostCompact takes no hookSpecificOutput)'
  );
  check(
    hooksCfg.hooks.SessionStart.some((entry) => !entry.matcher || /(^|\|)compact(\||$)/.test(entry.matcher)),
    'hooks/hooks.json has a SessionStart entry that fires on source "compact"'
  );
  const filesToCheck = [
    HOOK_SCRIPT,
    path.join(PLUGIN_DIR, 'hooks', 'lib', 'fs-safe.js'),
    path.join(PLUGIN_DIR, 'hooks', 'lib', 'gnox-discovery.js'),
  ];
  for (const fp of filesToCheck) {
    const src = fs.readFileSync(fp, 'utf8').replace(/\/\/.*$/gm, '');
    check(
      !src.includes('child_process'),
      `${path.relative(PLUGIN_DIR, fp)} uses pure Node with zero child_process imports`
    );
  }
}

// 2. Check SessionStart hook execution against gnomatix-oss-skills root (dovetailed multi-plugin mode)
{
  const r = spawnSync(
    process.execPath,
    [HOOK_SCRIPT],
    {
      input: JSON.stringify({ hook_event_name: 'SessionStart', cwd: REPO_ROOT }),
      encoding: 'utf8',
      shell: false,
      windowsHide: true,
    }
  );
  check(r.status === 0, 'session-namespace.js exits 0 on SessionStart');
  const parsed = JSON.parse(r.stdout);
  const out = parsed.hookSpecificOutput || {};
  const ctx = out.additionalContext || '';
  check(
    out.hookEventName === 'SessionStart' &&
      ctx.includes('workspace_root = "gnomatix-oss-skills"') &&
      ctx.includes('workspace_root:subdir:...') &&
      ctx.includes('[NS]{@target}') &&
      ctx.includes('[UNRESOLVED] #needs-namespace'),
    'SessionStart output injects GNOMATIX Namespacing Convention with resolved workspace_root'
  );
  check(
    ctx.includes('Active GNOX Marketplace Topology') &&
      ctx.includes('gnox<->satori') &&
      ctx.includes('update-readme-images<->og-social-image') &&
      ctx.includes('inaudible-markup<->ontology-lookup') &&
      ctx.includes('spank-dario<->dont-be-hitler'),
    'SessionStart output surfaces active complementary marketplace pairings when sibling plugins are present'
  );
  check(
    ctx.includes('Atomic Git-Flow River Steering ("Be the River, Not the Rock")') &&
      ctx.includes('feature/<topic>') &&
      ctx.includes('bugfix/<topic>') &&
      ctx.includes('merge back into "develop" / "main" as a high priority') &&
      ctx.includes('unauthorized Pull Requests'),
    'SessionStart output injects Atomic Git-Flow River Steering ("Be the River, Not the Rock")'
  );
  {
    const start = ctx.indexOf('7. Mandatory Use of Every Installed GNOX Plugin');
    const section = start >= 0 ? ctx.slice(start) : '';
    check(
      start > ctx.indexOf('6. Atomic Git-Flow River Steering') &&
        section.includes('even a 1% chance') &&
        section.includes('BEFORE any response or action') &&
        section.includes('including clarifying questions') &&
        section.includes('You do not have a choice') &&
        section.includes('rationaliz'),
      'SessionStart output injects the mandatory-use rule for installed GNOX plugins (invoke before any response or action)'
    );
    check(
      section.includes('⊨({悟}∪{信}∪{義})'),
      'Mandatory-use rule carries the satori enclosures {悟} {信} {義}, untranslated'
    );
    check(
      ['satori', 'critical-control-points', 'did-you-rtfm', 'skill-vv', 'spank-dario']
        .every((name) => section.includes(name)),
      'Mandatory-use rule names the installed plugins it binds'
    );
  }
}

// 3. Check post-compaction (SessionStart, source "compact") hook execution in an isolated standalone end-user workspace (zero sibling plugins, empty PATH)
{
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'gnox-hook-test-'));
  try {
    fs.mkdirSync(path.join(tmp, '.claude'), { recursive: true });
    fs.writeFileSync(
      path.join(tmp, '.claude', 'readme-images.json'),
      JSON.stringify({ workspace_root: 'orbit-lab' }),
      'utf8'
    );
    const isolatedEnv = Object.assign({}, process.env, {
      GNOX_DISCOVERY_NO_USER: '1',
      GNOX_PLUGIN_ROOTS: '',
      SKILL_VV_ROOTS: '',
      PATH: '',
      Path: '',
      MISE_DATA_DIR: path.join(tmp, 'no-mise'),
      LOCALAPPDATA: path.join(tmp, 'no-appdata'),
    });
    const r = spawnSync(
      process.execPath,
      [HOOK_SCRIPT],
      {
        input: JSON.stringify({ hook_event_name: 'SessionStart', source: 'compact', cwd: tmp }),
        encoding: 'utf8',
        env: isolatedEnv,
        shell: false,
        windowsHide: true,
      }
    );
    const out = JSON.parse(r.stdout).hookSpecificOutput || {};
    const ctx = out.additionalContext || '';
    check(
      r.status === 0 &&
        out.hookEventName === 'SessionStart' &&
        ctx.includes('workspace_root = "orbit-lab"') &&
        ctx.includes('none (each installed plugin runs its Tier 0 standalone path cleanly)') &&
        ctx.includes('none detected on PATH/mise shims (Tier 0 standalone fallbacks active)'),
      'Post-compaction SessionStart in an isolated standalone workspace runs cleanly at Tier 0 without sibling plugins or optional tools'
    );
    check(
      ctx.includes('Mandatory Use of Every Installed GNOX Plugin') &&
        ctx.includes('⊨({悟}∪{信}∪{義})') &&
        ctx.includes('even a 1% chance'),
      'Post-compaction SessionStart in an isolated standalone workspace still injects the mandatory-use rule and its satori enclosures'
    );
  } finally {
    try { fs.rmSync(tmp, { recursive: true, force: true }); } catch { /* ignore */ }
  }
}

// 4. Check partial complementary pair detection in an end-user .agents/skills workspace
{
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'gnox-pair-test-'));
  try {
    for (const skillName of ['inaudible-markup', 'ontology-lookup']) {
      const sdir = path.join(tmp, '.agents', 'skills', skillName);
      fs.mkdirSync(sdir, { recursive: true });
      fs.writeFileSync(path.join(sdir, 'SKILL.md'), `---\nname: ${skillName}\ndescription: test\n---\n`, 'utf8');
    }
    const r = spawnSync(
      process.execPath,
      [HOOK_SCRIPT],
      {
        input: JSON.stringify({ hook_event_name: 'SessionStart', cwd: tmp }),
        encoding: 'utf8',
        env: Object.assign({}, process.env, {
          GNOX_DISCOVERY_NO_USER: '1',
          GNOX_PLUGIN_ROOTS: '',
          SKILL_VV_ROOTS: '',
        }),
        shell: false,
        windowsHide: true,
      }
    );
    const ctx = ((JSON.parse(r.stdout).hookSpecificOutput) || {}).additionalContext || '';
    check(
      r.status === 0 &&
        ctx.includes('inaudible-markup<->ontology-lookup') &&
        !ctx.includes('update-readme-images<->og-social-image'),
      'Cross-CLI .agents/skills installation activates only the installed complementary pair (inaudible-markup<->ontology-lookup)'
    );
  } finally {
    try { fs.rmSync(tmp, { recursive: true, force: true }); } catch { /* ignore */ }
  }
}

// 5. Check fail-open behavior on malformed stdin
{
  const r = spawnSync(process.execPath, [HOOK_SCRIPT], {
    input: '{malformed-json',
    encoding: 'utf8',
    shell: false,
    windowsHide: true,
  });
  check(r.status === 0, 'session-namespace.js fails open (exit 0) on malformed stdin JSON');
}

// 6. Verify synced hooks/lib files match canonical root lib/ (when run inside repo tree)
if (fs.existsSync(SYNC_LIB_SCRIPT)) {
  const r = spawnSync(process.execPath, [SYNC_LIB_SCRIPT, '--check'], {
    cwd: REPO_ROOT,
    encoding: 'utf8',
    shell: false,
    windowsHide: true,
  });
  check(r.status === 0, `sync-lib.js --check passes (${(r.stdout || '').trim()})`);
}

// 7. Verify router command files are up to date with .claude-plugin/marketplace.json
{
  const r = spawnSync(process.execPath, [BUILD_SCRIPT, '--check'], {
    cwd: REPO_ROOT,
    encoding: 'utf8',
    shell: false,
    windowsHide: true,
  });
  check(r.status === 0, `build-commands.js --check passes (${(r.stdout || '').trim()})`);
}

// 8. The hook's --format output for agents other than Claude Code, and their registration.
{
  const REGISTER = path.join(PLUGIN_DIR, 'scripts', 'register-hooks.js');
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'gnox-reg-'));
  const fakeHome = path.join(tmp, 'home');
  const proj = path.join(tmp, 'proj');
  fs.mkdirSync(fakeHome, { recursive: true });
  fs.mkdirSync(proj, { recursive: true });
  const env = Object.assign({}, process.env, { GNOX_HOME: fakeHome, GNOX_DISCOVERY_HOME: fakeHome, GNOX_DISCOVERY_NO_USER: '1' });
  const hook = fmt => spawnSync(process.execPath, [HOOK_SCRIPT, ...(fmt ? ['--format', fmt] : [])], {
    cwd: proj, env, input: JSON.stringify({ cwd: proj }), encoding: 'utf8', shell: false, windowsHide: true,
  });
  const RULE = 'Mandatory Use of Every Installed GNOX Plugin';

  let r = hook(null);
  let out = {};
  try { out = JSON.parse(r.stdout); } catch { /* checked below */ }
  check(Boolean(out.hookSpecificOutput && out.hookSpecificOutput.additionalContext.includes(RULE)), 'default format is the Claude Code JSON and carries the mandatory-use rule');

  for (const fmt of ['codex', 'gemini']) {
    r = hook(fmt); out = {};
    try { out = JSON.parse(r.stdout); } catch { /* checked below */ }
    check(Boolean(out.hookSpecificOutput && out.hookSpecificOutput.hookEventName === 'SessionStart' && out.hookSpecificOutput.additionalContext.includes(RULE)), '--format ' + fmt + ' emits hookSpecificOutput.additionalContext with the rule');
  }
  r = hook('antigravity'); out = {};
  try { out = JSON.parse(r.stdout); } catch { /* checked below */ }
  check(Boolean(out.injectSteps && out.injectSteps[0].systemMessage.systemMessage.includes(RULE)), '--format antigravity emits injectSteps[].systemMessage with the rule');
  r = hook('kiro');
  check(r.stdout.includes(RULE) && !r.stdout.trim().startsWith('{'), '--format kiro emits the text itself, with the rule');

  const reg = (pl, extra) => spawnSync(process.execPath, [REGISTER, '--platform', pl, ...(extra || [])], { cwd: proj, env, encoding: 'utf8', shell: false, windowsHide: true });
  fs.mkdirSync(path.join(fakeHome, '.codex'), { recursive: true });
  fs.writeFileSync(path.join(fakeHome, '.codex', 'hooks.json'), JSON.stringify({ hooks: { PreCompact: [{ hooks: [{ type: 'command', command: 'other' }] }] } }));
  r = reg('codex');
  check(r.status === 0 && !JSON.parse(fs.readFileSync(path.join(fakeHome, '.codex', 'hooks.json'), 'utf8')).hooks.SessionStart, 'register-hooks without --write prints and changes nothing');
  r = reg('codex', ['--write']);
  let cx = {};
  try { cx = JSON.parse(fs.readFileSync(path.join(fakeHome, '.codex', 'hooks.json'), 'utf8')); } catch { /* checked below */ }
  check(Boolean(r.status === 0 && cx.hooks && cx.hooks.PreCompact && cx.hooks.SessionStart && cx.hooks.SessionStart[0].hooks[0].command.includes('session-namespace.js') && cx.hooks.SessionStart[0].hooks[0].command.includes('--format codex') && fs.existsSync(path.join(fakeHome, '.codex', 'hooks.json.bak'))), 'codex registration keeps existing hooks, adds SessionStart and saves a .bak');
  r = reg('codex', ['--write']);
  check(r.stdout.includes('already registered') && JSON.parse(fs.readFileSync(path.join(fakeHome, '.codex', 'hooks.json'), 'utf8')).hooks.SessionStart.length === 1, 'codex registration is idempotent');
  reg('gemini-cli', ['--write']); reg('antigravity', ['--write']); reg('kiro', ['--write']);
  let gm = {}, ag = {}, kr = {};
  try {
    gm = JSON.parse(fs.readFileSync(path.join(fakeHome, '.gemini', 'settings.json'), 'utf8'));
    ag = JSON.parse(fs.readFileSync(path.join(fakeHome, '.gemini', 'config', 'hooks.json'), 'utf8'));
    kr = JSON.parse(fs.readFileSync(path.join(fakeHome, '.kiro', 'hooks', 'gnox-session-namespace.json'), 'utf8'));
  } catch { /* checked below */ }
  check(Boolean(
    gm.hooks && gm.hooks.SessionStart[0].hooks[0].command.includes('--format gemini') && gm.hooks.SessionStart[0].hooks[0].timeout === 10000 &&
    ag['gnox-session-namespace'] && ag['gnox-session-namespace'].SessionStart[0].command.includes('--format antigravity') && !ag['gnox-session-namespace'].SessionStart[0].command.includes('"') &&
    kr.hooks && kr.hooks[0].trigger === 'SessionStart' && kr.hooks[0].action.command.includes('--format kiro')),
    'gemini-cli, antigravity and kiro registrations use their own schemas');
  const ws = path.join(tmp, 'ws');
  reg('kiro', ['--workspace', ws, '--write']);
  check(fs.existsSync(path.join(ws, '.kiro', 'hooks', 'gnox-session-namespace.json')), 'kiro --workspace writes the workspace hook file');
  r = reg('nope');
  check(r.status === 2, 'an unknown platform exits 2 with usage');
  // The registered command, run as written, emits the rule.
  const cmdLine = cx.hooks && cx.hooks.SessionStart ? cx.hooks.SessionStart[0].hooks[0].command : '';
  const m = /^node "([^"]+)" --format (\w+)$/.exec(cmdLine);
  r = m ? spawnSync(process.execPath, [m[1], '--format', m[2]], { cwd: proj, env, input: '{}', encoding: 'utf8', shell: false, windowsHide: true }) : { stdout: '' };
  check(Boolean(m) && r.stdout.includes(RULE), 'the registered codex command runs and emits the rule');
  try { fs.rmSync(tmp, { recursive: true, force: true }); } catch { /* best effort */ }
}

console.log(failures === 0 ? 'all passed' : `${failures} failed`);
process.exit(failures === 0 ? 0 : 1);
