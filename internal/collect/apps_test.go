package collect

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/maxb1906/loupe/internal/rules"
	"github.com/maxb1906/socle/v2/winutil"
)

func appsEnv(t *testing.T) *Env {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	ago := func(h int) time.Time { return now.Add(-time.Duration(h) * time.Hour) }
	crash := func(h int, app, mod, code string) winutil.Event {
		return winutil.Event{Channel: "Application", Provider: "Application Error", ID: 1000, Time: ago(h),
			Data: map[string]string{"param1": app, "param2": "16.0.1", "param4": mod, "param5": "1.2.3", "param7": code}}
	}
	evs := []winutil.Event{
		crash(10, "OUTLOOK.EXE", "badaddin.dll", "c0000005"),
		crash(30, "OUTLOOK.EXE", "badaddin.dll", "0xc0000005"),
		crash(50, "Teams.exe", "ntdll.dll", "c0000374"),
		crash(60, "Teams.exe", "ntdll.dll", "c0000374"),
		crash(70, "Teams.exe", "ntdll.dll", "c0000374"),
		{Channel: "Application", Provider: "Windows Error Reporting", ID: 1001, Time: ago(10), Data: map[string]string{"param1": "123456789", "param3": "APPCRASH", "param6": "OUTLOOK.EXE"}},
		{Channel: "Application", Provider: "Application Hang", ID: 1002, Time: ago(5), Data: map[string]string{"param1": "EXCEL.EXE", "param2": "16.0"}},
		{Channel: "Application", Provider: "Application Hang", ID: 1002, Time: ago(6), Data: map[string]string{"param1": "EXCEL.EXE", "param2": "16.0"}},
		{Channel: "Application", Provider: "Application Hang", ID: 1002, Time: ago(7), Data: map[string]string{"param1": "EXCEL.EXE", "param2": "16.0"}},
		{Channel: "Application", Provider: "Outlook", ID: 45, Time: ago(3), Data: map[string]string{"param1": "Outlook a chargé le(s) complément(s) suivant(s) :\n\nNom : Lent Add-in\nDescription : x\nID de programme : Lent.Connect\nGUID : -\nComportement de chargement : 3\nHKLM : 0\nEmplacement : C:\\x.dll\nTemps de chargement (ms) : 4200"}},
		{Channel: "System", Provider: "Display", ID: 4101, Time: ago(20)},
		{Channel: "System", Provider: "Display", ID: 4101, Time: ago(40)},
		{Channel: "Microsoft-Windows-WindowsUpdateClient/Operational", ID: 19, Time: ago(80), Data: map[string]string{"updateTitle": "2026-11 Mise à jour cumulative (KB5099999)"}},
		{Channel: "System", Provider: "Microsoft-Windows-UserPnp", ID: 20001, Time: ago(45), Data: map[string]string{"DriverDescription": "Intel(R) UHD Graphics"}},
		{Channel: "Microsoft-Windows-WindowsUpdateClient/Operational", ID: 19, Time: ago(24 * 20), Data: map[string]string{"updateTitle": "Ancienne KB"}},
	}
	reg := winutil.NewMemRegistry()
	_ = reg.Set(winutil.HKLM, displayClass+`\0000`, winutil.SZ("DriverDesc", "Intel(R) UHD Graphics"))
	_ = reg.Set(winutil.HKLM, displayClass+`\0000`, winutil.SZ("DriverVersion", "27.20.100.8935"))
	_ = reg.Set(winutil.HKLM, displayClass+`\0000`, winutil.SZ("DriverDate", "10-5-2020"))
	_ = reg.Set(winutil.HKLM, displayClass+`\0000`, winutil.SZ("ProviderName", "Intel Corporation"))
	_ = reg.Set(winutil.HKLM, displayClass+`\0001`, winutil.SZ("DriverDesc", "Microsoft Basic Display Adapter"))
	_ = reg.Set(winutil.HKLM, displayClass+`\0001`, winutil.SZ("DriverDate", "6-21-2006"))
	_ = reg.Set(winutil.HKLM, displayClass+`\0001`, winutil.SZ("ProviderName", "Microsoft"))
	_ = reg.Set(winutil.HKLM, displayClass+`\Properties`, winutil.SZ("x", "y"))
	_ = reg.Set(winutil.HKCU, `SOFTWARE\Microsoft\Office\16.0\Outlook\Resiliency\DisabledItems`, winutil.Value{Name: "A1B2", Type: winutil.RegBinary, Bin: []byte{1}})
	wer := t.TempDir()
	for _, d := range []string{"AppCrash_OUTLOOK_1", "AppCrash_Teams_2", "vide"} {
		_ = os.MkdirAll(filepath.Join(wer, d), 0o755)
	}
	_ = os.WriteFile(filepath.Join(wer, "AppCrash_OUTLOOK_1", "Report.wer"), []byte{0xff, 0xfe}, 0o644)
	_ = os.WriteFile(filepath.Join(wer, "AppCrash_Teams_2", "Report.wer"), []byte{0xff, 0xfe}, 0o644)
	return &Env{Ctx: context.Background(), Events: &winutil.FakeEvents{Events: evs}, Reg: reg, Now: now, Days: 30, WERDirs: []string{wer, filepath.Join(wer, "absent")}}
}

func TestCollectApps(t *testing.T) {
	env := appsEnv(t)
	a := CollectApps(env)
	if len(a.Plantages) != 2 || a.Plantages[0].Appli != "Teams.exe" || a.Plantages[0].Occurrences != 3 || a.Plantages[0].ModuleTiers || a.Plantages[0].CodeTexte != "tas corrompu" {
		t.Fatalf("%+v", a.Plantages)
	}
	o := a.Plantages[1]
	if o.Occurrences != 2 || !o.ModuleTiers || o.Code != "c0000005" || o.Compartiment != "123456789" {
		t.Fatalf("%+v", o)
	}
	if len(a.Blocages) != 1 || a.Blocages[0].Occurrences != 3 || a.RapportsWER != 2 || a.Desactives != 1 {
		t.Fatalf("%+v", a)
	}
	if len(a.Complements) != 1 || a.Complements[0].Nom != "Lent Add-in" || a.Complements[0].MaxMs != 4200 {
		t.Fatalf("%+v", a.Complements)
	}
	if len(a.GPU) != 2 || a.GPU[0].AgeJours < 2000 || a.TDR != 2 {
		t.Fatalf("%+v", a.GPU)
	}
	if len(a.Changements) != 3 {
		t.Fatalf("changements %+v", a.Changements)
	}
	// Teams (premier plantage il y a 70 h) : KB installée 10 h avant → corrélée ; TDR (40 h) : pilote Intel 5 h avant.
	if len(a.Correlation) != 2 || !strings.Contains(a.Correlation[0].Changements, "KB5099999") || !strings.Contains(a.Correlation[1].Changements, "Intel") {
		t.Fatalf("%+v", a.Correlation)
	}
}

func TestAppsRules(t *testing.T) {
	env := appsEnv(t)
	d := &Diagnosis{Applis: CollectApps(env)}
	facts, err := Facts(d)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for _, c := range rules.Evaluate(rules.Builtin(), facts) {
		ids[c.ID] = c.Title.NL
		if strings.Contains(c.Title.FR+c.Title.NL+c.Title.EN, "{") || c.Title.NL == "" || c.Hint.NL == "" {
			t.Errorf("%s : %+v", c.ID, c.Title)
		}
	}
	for _, want := range []string{"apps.crash.module:OUTLOOK.EXE / badaddin.dll", "apps.crash.recurrent:Teams.exe / ntdll.dll", "apps.hang.recurrent:EXCEL.EXE",
		"office.addin.slow:Lent Add-in", "office.addin.disabled", "gpu.tdr", "gpu.driver.old:Intel(R) UHD Graphics", "update.correlation:GPU (TDR)"} {
		if _, ok := ids[want]; !ok {
			t.Errorf("conclusion %s absente : %v", want, ids)
		}
	}
	if _, ok := ids["gpu.driver.old:Microsoft Basic Display Adapter"]; ok {
		t.Error("adaptateur de base Microsoft signalé")
	}
}

func TestDiagnoseApps(t *testing.T) {
	d := DiagnoseApps(appsEnv(t), rules.Builtin())
	if len(d.Conclusions) < 6 || d.PeriodeJours != 30 {
		t.Fatalf("%+v", d.Conclusions)
	}
	for _, c := range d.Conclusions {
		if strings.HasPrefix(c.ID, "boot.") || strings.HasPrefix(c.ID, "bsod.") {
			t.Error(c.ID)
		}
	}
}
