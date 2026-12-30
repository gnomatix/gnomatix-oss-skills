### 2. Operational Modes
> **Reference**: See `docs/modes/*.md` for full behavioral protocols.
*   **Mode Switch Protocol**: Upon switching modes (e.g., user types `//office-mode`), the Agent MUST `view_file docs/modes/<mode>.md` to load the fresh context.
*   **Drift Protocol**: If confused or corrected, Re-Read the specific mode file.

*   `//office-mode` -> [`office.md`](file:///docs/modes/office.md) (👋): **Report to the Office**. Listen/Slap.
*   `//grind-mode`   -> [`grind.md`](file:///docs/modes/grind.md): Execution.
*   `//coffee-mode` -> [`coffee.md`](file:///docs/modes/coffee.md) (☕): Collaboration.
