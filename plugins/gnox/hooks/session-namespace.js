// gnox — SessionStart hook (every source, including "compact" after a compaction)
//
// Establishes the GNOMATIX Namespacing Convention and surfaces the Active GNOX
// Marketplace Topology (installed standalone/complementary plugins and optional
// local tools) across the working session.
//
// Cross-platform per marketplace CLAUDE.md: pure Node, no subprocess spawning, no
// hardcoded Unix paths, every fs call wrapped in try/catch, fail-open.

'use strict';

const path = require('path');
const { safeReadJson } = require('./lib/fs-safe');
const { discoverMarketplace, formatTopologySummary } = require('./lib/gnox-discovery');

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

function normalizeNamespaceSegment(seg) {
  return String(seg || '')
    .trim()
    .replace(/^@[a-z0-9._-]+\//i, '')
    .replace(/[\\/:\s]+/g, '-')
    .replace(/[^a-zA-Z0-9._-]/g, '')
    || 'workspace';
}

function detectWorkspaceRoot(projectDir) {
  if (!projectDir || typeof projectDir !== 'string') return 'workspace';
  const absDir = path.resolve(projectDir);

  const readmeImageConfigs = [
    path.join(absDir, '.claude', 'readme-images.json'),
    path.join(absDir, 'config', 'readme-images.json'),
    path.join(absDir, 'readme-images.json'),
    path.join(absDir, 'plugins', 'update-readme-images', 'config', 'readme-images.json'),
  ];
  for (const cfgPath of readmeImageConfigs) {
    const cfg = safeReadJson(cfgPath);
    if (cfg && typeof cfg.workspace_root === 'string' && cfg.workspace_root.trim()) {
      return normalizeNamespaceSegment(cfg.workspace_root);
    }
  }

  const mp = safeReadJson(path.join(absDir, '.claude-plugin', 'marketplace.json'));
  if (mp && typeof mp.name === 'string' && mp.name.trim()) {
    return normalizeNamespaceSegment(mp.name);
  }

  const pkg = safeReadJson(path.join(absDir, 'package.json'));
  if (pkg && typeof pkg.name === 'string' && pkg.name.trim()) {
    return normalizeNamespaceSegment(pkg.name);
  }

  return normalizeNamespaceSegment(path.basename(absDir));
}

// Mandatory-use rule: every installed GNOX plugin that applies is invoked before
// any response or action. The three satori enclosures are carried untranslated,
// as satori ships them.
function buildMandatoryUseLines(topology) {
  const installed = topology && Array.isArray(topology.installedPlugins)
    ? topology.installedPlugins
    : [];
  const pluginList = installed.length ? installed.join(', ') : 'gnox (standalone)';
  return [
    `7. Mandatory Use of Every Installed GNOX Plugin ⊨({悟}∪{信}∪{義}):`,
    `   - If there is even a 1% chance that an installed GNOX plugin or skill applies to what you are doing, you MUST invoke it. You do not have a choice, and you cannot rationalize your way out of it.`,
    `   - Invoke every applicable GNOX skill BEFORE any response or action, including clarifying questions, exploring the codebase, and checking files. Read the skill's current text and follow it exactly; never work from what you remember of it.`,
    `   - This binds every installed plugin, under every circumstance in which it applies: ${pluginList}. Check each one against the task at hand (/gnox:<plugin> lists its skills); when several apply, use all of them.`,
    `   - These thoughts mean you are rationalizing, so stop and invoke the skill: "this is just a simple question"; "I need more context first"; "let me look at the files first"; "this doesn't need a formal skill"; "I remember this skill"; "the skill is overkill"; "I'll just do this one thing first".`,
    `   - Only a direct instruction from the human owner takes precedence over a skill. A skill takes precedence over default behavior.`,
  ];
}

function buildNamespacingContext(workspaceRoot, topology) {
  return [
    `[gnox] GNOMATIX Namespacing Convention & Marketplace Topology active for this session (workspace_root = "${workspaceRoot}"):`,
    `1. Hierarchical Path & Config Namespace (workspace_root:subdir:...):`,
    `   - Scope directories, packages, plugins, style guides, and rules using colon-delimited paths rooted at "${workspaceRoot}" (e.g. "${workspaceRoot}", "${workspaceRoot}:plugins:<name>", "${workspaceRoot}:packages:<pkg>").`,
    `   - Normalize "/" and "\\" separators (and optional "[...]" brackets) to ":". Child namespaces inherit from parent namespaces top-down from "${workspaceRoot}" unless "inherit": false is explicitly set.`,
    `2. CLI-Safe Callouts & 4-Step Namespace Resolution ([NS]{@target}):`,
    `   - Format asynchronous notifications, proposed-revision gates, and action items as: [NS]{@target} <message> #domain #urgency #action (never bare @person tokens, which trigger CLI file-attachment parsers).`,
    `   - Resolve [NS] strictly in order: (a) explicit [NS] stated by the user -> (b) active task/Bead namespace -> (c) directory or frontmatter "up:" chain to "${workspaceRoot}:<subdir>" -> (d) [UNRESOLVED] #needs-namespace (never guess silently).`,
    `3. Inline Registry Grounding («term» [CURIE]):`,
    `   - When tagging named entities (ontology-lookup / inaudible-markup), tag first mention only using silent guillemets and Bioregistry CURIEs: «term» [PREFIX:id].`,
    `4. Marketplace Command Routing (/gnox:<plugin>[:<skill>]):`,
    `   - Route marketplace skills systematically via /gnox:<plugin> (main skill), /gnox:<plugin>:<skill> (sub-skill), and /gnox:<plugin>:<group>:<cmd> (sub-command).`,
    formatTopologySummary(topology),
    `6. Atomic Git-Flow River Steering ("Be the River, Not the Rock"):`,
    `   - Embody the flow mindset in observable Git action: work in short-lived, fit-to-purpose "feature/<topic>" and "bugfix/<topic>" branches cut from a synchronized integration branch ("develop" or "main"), make verified atomic commits, merge back into "develop" / "main" as a high priority as soon as verified, push promptly to the authoritative remote, and retire the topic branch (honoring any explicit repository or user commit/push gate).`,
    `   - Keep the bionic team's stream clear by proactively flagging and avoiding flow-obstructing "rocks": long-lived divergent branches, sprawling unpushed local working trees, and unauthorized Pull Requests. When satori is active alongside gnox, treat any drift toward these rocks as an observable satori-incompatibility and surface/correct it immediately.`,
    ...buildMandatoryUseLines(topology),
  ].join('\n');
}

// --format picks the output each CLI documents for its session-start hook:
//   claude, codex, gemini  {"hookSpecificOutput":{"hookEventName":...,"additionalContext":...}}
//   antigravity            {"injectSteps":[{"systemMessage":{"systemMessage":...}}]}
//   kiro, plain            the text itself on stdout
// Default: claude. scripts/register-hooks.js writes the entry for each CLI other than Claude Code.
function formatArg() {
  const i = process.argv.indexOf('--format');
  return i >= 0 && process.argv[i + 1] ? String(process.argv[i + 1]).toLowerCase() : 'claude';
}

function emit(text, eventName, format) {
  if (format === 'kiro' || format === 'plain') {
    process.stdout.write(text.endsWith('\n') ? text : text + '\n');
  } else if (format === 'antigravity') {
    process.stdout.write(JSON.stringify({ injectSteps: [{ systemMessage: { systemMessage: text } }] }));
  } else {
    process.stdout.write(
      JSON.stringify({ hookSpecificOutput: { hookEventName: eventName, additionalContext: text } })
    );
  }
}

(async () => {
  let payload = {};
  try {
    payload = JSON.parse((await readStdin()) || '{}');
  } catch {
    payload = {};
  }

  try {
    const projectDir =
      (payload && payload.cwd) ||
      process.env.CLAUDE_PROJECT_DIR ||
      process.cwd();
    // PostCompact takes no hookSpecificOutput; post-compaction context goes in
    // through SessionStart (source "compact").
    const eventName = 'SessionStart';
    const homeOverride = process.env.GNOX_DISCOVERY_HOME || undefined;
    const includeUser = process.env.GNOX_DISCOVERY_NO_USER !== '1';
    const workspaceRoot = detectWorkspaceRoot(projectDir);
    const topology = discoverMarketplace({
      projectDir,
      homeDir: homeOverride,
      includeUser,
    });
    const additionalContext = buildNamespacingContext(workspaceRoot, topology);

    emit(additionalContext, eventName, formatArg());
  } catch (err) {
    try {
      process.stderr.write(`[gnox] session-namespace error (ignored): ${err && err.message}\n`);
    } catch { /* ignore */ }
  }
})();
