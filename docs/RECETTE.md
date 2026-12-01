# Recette Loupe sur VM Windows

Banc et conventions : ceux de la recette d'Établi (W10-SALE, W11-AD, W11-ENTRA, snapshot avant recette). Copier `loupe.exe` (ou le bundle `casse-suite`) sur la VM.

## Généralités
- [ ] `loupe.exe suite info --json` : `"contract": "2"`, profil `diagnostic`.
- [ ] `loupe.exe suite run --profile diagnostic --out C:\t\o --data C:\t\d --lang nl` : NDJSON, `result.json` v2 avec résumé NL ; rien hors `C:\t`.
- [ ] Double-clic : interface en français ; le sélecteur passe en néerlandais puis en anglais.
- [ ] `loupe.exe diagnose --nope` → code 7 (mauvaise utilisation).

## Diagnostic
- [ ] W10-SALE, utilisateur standard : `loupe diagnose` → code 0/1/2, lacunes « minidumps : droits administrateur » et « SRUM » signalées.
- [ ] Administrateur : démarrages (durée, chemin principal), tendance, éléments qui ralentissent (101-110) cohérents avec l'Observateur d'événements (lecteur commun `socle/eventlog`).
- [ ] Démarrage rapide détecté ; uptime réel cohérent avec `systeminfo`.
- [ ] W11-AD : GPO lentes et script de session lent signalés.
- [ ] Service cassé (`sc config <svc> binPath= C:\x.exe`) → « service en échec » avec renvoi Purge.
- [ ] Lecteur réseau vers un serveur éteint → « lecteur injoignable ».
- [ ] Écran bleu provoqué (`NotMyFault64.exe /crash`) : plantage listé, minidump lu, `myfault.sys` désigné ; avec `cdb.exe` : confiance « haute ».
- [ ] Portable : santé de batterie, `artefacts\battery-report.html`.
- [ ] `--minutes 1` : échantillonnage, processus gourmand et fuite simulée signalés.
- [ ] `loupe compare avant\result.json apres\result.json` : résolues / persistantes / nouvelles.
- [ ] Console Casse, profil « Poste lent / instable » : Loupe puis Rodage `info`, dossier d'intervention complet.
