# Changelog

## Non publié (pistes, lot casse)

- Plantages d'applications détaillés (Application Error 1000, Application Hang 1002, compartiment WER 1001, rapports ReportArchive/ReportQueue) : regroupement application + module fautif, codes d'exception expliqués.
- Compléments Outlook lents (événement 45) et compléments désactivés par la résilience d'Office ; renvoi vers Plumier.
- Cartes graphiques et pilotes (âge), réinitialisations du pilote graphique (Display 4101).
- Corrélation des séries de plantages et de TDR avec les mises à jour (WindowsUpdateClient 19) et pilotes (UserPnp 20001) installés dans les 3 jours précédents.
- Nouvelle commande `loupe crashes [--days 30]` ; nouvelles règles `apps.crash.module`, `apps.crash.recurrent`, `apps.hang.recurrent`, `office.addin.slow`, `office.addin.disabled`, `gpu.tdr`, `gpu.driver.old`, `update.correlation`.
- Règles : néerlandais facultatif (`nl`), repli sur l'anglais.

## 2.0.0 — à publier (réorganisation des suites)

- Dépôt autonome (extrait d'`etabli/loupe` avec son historique) ; Loupe rejoint la suite de dépannage **Casse**.
- Contrat suite v2 : `suite info/run` (profil `diagnostic`), `result.json` v2 (le `manifest.json` est absorbé), codes de sortie 0 à 8 (mauvaise utilisation 3 → 7, annulé → 4).
- Interface et rapports en néerlandais.
- Journaux d'événements lus par le lecteur commun des suites (`socle/eventlog`).
- `windows/arm64` ajouté.
