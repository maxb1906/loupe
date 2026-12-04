package collect

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/maxb1906/socle/v2/suite"
	"github.com/maxb1906/socle/v2/winutil"
)

const chApplication = "Application"

// Apps regroupe les plantages d'applications (WER), les compléments Office
// lents, l'état graphique et la corrélation avec les mises à jour.
type Apps struct {
	Plantages   []AppFault   `json:"plantages"`
	Blocages    []AppFault   `json:"blocages"`
	RapportsWER int          `json:"rapports_wer"`
	Complements []AddinTime  `json:"complements_outlook"`
	Desactives  int          `json:"complements_desactives"`
	GPU         []GPU        `json:"gpu"`
	TDR         int          `json:"tdr"`
	TDRDernier  time.Time    `json:"tdr_dernier,omitempty"`
	Changements []Change     `json:"changements"`
	Correlation []Correlated `json:"correlations"`
}

// AppFault regroupe les plantages (1000) ou blocages (1002) d'une
// application et d'un module fautif.
type AppFault struct {
	Nom          string    `json:"nom"` // application (+ module)
	Appli        string    `json:"appli"`
	Version      string    `json:"version,omitempty"`
	Module       string    `json:"module,omitempty"`
	ModuleVer    string    `json:"module_version,omitempty"`
	Code         string    `json:"code,omitempty"`
	CodeTexte    string    `json:"code_texte,omitempty"`
	Occurrences  int       `json:"occurrences"`
	Premiere     time.Time `json:"premiere"`
	Derniere     time.Time `json:"derniere"`
	ModuleTiers  bool      `json:"module_tiers"` // module fautif ≠ exécutable et hors Windows
	Compartiment string    `json:"compartiment,omitempty"`
}

// AddinTime est le temps de chargement d'un complément Outlook (événement 45).
type AddinTime struct {
	Nom         string `json:"nom"`
	MaxMs       int64  `json:"max_ms"`
	Occurrences int    `json:"occurrences"`
}

// GPU est une carte graphique.
type GPU struct {
	Nom       string    `json:"nom"`
	Pilote    string    `json:"pilote"`
	Date      time.Time `json:"date_pilote,omitempty"`
	AgeJours  int       `json:"age_pilote_jours"`
	Fabricant string    `json:"fabricant,omitempty"`
}

// Change est une mise à jour ou un pilote installé.
type Change struct {
	Date  time.Time `json:"date"`
	Type  string    `json:"type"` // maj | pilote
	Titre string    `json:"titre"`
}

// Correlated relie une série de plantages à des changements récents.
type Correlated struct {
	Nom         string    `json:"nom"`
	Debut       time.Time `json:"debut"`
	Changements string    `json:"changements"`
}

// Codes d'exception courants (texte FR/EN repris dans le rapport).
var exceptionCodes = map[string]suite.Text{
	"c0000005": suite.T3("violation d'accès mémoire", "geheugentoegangsfout", "memory access violation"),
	"c0000409": suite.T3("dépassement de tampon détecté (/GS)", "bufferoverloop gedetecteerd (/GS)", "stack buffer overrun detected (/GS)"),
	"c0000374": suite.T3("tas corrompu", "heap beschadigd", "heap corruption"),
	"e0434352": suite.T3("exception .NET non gérée", "onafgehandelde .NET-uitzondering", "unhandled .NET exception"),
	"e06d7363": suite.T3("exception C++ non gérée", "onafgehandelde C++-uitzondering", "unhandled C++ exception"),
	"c00000fd": suite.T3("dépassement de pile", "stackoverloop", "stack overflow"),
	"80000003": suite.T3("point d'arrêt (arrêt volontaire)", "breakpoint (bewuste stop)", "breakpoint (deliberate stop)"),
	"c0000602": suite.T3("arrêt rapide (fail fast)", "snelle stop (fail fast)", "fail fast"),
	"c000001d": suite.T3("instruction illégale", "ongeldige instructie", "illegal instruction"),
	"c0000006": suite.T3("erreur de page (fichier ou réseau indisponible)", "paginafout (bestand of netwerk niet beschikbaar)", "in-page error (file or network unavailable)"),
	"cfffffff": suite.T3("application suspendue (blocage)", "toepassing opgeschort", "application hung"),
}

func normHex(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimPrefix(s, "0x")
	if s == "" {
		return ""
	}
	for len(s) < 8 {
		s = "0" + s
	}
	return s
}

// systemModule : modules de Windows (le plantage y est souvent un symptôme).
var systemModule = regexp.MustCompile(`(?i)^(ntdll|kernelbase|kernel32|ucrtbase|msvcrt|combase|user32|win32u|gdi32|clr|coreclr|clrjit|msvcp\w*|vcruntime\w*|unknown|ole32|rpcrt4|kernel\.appcore|windows\..*)\.dll$|^unknown$`)

// CollectApps lit les plantages d'applications, Outlook, GPU et changements.
func CollectApps(env *Env) Apps {
	a := Apps{Plantages: []AppFault{}, Blocages: []AppFault{}, Complements: []AddinTime{}, GPU: []GPU{}, Changements: []Change{}, Correlation: []Correlated{}}
	since := env.Since()
	evs, err := env.Events.Query(winutil.EventQuery{Channel: chApplication, Providers: []string{"Application Error", "Application Hang", "Windows Error Reporting"}, IDs: []int{1000, 1001, 1002}, Since: since, Max: 3000})
	if err != nil {
		env.Gap(gapReason(err, env.Admin), suite.T3("Journal Application illisible : plantages d'applications non détaillés", "Logboek Toepassing onleesbaar: crashes van toepassingen niet gedetailleerd", "Application log unreadable: application crashes not detailed"))
	}
	crash := map[string]*AppFault{}
	hang := map[string]*AppFault{}
	var buckets []winutil.Event
	for _, e := range evs {
		switch {
		case e.ID == 1000 && e.Provider == "Application Error":
			addFault(crash, e, e.Data["param1"], e.Data["param2"], e.Data["param4"], e.Data["param5"], e.Data["param7"])
		case e.ID == 1002 && e.Provider == "Application Hang":
			addFault(hang, e, e.Data["param1"], e.Data["param2"], "", "", "cfffffff")
		case e.ID == 1001:
			buckets = append(buckets, e)
		}
	}
	// Compartiment WER (1001 : param1 = compartiment, param3 = type, param6 = appli) : rattaché par nom d'appli.
	for _, b := range buckets {
		app := strings.ToLower(b.Data["param6"])
		for _, f := range crash {
			if strings.ToLower(f.Appli) == app && f.Compartiment == "" {
				f.Compartiment = b.Data["param1"]
			}
		}
	}
	a.Plantages = sortFaults(crash)
	a.Blocages = sortFaults(hang)
	for _, d := range env.WERDirs {
		a.RapportsWER += countReports(d)
	}
	a.Complements = outlookAddins(env, since)
	a.Desactives = disabledAddins(env.Reg)
	a.GPU = gpus(env.Reg, env.Now)
	if tdr, err := env.Events.Query(winutil.EventQuery{Channel: chSystem, Providers: []string{"Display"}, IDs: []int{4101}, Since: since, Max: 500}); err == nil {
		a.TDR = len(tdr)
		for _, e := range tdr {
			if e.Time.After(a.TDRDernier) {
				a.TDRDernier = e.Time
			}
		}
	}
	a.Changements = changes(env, since.AddDate(0, 0, -3))
	a.Correlation = correlate(a, env)
	return a
}

func addFault(m map[string]*AppFault, e winutil.Event, app, ver, mod, modVer, code string) {
	if app == "" {
		return
	}
	code = normHex(code)
	key := strings.ToLower(app + "|" + mod + "|" + code)
	f := m[key]
	if f == nil {
		nom := app
		if mod != "" && !strings.EqualFold(mod, app) {
			nom = app + " / " + mod
		}
		f = &AppFault{Nom: nom, Appli: app, Version: ver, Module: mod, ModuleVer: modVer, Code: code, Premiere: e.Time,
			ModuleTiers: mod != "" && !strings.EqualFold(mod, app) && !systemModule.MatchString(mod)}
		if t, ok := exceptionCodes[code]; ok {
			f.CodeTexte = t.FR
		}
		m[key] = f
	}
	f.Occurrences++
	if e.Time.Before(f.Premiere) {
		f.Premiere = e.Time
	}
	if e.Time.After(f.Derniere) {
		f.Derniere = e.Time
		f.Version = ver
	}
}

func sortFaults(m map[string]*AppFault) []AppFault {
	out := []AppFault{}
	for _, f := range m {
		out = append(out, *f)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Occurrences != out[j].Occurrences {
			return out[i].Occurrences > out[j].Occurrences
		}
		return out[i].Nom < out[j].Nom
	})
	return out
}

// countReports compte les rapports WER (dossiers contenant Report.wer).
func countReports(dir string) int {
	n := 0
	ents, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	for _, e := range ents {
		if e.IsDir() {
			if _, err := os.Stat(filepath.Join(dir, e.Name(), "Report.wer")); err == nil {
				n++
			}
		}
	}
	return n
}

var addinMs = regexp.MustCompile(`(?i)\(ms\)\s*:\s*(\d+)`)
var addinName = regexp.MustCompile(`(?im)^\s*(?:Name|Nom|Naam)\s*:\s*(.+)$`)

// outlookAddins lit l'événement Outlook 45 (temps de chargement des compléments).
func outlookAddins(env *Env, since time.Time) []AddinTime {
	evs, err := env.Events.Query(winutil.EventQuery{Channel: chApplication, Providers: []string{"Outlook"}, IDs: []int{45}, Since: since, Max: 500})
	out := []AddinTime{}
	if err != nil {
		return out
	}
	m := map[string]*AddinTime{}
	for _, e := range evs {
		text := ""
		for i := 1; i <= 4; i++ {
			text += e.Data["param"+strconv.Itoa(i)] + "\n"
		}
		name := ""
		if mm := addinName.FindStringSubmatch(text); mm != nil {
			name = strings.TrimSpace(mm[1])
		} else {
			name = strings.TrimSpace(strings.SplitN(e.Data["param1"], "\n", 2)[0])
		}
		ms := int64(0)
		if mm := addinMs.FindStringSubmatch(text); mm != nil {
			ms, _ = strconv.ParseInt(mm[1], 10, 64)
		}
		if name == "" {
			continue
		}
		x := m[name]
		if x == nil {
			x = &AddinTime{Nom: name}
			m[name] = x
		}
		x.Occurrences++
		if ms > x.MaxMs {
			x.MaxMs = ms
		}
	}
	for _, x := range m {
		out = append(out, *x)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].MaxMs > out[j].MaxMs })
	return out
}

// disabledAddins compte les compléments désactivés par la résilience d'Office.
func disabledAddins(r winutil.Registry) int {
	n := 0
	for _, app := range []string{"Outlook", "Word", "Excel", "PowerPoint"} {
		vs, _ := r.Values(winutil.HKCU, `SOFTWARE\Microsoft\Office\16.0\`+app+`\Resiliency\DisabledItems`)
		n += len(vs)
	}
	return n
}

const displayClass = `SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}`

// gpus lit les adaptateurs d'affichage dans la classe de périphériques.
func gpus(r winutil.Registry, now time.Time) []GPU {
	out := []GPU{}
	keys, _ := r.Subkeys(winutil.HKLM, displayClass)
	for _, k := range keys {
		if len(k) != 4 {
			continue
		}
		p := displayClass + `\` + k
		name, _ := winutil.GetString(r, winutil.HKLM, p, "DriverDesc")
		if name == "" {
			continue
		}
		g := GPU{Nom: name}
		g.Pilote, _ = winutil.GetString(r, winutil.HKLM, p, "DriverVersion")
		g.Fabricant, _ = winutil.GetString(r, winutil.HKLM, p, "ProviderName")
		if ds, ok := winutil.GetString(r, winutil.HKLM, p, "DriverDate"); ok {
			if t, err := time.Parse("1-2-2006", ds); err == nil {
				g.Date = t
				g.AgeJours = int(now.Sub(t).Hours() / 24)
			}
		}
		out = append(out, g)
	}
	return out
}

// changes lit les mises à jour (WindowsUpdateClient 19) et pilotes installés (UserPnp 20001).
func changes(env *Env, since time.Time) []Change {
	out := []Change{}
	if evs, err := env.Events.Query(winutil.EventQuery{Channel: "Microsoft-Windows-WindowsUpdateClient/Operational", IDs: []int{19}, Since: since, Max: 500}); err == nil {
		for _, e := range evs {
			if t := e.Data["updateTitle"]; t != "" {
				out = append(out, Change{Date: e.Time, Type: "maj", Titre: t})
			}
		}
	}
	if evs, err := env.Events.Query(winutil.EventQuery{Channel: chSystem, Providers: []string{"Microsoft-Windows-UserPnp"}, IDs: []int{20001}, Since: since, Max: 500}); err == nil {
		for _, e := range evs {
			t := firstOf(e.Data["DriverDescription"], e.Data["DriverName"], e.Data["param2"])
			if t != "" {
				out = append(out, Change{Date: e.Time, Type: "pilote", Titre: t})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date.Before(out[j].Date) })
	return out
}

func firstOf(xs ...string) string {
	for _, x := range xs {
		if x = strings.TrimSpace(x); x != "" {
			return x
		}
	}
	return ""
}

// CorrelationWindow : un changement compte s'il précède la série de 3 jours au plus.
const CorrelationWindow = 72 * time.Hour

// correlate relie les séries de plantages (≥ 3) et de TDR (≥ 2) aux
// changements installés dans les 3 jours précédant leur premier épisode,
// à condition que la série ait commencé après le début de la période.
func correlate(a Apps, env *Env) []Correlated {
	out := []Correlated{}
	start := env.Since().Add(24 * time.Hour)
	find := func(name string, first time.Time) {
		if first.Before(start) {
			return // série déjà en cours au début de la période : pas de corrélation fiable
		}
		var titles []string
		for _, c := range a.Changements {
			if !c.Date.After(first) && first.Sub(c.Date) <= CorrelationWindow {
				titles = append(titles, c.Titre)
			}
		}
		if len(titles) > 0 {
			if len(titles) > 4 {
				titles = append(titles[:4], "…")
			}
			out = append(out, Correlated{Nom: name, Debut: first, Changements: strings.Join(titles, " ; ")})
		}
	}
	for _, f := range a.Plantages {
		if f.Occurrences >= 3 {
			find(f.Nom, f.Premiere)
		}
	}
	if a.TDR >= 2 {
		evs, _ := env.Events.Query(winutil.EventQuery{Channel: chSystem, Providers: []string{"Display"}, IDs: []int{4101}, Since: env.Since(), Max: 500})
		first := time.Time{}
		for _, e := range evs {
			if first.IsZero() || e.Time.Before(first) {
				first = e.Time
			}
		}
		if !first.IsZero() {
			find("GPU (TDR)", first)
		}
	}
	return out
}
