#!/usr/bin/env node
// pony HUD switch: the on/off state of the HUD footer, kept in the user's state directory.
//
//   node hud.mjs toggle     flip the state and print it
//   node hud.mjs on | off   set the state and print it
//   node hud.mjs status     print the state
//
// The state file is $XDG_STATE_HOME/pony/hud.json (~/.local/state/pony/hud.json when unset);
// hooks/hud.js reads it on each prompt. Prints "hud on" or "hud off". Exit codes: 0 done;
// 1 the state could not be written; 2 usage error. Node 18+, no dependencies.

import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

export function stateFile(env = process.env) {
  const base = env.XDG_STATE_HOME || path.join(os.homedir(), '.local', 'state');
  return path.join(base, 'pony', 'hud.json');
}

export function readHud(env = process.env) {
  try { return JSON.parse(fs.readFileSync(stateFile(env), 'utf8')).hud === true; } catch { return false; }
}

export function writeHud(on, env = process.env) {
  const target = stateFile(env);
  const tmp = `${target}.tmp.${process.pid}.${Date.now()}`;
  try {
    fs.mkdirSync(path.dirname(target), { recursive: true });
    fs.writeFileSync(tmp, JSON.stringify({ hud: on, changed: new Date().toISOString() }) + '\n', 'utf8');
    fs.renameSync(tmp, target);
    return true;
  } catch (e) {
    try { fs.unlinkSync(tmp); } catch { /* best-effort cleanup */ }
    process.stderr.write(`could not write ${target}: ${e.message}\n`);
    return false;
  }
}

function main(argv) {
  const cmd = argv[0];
  if (argv.length !== 1 || !['toggle', 'on', 'off', 'status'].includes(cmd)) {
    process.stderr.write('usage: hud.mjs toggle | on | off | status\n');
    return 2;
  }
  let on = readHud();
  if (cmd !== 'status') {
    on = cmd === 'toggle' ? !on : cmd === 'on';
    if (!writeHud(on)) return 1;
  }
  process.stdout.write(`hud ${on ? 'on' : 'off'}\n`);
  return 0;
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  process.exit(main(process.argv.slice(2)));
}
