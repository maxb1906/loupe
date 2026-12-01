# CLAUDE.md — Loupe

Outil de diagnostic (lenteurs, écrans bleus, consommation, énergie) de la suite de dépannage **Casse**. Lecture seule stricte.

- Module `github.com/maxb1906/loupe`, Go pur, `CGO_ENABLED=0`, GPL-3.0 ; code commun : `github.com/maxb1906/socle/v2` (`cli`, `cli/gui`, `cli/page`, `winutil`, `eventlog`, `i18n/named`), `replace ../socle` tant que le socle v2 n'est pas publié.
- Contrat suite v2 (`socle/CONTRACT.md`) : `suite info/run` (profil `diagnostic`), codes 0 à 8, `result.json` v2 ; conformité vérifiée par `TestSuiteConformance` et `suitecheck` en CI Windows.
- Interface FR / NL / EN (`locales/`, catalogue commun du socle) ; aucune chaîne utilisateur en dur.
- Code Windows dans `_windows.go` avec des faux pour les tests Linux ; ce qui n'est vérifiable que sous Windows va dans `docs/RECETTE.md`.
- Avant de pousser : `make all`.
