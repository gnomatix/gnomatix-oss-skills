# word-lineage

![word-lineage](assets/images/word-lineage-banner.jpg)

> An [Agent Skill](https://agentskills.io) that traces an English word's lineage phylogenetically: which layer of English it came from (native Germanic, Norse, Latin, French, other), the evidence that decides it, and the literal meaning read off the family tree. Each word is placed on a bundled NEXUS network of English and its donor languages, with a cross-language synonym map grouped by shared root.

For anyone who wants a working definition of a word settled from its lineage, without a thesaurus or a dictionary argument.

<!-- BEGIN: gnomatix-promo-include -->
<p>
  <a href="https://www.buymeacoffee.com/gnomatix">
    <img src="https://img.buymeacoffee.com/button-api/?text=Buy+me+a+coffee&emoji=&slug=gnomatix&button_colour=BD5FFF&font_colour=ffffff&font_family=Cookie&outline_colour=000000&coffee_colour=FFDD00" alt="Buy Me A Coffee — gnomatix">
  </a>
</p>

<!-- For JS-rendering contexts (the BMC-supplied script tag, preserved as authored):
<script type="text/javascript"
  src="https://cdnjs.buymeacoffee.com/1.0.0/button.prod.min.js"
  data-name="bmc-button"
  data-slug="gnomatix"
  data-color="#BD5FFF"
  data-emoji=""
  data-font="Cookie"
  data-text="Buy me a coffee"
  data-outline-color="#000000"
  data-font-color="#ffffff"
  data-coffee-color="#FFDD00"></script>
-->
<!-- END: gnomatix-promo-include -->

## Skills

| Skill | Role |
|---|---|
| [`word-lineage`](skills/word-lineage/SKILL.md) | Invoked as `/word-lineage <word or words>`. Runs an eight-step procedure per word: core or new vocabulary, similarity to each candidate source language, conjugation and morphology, the synonym set broken into literal sources, fossils and drift, the historical wave, a cross-language literal synonym map placed on the network, and a working definition read off the lineage. A word-choice mode (`/word-lineage meaning: <phrase>`) lists candidate synonyms with their literal senses and picks the one that matches. |

## Why

English is a layered language. Each wave of contact (Roman and church Latin, Norse settlement, Norman French, later scholarly Latin and Greek, modern borrowings) left its own words beside the native ones, so most concepts have a synonym set whose members come from different layers: begin / commence / initiate, ask / inquire, kingly / royal / regal. Core vocabulary (air, water, egg, eat, die) stays native; words for the things a ruling group brought in come from that group's language. Verb conjugation and suffixes carry their layer too: strong vowel-changing verbs are Germanic, `-ate` / `-ize` / `-ment` / `-ity` are Latin or French, `-ness` / `-hood` / `-ship` are Germanic.

Breaking each synonym down to its literal source separates the set by literal meaning instead of letting it blur together. The skill does that systematically and gives one answer per word.

## How it works

```
/word-lineage <word>
        │
        ▼
 ┌──────────────────────────────────────┐
 │ Steps 1–6: core vs new, similarity,  │
 │ morphology, synonym set, drift,      │
 │ historical wave                      │
 └────────────────┬─────────────────────┘
                  ▼
 ┌──────────────────────────────────────┐
 │ Step 7: cross-language synonym map,  │
 │ root groups placed on the network,   │
 │ path to English via split or merge   │
 │ edge (R0–R7) with its date           │
 └────────────────┬─────────────────────┘
                  ▼
 ┌──────────────────────────────────────┐
 │ Step 8: working definition = the     │
 │ literal meaning read off the lineage │
 └──────────────────────────────────────┘
```

The network is [`reference/lineage-network.nex`](skills/word-lineage/reference/lineage-network.nex) (NEXUS, Newick tree, branch lengths in approximate centuries; a heuristic, not a measurement) with a terminal rendering in [`reference/lineage-network.txt`](skills/word-lineage/reference/lineage-network.txt). Merge edges R0–R7 mark the borrowing waves, including the back-loans from English into German, Dutch and French. The skill marks facts taken from recall as "recall" and cites any dictionary it checked. When an answer is wrong, the correction goes into the skill as a dated refinement.

## Install

### Claude Code

From the parent marketplace repo:

```sh
/plugin marketplace add gnomatix/gnomatix-oss-skills
/plugin install word-lineage@gnomatix-oss-skills
```

### Manual Claude Code install

```sh
mkdir -p ~/.claude/skills
cp -r plugins/word-lineage/skills/* ~/.claude/skills/
```

### Other CLIs (cross-CLI Agent Skills standard)

The [`skills/`](skills/) subdirectory follows the cross-CLI [Agent Skills](https://agentskills.io) standard. Each CLI has its own install location — see the parent repo's README for per-CLI pointers, or each CLI's documentation.

## Layout

```
plugins/word-lineage/
├── .claude-plugin/
│   └── plugin.json
├── README.md
└── skills/
    └── word-lineage/
        ├── SKILL.md
        └── reference/
            ├── lineage-network.nex
            └── lineage-network.txt
```

## Hook audit (2026-11-23)

This plugin registers **no automatic lifecycle or tool hooks**: its [plugin manifest](.claude-plugin/plugin.json) contains no hook registration, and it ships no `hooks/hooks.json` or hook installer. Installing it adds no hook subprocess, recurring hook file write, hook network request, or hook model call. Skill execution and explicitly invoked commands can still consume model tokens, use tools, and write their requested outputs; those costs are separate from automatic hooks.

**Required or optional:** no hook is required to load or invoke this plugin's skills or commands. Any lifecycle hook supplied by a separately installed plugin belongs to that plugin and must be accounted for there.

**My audit assessment:** no automatic hook implementation needs justification in this plugin. This finding establishes the absence of registered hooks; it does not measure the cost or validate the behavior of the skill itself.

<!-- BEGIN: gnomatix-license-include -->
## License

**[Business Source License 1.1](https://github.com/gnomatix/gnomatix-oss-skills/blob/main/LICENSE)** (`BUSL-1.1`). The source is available, but this is not OSI open source.

**Commercial use is strictly prohibited without a paid commercial licensing / usage agreement with GNOMATIX.** Use by or for any government, government agency or charity is commercial use. Contact GNOMATIX first to arrange either of these:
- an ongoing support & development agreement
- a reasonable one-time usage fee, paid via [Buy Me a Coffee](https://www.buymeacoffee.com/gnomatix)

Both support continued development work on GNOMATIX projects. Contact: [`sales@gnomatix.com`](mailto:sales@gnomatix.com) or [LinkedIn](https://www.linkedin.com/company/gnomatix). General product support: [`support@gnomatix.com`](mailto:support@gnomatix.com).

The full terms, including the Additional Use Grant, the Change Date and the Change License, are in [`LICENSE`](https://github.com/gnomatix/gnomatix-oss-skills/blob/main/LICENSE).
<!-- END: gnomatix-license-include -->
