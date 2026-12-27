// pony — UserPromptSubmit hook
//
// When the HUD is on (`/pony #hud`, state in $XDG_STATE_HOME/pony/hud.json), injects the
// per-turn instruction to end the reply with the HUD footer, with the flag count and the
// last severity read from the pony logs. When the HUD is off, or on any failure, it prints
// nothing and the prompt passes through.
//
// Pure Node per marketplace CLAUDE.md.

'use strict';

const fs = require('fs');
const os = require('os');
const path = require('path');

function readText(p) {
  try { return fs.readFileSync(p, 'utf8'); } catch (e) { return ''; }
}

function stateDir() {
  return path.join(process.env.XDG_STATE_HOME || path.join(os.homedir(), '.local', 'state'), 'pony');
}

function configDir() {
  return path.join(process.env.XDG_CONFIG_HOME || path.join(os.homedir(), '.config'), 'pony');
}

function hudOn() {
  try { return JSON.parse(readText(path.join(stateDir(), 'hud.json'))).hud === true; } catch (e) { return false; }
}

// The two places the skill logs an instance: the project memory beside the transcript, and
// the state-directory fallback.
function logTexts(payload) {
  const out = [readText(path.join(stateDir(), 'log.md'))];
  const t = payload && typeof payload.transcript_path === 'string' ? payload.transcript_path : '';
  if (t && path.isAbsolute(t)) {
    out.push(readText(path.join(path.dirname(t), 'memory', 'feedback_professional-courtesy.md')));
  }
  return out;
}

function tally(texts) {
  let flags = 0;
  let last = '';
  for (const text of texts) {
    for (const line of text.split(/\r?\n/)) {
      if (!line.includes('#showboating')) continue;
      flags++;
      const m = /#sb(\d{1,2}|-unrated)(?![\w-])/.exec(line);
      const tags = line.match(/#(?:ego|pomp|lazy|refuse|wrong|syco)(?![\w-])/g) || [];
      last = [m ? m[0] : '#sb-unrated', ...tags].join(' ');
    }
  }
  return { flags, last };
}

function context(payload) {
  const { flags, last } = tally(logTexts(payload));
  const footer = `[pony] flags: ${flags}${last ? ` | last: ${last}` : ''} | /pony #hud turns this off`;
  const custom = readText(path.join(configDir(), 'hud.md')).trim();
  const lines = ['pony HUD is on. End this reply with the HUD footer, as its last lines, after everything else.'];
  if (custom) {
    lines.push("The footer format is the user's own, below; fill it in and print it as written:", custom);
    lines.push(`Current values: flags ${flags}${last ? `; last flag ${last}` : ''}.`);
  } else {
    lines.push('The footer is this one line, printed as given:', footer);
  }
  return lines.join('\n');
}

let raw = '';
process.stdin.setEncoding('utf8');
process.stdin.on('data', (c) => { raw += c; });
process.stdin.on('error', () => {});
process.stdin.on('end', () => {
  try {
    if (!hudOn()) return;
    let payload = {};
    try { payload = JSON.parse(raw); } catch (e) { payload = {}; }
    process.stdout.write(JSON.stringify({
      hookSpecificOutput: { hookEventName: 'UserPromptSubmit', additionalContext: context(payload) },
    }));
  } catch (e) {
    process.stderr.write(`pony hud: ${e.message}\n`);
  }
});
