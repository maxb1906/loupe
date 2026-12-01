# Loupe

**Diagnosis of slowness, blue screens and resource usage on a Windows computer** — tool of the **[Casse](https://github.com/maxb1906/casse)** troubleshooting suite (printing, peripherals, displays, connectivity, traffic, hardware, slowness).

[Version française](README.md) · [GPL-3.0](LICENSE) licence · strictly read-only

Loupe answers "why is this computer slow or unstable?" by reading event logs, the registry and counters, then suggests leads (and, when relevant, the matching **Purge** action). It never changes the computer.

## Usage

Double-click `loupe.exe`: graphical interface (FR / NL / EN). Command line:

```bat
loupe.exe diagnose [--minutes 0|1|5] [--days 30|90] [--out folder] [--lang fr|nl|en]
loupe.exe compare before\result.json after\result.json
```

Boot (duration, degradations 101-110, Fast Startup, real uptime), logon (GPO, scripts, failing services, temporary profile, startup apps, unreachable network drives), stability (blue screens, WHEA, minidumps with suspect driver; put `cdb.exe` next to Loupe for `!analyze -v`), resource usage (processes, sampling, committed memory, probable leaks), power (battery, SRUM energy per app, wake timers, `powercfg` reports).

Run Loupe **in the user's session**, then "Restart as administrator" for minidumps and SRUM. Outputs (`--out`): `result.json` (suite contract v2), standalone `report.html`, `ticket.md`, `artefacts\`.

## Exit codes (suite contract v2)

0 OK · 1 warnings · 2 problems · 3 execution error · 4 interrupted · 5 insufficient rights · 7 usage error.

## In the consoles

`loupe.exe suite info --json` / `suite run --profile diagnostic`: driven by the **Casse** console ("Slow / unstable computer": Loupe → Rodage `info`), and usable by the Géomètre and Établi consoles when present in `outils\`. Data in `loupe-data\` next to the exe (or `--data`).

## History

Loupe was part of the Établi suite (`etabli/loupe`) until the December 2026 suite reorganisation; this repository keeps its history (`git filter-repo`).
