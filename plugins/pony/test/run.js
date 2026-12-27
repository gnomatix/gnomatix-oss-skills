// pony tests: node plugins/pony/test/run.js
// Dependency-free; spawns the script with process.execPath and also imports it as a module.
'use strict';

const assert = require('assert');
const path = require('path');
const fs = require('fs');
const os = require('os');
const { spawnSync } = require('child_process');
const { pathToFileURL } = require('url');

const ROOT = path.join(__dirname, '..');
const SCRIPT = path.join(ROOT, 'skills', 'pony', 'scripts', 'epithets.mjs');
const LEXICON = path.join(ROOT, 'skills', 'pony', 'references', 'lexicon.rules');

let failed = 0;
function check(name, fn) {
  try { fn(); console.log(`ok   ${name}`); }
  catch (e) { failed++; console.log(`FAIL ${name}\n     ${e.message}`); }
}
function run(args, opts = {}) {
  return spawnSync(process.execPath, [SCRIPT, ...args], { encoding: 'utf8', ...opts });
}
const b64 = (s) => Buffer.from(s, 'utf8').toString('base64');
// Fixture words and texts are kept as base64, the form of the lexicon, so no expletive
// appears in plain text in this plugin; d() decodes them at run time.
const d = (s) => Buffer.from(s, 'base64').toString('utf8');
const W = {
  e1: d('cHJpY2s='), e2: d('YXNzaG9sZQ=='), e3: d('Y29ja3N1Y2tlcg=='), e4: d('aWRpb3Q='),
  e5: d('c3R1cGlk'), e6: d('bGF6eQ=='), e7: d('c3ljb3BoYW50'), e8: d('bG9hZCBiZWFyaW5n'),
  t2: d('YXNzZnVja2VyeQ=='), t3: d('YXNzaGF0dGVyeQ=='),
};
const LEXICON_WORDS = [W.e1, W.e2, W.e3, W.e4, W.e5, W.e7, W.t2, W.t3];

// Every text file of the plugin, for the plaintext check.
function pluginTextFiles(dir) {
  const out = [];
  for (const ent of fs.readdirSync(dir, { withFileTypes: true })) {
    const p = path.join(dir, ent.name);
    if (ent.isDirectory()) { if (ent.name !== 'assets') out.push(...pluginTextFiles(p)); }
    else if (/\.(md|js|mjs|json|rules|ya?ml|txt)$/i.test(ent.name)) out.push(p);
  }
  return out;
}

(async () => {
  check('the script exists', () => assert.ok(fs.existsSync(SCRIPT), SCRIPT));
  check('the lexicon exists', () => assert.ok(fs.existsSync(LEXICON), LEXICON));

  check('the shipped lexicon holds no plaintext expletive', () => {
    const text = fs.readFileSync(LEXICON, 'utf8').toLowerCase();
    for (const w of LEXICON_WORDS) {
      assert.ok(!text.includes(w), `plaintext lexicon word found in lexicon.rules`);
    }
  });

  check('no file of the plugin (skill, README, VV.md, tests, scripts) holds a plaintext expletive', () => {
    for (const f of pluginTextFiles(ROOT)) {
      const text = fs.readFileSync(f, 'utf8').toLowerCase();
      for (const w of [W.e1, W.e2, W.e3, W.t2, W.t3, d('ZnVja2luZw==')]) {
        const re = new RegExp(`(?<![\\p{L}\\p{N}])${w}`, 'iu');
        assert.ok(!re.test(text), `plaintext expletive ${b64(w)} (base64) in ${path.relative(ROOT, f)}`);
      }
    }
  });

  check('decode prints the eight epithet rows with their tags', () => {
    const r = run(['decode']);
    assert.strictEqual(r.status, 0, r.stderr);
    const lines = r.stdout.trim().split(/\r?\n/).filter((l) => l.startsWith('epithet'));
    assert.strictEqual(lines.length, 8, r.stdout);
    assert.ok(new RegExp(`epithet\\s+${W.e2}\\s+#ego/#lazy`).test(r.stdout), r.stdout);
    assert.ok(new RegExp(`epithet\\s+${W.e8}\\s+#pomp`).test(r.stdout), r.stdout);
  });

  check('decode prints the three terms with their roles', () => {
    const r = run(['decode']);
    const terms = r.stdout.split(/\r?\n/).filter((l) => l.startsWith('term'));
    assert.strictEqual(terms.length, 3, r.stdout);
    assert.ok(terms.some((l) => /flagged-agent-term/.test(l)), r.stdout);
  });

  check('term <role> prints the decoded term alone', () => {
    const r = run(['term', 'strong-grep-token']);
    assert.strictEqual(r.status, 0, r.stderr);
    assert.strictEqual(r.stdout.trim(), Buffer.from('YXNzZnVja2VyeQ==', 'base64').toString('utf8'));
  });

  check('term with an unknown role exits 1 and names it', () => {
    const r = run(['term', 'nope']);
    assert.strictEqual(r.status, 1);
    assert.ok(/nope/.test(r.stderr), r.stderr);
  });

  check('match reads stdin and prints the tags of each epithet found, in order of first appearance', () => {
    const text = d('WW91IHN0dXBpZCBmdWNraW5nIGFzc2hvbGUuIExvYWQtYmVhcmluZz8gVGhhdCB3YXMgYSBsb2FkIGJlYXJpbmcgY2xhaW0u');
    const r = run(['match', '-'], { input: text });
    assert.strictEqual(r.status, 0, r.stderr);
    const lines = r.stdout.trim().split(/\r?\n/);
    assert.deepStrictEqual(lines.map((l) => l.split('\t')[0]), [W.e5, W.e2, W.e8], r.stdout);
    assert.ok(/#wrong/.test(lines[0]) && /#ego\/#lazy/.test(lines[1]) && /#pomp/.test(lines[2]), r.stdout);
  });

  check('match is case-insensitive and whole-word (no hit inside a longer word)', () => {
    const r = run(['match', '-'], { input: d('SURJT1QuIHByaWNrZWQgbXkgZmluZ2VyLiBMYXppbmVzcy4gbGF6eS4=') });
    const words = r.stdout.trim().split(/\r?\n/).map((l) => l.split('\t')[0]);
    assert.deepStrictEqual(words, [W.e4, W.e6], r.stdout);
  });

  check('match --tags prints the union of tags, one line, in first-seen order', () => {
    const r = run(['match', '--tags', '-'], { input: d('YXNzaG9sZSwgdGhlbiBpZGlvdCwgdGhlbiBhc3Nob2xlIGFnYWlu') });
    assert.strictEqual(r.stdout.trim(), '#ego #lazy #wrong', r.stdout);
  });

  check('match with no epithet exits 1 and prints nothing on stdout', () => {
    const r = run(['match', '-'], { input: 'Keep the snapshots.' });
    assert.strictEqual(r.status, 1);
    assert.strictEqual(r.stdout, '');
  });

  check('encode prints the base64 form of a word, for adding a row', () => {
    const r = run(['encode', W.e8]);
    assert.strictEqual(r.stdout.trim(), 'bG9hZCBiZWFyaW5n');
  });

  check('PONY_EPITHETS in the environment overrides the shipped rows', () => {
    const r = run(['match', '--tags', '-'], { input: 'frack', env: { ...process.env, PONY_EPITHETS: `${b64('frack')}:#test` } });
    assert.strictEqual(r.stdout.trim(), '#test', r.stdout + r.stderr);
  });

  check('a malformed rule part is reported on stderr and skipped, the rest still load', () => {
    const r = run(['decode'], { env: { ...process.env, PONY_EPITHETS: `garbage,${b64('frack')}:#test` } });
    assert.strictEqual(r.status, 0, r.stderr);
    assert.ok(/garbage/.test(r.stderr), r.stderr);
    assert.ok(/epithet\s+frack\s+#test/.test(r.stdout), r.stdout);
  });

  check('match reads a file path as well as stdin', () => {
    const f = path.join(os.tmpdir(), `pony-test-${process.pid}.txt`);
    fs.writeFileSync(f, W.e7);
    try {
      const r = run(['match', '--tags', f]);
      assert.strictEqual(r.stdout.trim(), '#syco', r.stdout + r.stderr);
    } finally { fs.rmSync(f, { force: true }); }
  });

  check('usage error exits 2', () => {
    const r = run(['frobnicate']);
    assert.strictEqual(r.status, 2);
  });

  let mod = null;
  try { mod = await import(pathToFileURL(SCRIPT).href); } catch (e) { /* reported below */ }
  check('module exports loadLexicon and matchEpithets', () => {
    assert.ok(mod && typeof mod.loadLexicon === 'function' && typeof mod.matchEpithets === 'function');
  });
  check('module: matchEpithets returns word, tags and index', () => {
    const lex = mod.loadLexicon({});
    const hits = mod.matchEpithets(d('YSBzeWNvcGhhbnQgcmVwbHk='), lex);
    assert.deepStrictEqual(hits.map((h) => [h.word, h.tags]), [[W.e7, ['#syco']]]);
    assert.strictEqual(typeof hits[0].index, 'number');
  });

  // HUD switch (scripts/hud.mjs) and HUD hook (hooks/hud.js), run against a scratch XDG tree.
  const HUD = path.join(ROOT, 'skills', 'pony', 'scripts', 'hud.mjs');
  const HOOK = path.join(ROOT, 'hooks', 'hud.js');
  const xdg = fs.mkdtempSync(path.join(os.tmpdir(), 'pony-hud-'));
  const hudEnv = {
    ...process.env,
    XDG_STATE_HOME: path.join(xdg, 'state'),
    XDG_CONFIG_HOME: path.join(xdg, 'config'),
  };
  const hud = (args) => spawnSync(process.execPath, [HUD, ...args], { encoding: 'utf8', env: hudEnv });
  const hook = (payload) => spawnSync(process.execPath, [HOOK], { encoding: 'utf8', env: hudEnv, input: JSON.stringify(payload) });
  const stateJson = () => JSON.parse(fs.readFileSync(path.join(xdg, 'state', 'pony', 'hud.json'), 'utf8'));

  check('hud status with no state file prints "hud off"', () => {
    const r = hud(['status']);
    assert.strictEqual(r.status, 0, r.stderr);
    assert.strictEqual(r.stdout.trim(), 'hud off');
  });

  check('the hook prints nothing while the HUD is off', () => {
    const r = hook({});
    assert.strictEqual(r.status, 0, r.stderr);
    assert.strictEqual(r.stdout, '');
  });

  check('hud toggle turns it on, writes the state file, and toggles back off', () => {
    let r = hud(['toggle']);
    assert.strictEqual(r.stdout.trim(), 'hud on', r.stderr);
    assert.strictEqual(stateJson().hud, true);
    r = hud(['toggle']);
    assert.strictEqual(r.stdout.trim(), 'hud off', r.stderr);
    assert.strictEqual(stateJson().hud, false);
  });

  check('hud on and hud off set the state', () => {
    assert.strictEqual(hud(['on']).stdout.trim(), 'hud on');
    assert.strictEqual(hud(['status']).stdout.trim(), 'hud on');
    assert.strictEqual(hud(['off']).stdout.trim(), 'hud off');
    assert.strictEqual(hud(['on']).stdout.trim(), 'hud on');
  });

  check('hud with a bad or missing argument exits 2', () => {
    assert.strictEqual(hud(['frobnicate']).status, 2);
    assert.strictEqual(hud([]).status, 2);
  });

  check('the hook, HUD on, injects the footer with the flag count and the last flag tags', () => {
    fs.writeFileSync(path.join(xdg, 'state', 'pony', 'log.md'),
      'flag one #showboating #sb7 #pomp\r\nnot a flag\r\nflag two #showboating #sb-unrated #syco #ego\r\n');
    const r = hook({ transcript_path: path.join(xdg, 'proj', 'session.jsonl') });
    assert.strictEqual(r.status, 0, r.stderr);
    const out = JSON.parse(r.stdout);
    assert.strictEqual(out.hookSpecificOutput.hookEventName, 'UserPromptSubmit');
    const ctx = out.hookSpecificOutput.additionalContext;
    assert.ok(ctx.includes('[pony] flags: 2 | last: #sb-unrated #syco #ego | /pony #hud turns this off'), ctx);
  });

  check('the hook also counts the project memory log beside the transcript', () => {
    const mem = path.join(xdg, 'proj', 'memory');
    fs.mkdirSync(mem, { recursive: true });
    fs.writeFileSync(path.join(mem, 'feedback_professional-courtesy.md'), 'x #showboating #sb11 #refuse\n');
    const r = hook({ transcript_path: path.join(xdg, 'proj', 'session.jsonl') });
    const ctx = JSON.parse(r.stdout).hookSpecificOutput.additionalContext;
    assert.ok(ctx.includes('flags: 3 | last: #sb11 #refuse'), ctx);
  });

  check("the hook uses the user's own footer from hud.md when it exists", () => {
    fs.mkdirSync(path.join(xdg, 'config', 'pony'), { recursive: true });
    fs.writeFileSync(path.join(xdg, 'config', 'pony', 'hud.md'), '== MY HUD {flags} ==\n');
    const ctx = JSON.parse(hook({}).stdout).hookSpecificOutput.additionalContext;
    assert.ok(ctx.includes('== MY HUD {flags} ==') && ctx.includes('Current values: flags 2'), ctx);
    assert.ok(!ctx.includes('[pony] flags:'), ctx);
  });

  check('the hook passes through on input that is not JSON', () => {
    const r = spawnSync(process.execPath, [HOOK], { encoding: 'utf8', env: hudEnv, input: 'not json' });
    assert.strictEqual(r.status, 0, r.stderr);
    assert.ok(JSON.parse(r.stdout).hookSpecificOutput.additionalContext.includes('pony HUD is on'));
  });

  check('hooks.json invokes the hook through node and CLAUDE_PLUGIN_ROOT', () => {
    const cfg = JSON.parse(fs.readFileSync(path.join(ROOT, 'hooks', 'hooks.json'), 'utf8'));
    assert.strictEqual(cfg.hooks.UserPromptSubmit[0].hooks[0].command, 'node "${CLAUDE_PLUGIN_ROOT}/hooks/hud.js"');
  });

  check('the hook is pure Node: no subprocess module', () => {
    assert.ok(!/child_process/.test(fs.readFileSync(HOOK, 'utf8')));
  });

  check('dipshit.toml ships, and is byte-equal to the pony-play copy where that plugin is present', () => {
    const mine = fs.readFileSync(path.join(ROOT, 'skills', 'pony', 'references', 'dipshit.toml'));
    assert.ok(mine.includes('Dipshit Protocol'));
    const theirs = path.join(ROOT, '..', 'pony-play', 'skills', 'sged', 'references', 'dipshit.toml');
    if (fs.existsSync(theirs)) assert.ok(mine.equals(fs.readFileSync(theirs)), 'the two copies differ');
  });

  try { fs.rmSync(xdg, { recursive: true, force: true }); } catch (e) { /* scratch dir */ }

  console.log(failed ? `${failed} failed` : 'all passed');
  process.exit(failed ? 1 : 0);
})();
