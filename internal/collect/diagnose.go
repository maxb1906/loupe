package collect

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/maxb1906/loupe/internal/rules"
	"github.com/maxb1906/socle/v2/suite"
)

// Diagnose lance tous les collecteurs puis le moteur de conclusions.
func Diagnose(env *Env, rs []rules.Rule) (*Diagnosis, error) {
	if env.Days <= 0 {
		env.Days = 90
	}
	d := &Diagnosis{PeriodeJours: env.Days}
	env.progress(5, "boot")
	d.Boot = CollectBoot(env)
	env.progress(20, "logon")
	d.Session = CollectLogon(env)
	env.progress(40, "bsod")
	d.BSOD = CollectBSOD(env)
	env.progress(55, "reliability")
	d.Fiabilite = CollectReliability(env)
	env.progress(60, "apps")
	d.Applis = CollectApps(env)
	env.progress(65, "procs")
	d.Conso = CollectProcs(env)
	env.progress(90, "power")
	d.Energie = CollectPower(env)
	env.progress(97, "rules")
	facts, err := Facts(d)
	if err != nil {
		return nil, err
	}
	d.Conclusions = rules.Evaluate(rs, facts)
	if d.Conclusions == nil {
		d.Conclusions = []suite.Finding{}
	}
	d.Lacunes = dedupGaps(env.gaps)
	env.progress(100, "done")
	return d, nil
}

// DiagnoseApps ne lance que le collecteur des plantages d'applications et
// les règles qui le concernent (commande « loupe crashes »).
func DiagnoseApps(env *Env, rs []rules.Rule) *Diagnosis {
	if env.Days <= 0 {
		env.Days = 30
	}
	d := &Diagnosis{PeriodeJours: env.Days, Applis: CollectApps(env)}
	facts, err := Facts(&Diagnosis{PeriodeJours: env.Days, Applis: d.Applis})
	if err == nil {
		for _, c := range rules.Evaluate(rs, facts) {
			if strings.HasPrefix(c.ID, "apps.") || strings.HasPrefix(c.ID, "office.") || strings.HasPrefix(c.ID, "gpu.") || strings.HasPrefix(c.ID, "update.") {
				d.Conclusions = append(d.Conclusions, c)
			}
		}
	}
	if d.Conclusions == nil {
		d.Conclusions = []suite.Finding{}
	}
	d.Lacunes = dedupGaps(env.gaps)
	return d
}

// Facts convertit le diagnostic en arbre générique pour les règles.
func Facts(d *Diagnosis) (map[string]any, error) {
	b, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	return m, json.Unmarshal(b, &m)
}

func dedupGaps(gs []suite.Gap) []suite.Gap {
	seen := map[string]bool{}
	out := []suite.Gap{}
	for _, g := range gs {
		k := g.Reason + "|" + g.Impact.FR
		if !seen[k] {
			seen[k] = true
			out = append(out, g)
		}
	}
	return out
}

// WERDirs renvoie les dossiers de rapports WER (machine et utilisateur).
func WERDirs() []string {
	var out []string
	for _, base := range []string{os.Getenv("ProgramData"), os.Getenv("LOCALAPPDATA")} {
		if base != "" {
			out = append(out, filepath.Join(base, "Microsoft", "Windows", "WER", "ReportArchive"), filepath.Join(base, "Microsoft", "Windows", "WER", "ReportQueue"))
		}
	}
	return out
}
