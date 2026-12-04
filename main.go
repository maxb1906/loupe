// Loupe — diagnostic des lenteurs au démarrage, des écrans bleus et de la
// consommation en arrière-plan (lecture seule). Sans argument : interface
// graphique ; avec une commande : CLI conforme au contrat suite v2 (socle).
package main

import (
	"embed"
	"fmt"
	"os"

	"github.com/maxb1906/loupe/internal/diag"
	"github.com/maxb1906/socle/v2/cli"
	i18n "github.com/maxb1906/socle/v2/i18n/named"
	"github.com/maxb1906/socle/v2/suite"
)

var version = "dev"

//go:embed locales/*.json
var locales embed.FS

func newTool() *cli.Tool {
	t := &cli.Tool{
		Name: "loupe", Title: suite.T3("Loupe", "Loupe", "Loupe"), Version: version, Schema: "loupe/1", Writes: false,
		Suite:  suiteSpec,
		Bundle: cli.NewBundle(i18n.Sub(locales, "locales")),
	}
	t.Commands = []*cli.Command{
		{
			Name: "diagnose", Output: true, Risk: cli.RiskNone, Admin: suite.AdminRecommended,
			Desc: suite.T3("Diagnostic complet : démarrage, session, écrans bleus, consommation, énergie", "Volledige diagnose: opstarten, aanmelden, blauwe schermen, gebruik van middelen, energie", "Full diagnosis: boot, logon, blue screens, resource usage, power"),
			Flags: []cli.FlagSpec{
				{Name: "minutes", Kind: "int", Desc: suite.T3("échantillonnage des processus (0 = désactivé, 1 ou 5)", "bemonstering van processen (0 = uit, 1 of 5)", "process sampling (0 = off, 1 or 5)")},
				{Name: "days", Kind: "int", Desc: suite.T3("période analysée en jours (30 ou 90, défaut 90)", "periode in dagen (30 of 90, standaard 90)", "period in days (30 or 90, default 90)")},
			},
			Run: runDiagnose,
		},
		{
			Name: "crashes", Output: true, Risk: cli.RiskNone, Admin: suite.AdminNo,
			Desc: suite.T3("Plantages et blocages d'applications, compléments Office, pilote graphique, corrélation avec les mises à jour", "Crashes en vastlopers van toepassingen, Office-invoegtoepassingen, grafisch stuurprogramma, verband met updates", "Application crashes and hangs, Office add-ins, display driver, correlation with updates"),
			Flags: []cli.FlagSpec{
				{Name: "days", Kind: "int", Desc: suite.T3("période analysée en jours (défaut 30)", "periode in dagen (standaard 30)", "period in days (default 30)")},
			},
			Run: runCrashes,
		},
		{
			Name: "compare", Output: true, Risk: cli.RiskNone, Admin: suite.AdminNo, Args: "<avant/result.json> <apres/result.json>",
			Desc: suite.T3("Compare deux diagnostics (avant / après intervention)", "Twee diagnoses vergelijken (voor / na)", "Compare two diagnoses (before / after)"),
			Run:  runCompare,
		},
	}
	t.GUI = func(lang string) int { return runGUI(t, lang) }
	return t
}

func runDiagnose(c *cli.Context) (*cli.Outcome, error) {
	minutes := c.Opts.Int("minutes", 0)
	if minutes < 0 || minutes > 60 {
		return nil, fmt.Errorf("--minutes : 0 à 60")
	}
	days := c.Opts.Int("days", 90)
	if days < 1 || days > 365 {
		return nil, fmt.Errorf("--days : 1 à 365")
	}
	art, err := c.Out.ArtefactDir()
	if err != nil {
		return nil, err
	}
	defer c.Out.PruneArtefacts()
	c.Logf("%s", c.T("loupe.running"))
	d, err := diag.Run(c, diag.Options{Days: days, SampleMinutes: minutes, ArtefactDir: art, Progress: c.Progress})
	if err != nil {
		return nil, err
	}
	return diag.Outcome(d, c.Lang), nil
}

func runCrashes(c *cli.Context) (*cli.Outcome, error) {
	days := c.Opts.Int("days", 30)
	if days < 1 || days > 365 {
		return nil, fmt.Errorf("--days : 1 à 365")
	}
	return diag.CrashesOutcome(diag.Crashes(c, days), c.Lang), nil
}

func runCompare(c *cli.Context) (*cli.Outcome, error) {
	if len(c.Opts.Args) != 2 {
		return nil, fmt.Errorf("compare : deux fichiers result.json attendus")
	}
	before, rb, err := diag.LoadResult(c.Opts.Args[0])
	if err != nil {
		return nil, err
	}
	after, ra, err := diag.LoadResult(c.Opts.Args[1])
	if err != nil {
		return nil, err
	}
	return diag.CompareOutcome(diag.Compare(before, after, rb.Ended, ra.Ended), c.Lang), nil
}

func main() {
	os.Exit(newTool().Main(os.Args[1:]))
}
