package pages

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

// The desktop lyrics background setting starts transparent and lets the user
// pick a preset or type any hex color.
func TestDesktopLyricBackgroundPicker(t *testing.T) {
	l10n.Set("en")
	defer l10n.Set("zh")
	live := settings.NewLive(settings.New(platform.NewPrefsFile(t.TempDir())))
	p := &Pages{}
	tt := ui.NewTester(func() { p.desktopLyricBackground(live) }, 640, 520)
	defer tt.Close()

	if err := tt.Click(l10n.SettingsDesktopLyricBackground()); err != nil {
		t.Fatalf("open picker: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find(l10n.DesktopLyricBackgroundHex()); !ok {
		t.Fatal("picker dialog did not open")
	}
	if err := tt.Click("#FFFFFF"); err != nil {
		t.Fatalf("white preset: %v", err)
	}
	if err := tt.Click(l10n.ActionConfirm()); err != nil {
		t.Fatalf("confirm white: %v", err)
	}
	if got := live.DesktopLyricBackground(); got != "#FFFFFF" {
		t.Errorf("background = %q, want #FFFFFF", got)
	}

	if err := tt.Click(l10n.SettingsDesktopLyricBackground()); err != nil {
		t.Fatalf("reopen picker: %v", err)
	}
	tt.Frame()
	if err := tt.Click(l10n.DesktopLyricBackgroundTransparent()); err != nil {
		t.Fatalf("transparent preset: %v", err)
	}
	if err := tt.Click(l10n.ActionConfirm()); err != nil {
		t.Fatalf("confirm transparent: %v", err)
	}
	if got := live.DesktopLyricBackground(); got != "" {
		t.Errorf("background = %q, want transparent", got)
	}

	if err := tt.Click(l10n.SettingsDesktopLyricBackground()); err != nil {
		t.Fatalf("reopen picker for custom color: %v", err)
	}
	tt.Frame()
	if err := tt.Click(l10n.DesktopLyricBackgroundHex()); err != nil {
		t.Fatalf("focus hex field: %v", err)
	}
	tt.Type("#12345680")
	if err := tt.Click(l10n.ActionConfirm()); err != nil {
		t.Fatalf("confirm custom color: %v", err)
	}
	if got := live.DesktopLyricBackground(); got != "#12345680" {
		t.Errorf("background = %q, want #12345680", got)
	}
}
