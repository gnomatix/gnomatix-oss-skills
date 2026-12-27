# stellar-fart — Antigravity Platform Package

Install into Antigravity Desktop / CLI (`~/.gemini/config/plugins/stellar-fart`) from the `plugins/stellar-fart` directory:

```sh
make install-agy
```

This copies the cross-platform plugin assets, compiles the host native binary at `hooks/bin/stellar-fart`, and installs `platforms/antigravity/plugin.json` and `platforms/antigravity/hooks.json` (`PreInvocation`, exiting `{}` in `<5 ms` when `invocationNum != 0`) at the Antigravity plugin root.
