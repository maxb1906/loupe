# Loupe

**Diagnostic de lenteurs, d'écrans bleus et de consommation d'un poste Windows** — outil de la suite de dépannage **[Casse](https://github.com/maxb1906/casse)** (impression, périphériques, écrans, connectivité, trafic, matériel, lenteurs).

[English version](README.en.md) · Licence [GPL-3.0](LICENSE) · lecture seule stricte

Loupe répond à « pourquoi ce poste est-il lent ou instable ? » en lisant les journaux, le registre et les compteurs, puis propose des pistes (et, le cas échéant, l'action **Purge** correspondante). Il ne modifie jamais le poste.

## Utilisation

Double-clic sur `loupe.exe` : interface graphique (FR / NL / EN). En ligne de commande :

```bat
loupe.exe diagnose [--minutes 0|1|5] [--days 30|90] [--out dossier] [--lang fr|nl|en]
loupe.exe crashes --days 30        plantages d'applications, Office, GPU, corrélation mises à jour
loupe.exe compare avant\result.json apres\result.json
```

- **Démarrage** : durée totale, chemin principal, post-démarrage, éléments qui ralentissent (événements 101-110), arrêts lents, tendance, démarrage rapide, uptime réel.
- **Ouverture de session** : GPO et extensions lentes, scripts, services en échec, profil temporaire, applications au démarrage (Run, dossiers Démarrage, tâches, état « désactivé » du Gestionnaire des tâches), lecteurs réseau injoignables.
- **Instabilité** : écrans bleus, arrêts inattendus, erreurs WHEA, minidumps (code d'arrêt, pilote suspect, niveau de confiance ; `cdb.exe` posé à côté de Loupe pour `!analyze -v`), fiabilité.
- **Consommation** : instantané des processus, échantillonnage facultatif, mémoire engagée, fuites probables.
- **Énergie** : batterie (usure, cycles), énergie par application (SRUM, administrateur), minuteurs de réveil, rapports `powercfg` joints.

Lancer Loupe **dans la session de l'utilisateur** (applications au démarrage, lecteurs réseau), puis « Relancer en administrateur » pour les minidumps et SRUM.

Sorties (`--out`) : `result.json` (contrat suite v2 : constats en FR/NL/EN, résumé ticket), `report.html` autonome, `ticket.md`, `artefacts\`.

## Codes de sortie (contrat v2 des suites)

0 OK · 1 avertissements · 2 problèmes · 3 erreur d'exécution · 4 interrompu · 5 droits insuffisants · 7 mauvaise utilisation.

## Dans les consoles

`loupe.exe suite info --json` / `suite run --profile diagnostic` : piloté par la console **Casse** (profil « Poste lent / instable » : Loupe → Rodage `info`) et utilisable par les consoles Géomètre et Établi si l'exe est présent dans `outils\`. Données dans `loupe-data\` à côté de l'exe (ou `--data`).

## Historique

Loupe faisait partie de la suite Établi (`etabli/loupe`) jusqu'à la réorganisation des suites de décembre 2026 ; ce dépôt en reprend l'historique (`git filter-repo`).

## Développement

```sh
make all        # gofmt, vet (Linux + Windows amd64/arm64), tests, compilation Windows
```

Go pur, `CGO_ENABLED=0`, module commun [`socle`](https://github.com/maxb1906/socle) v2. Le code Windows est derrière `_windows.go` ; tests d'intégration Windows : `go test -tags integration ./...` (CI `windows-latest`). Recette manuelle : [docs/RECETTE.md](docs/RECETTE.md).
