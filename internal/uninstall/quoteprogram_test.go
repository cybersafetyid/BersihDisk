package uninstall

import "testing"

func TestQuoteProgram(t *testing.T) {
	for in, want := range map[string]string{
		`C:\Program Files\A B\unins.exe /S`: `"C:\Program Files\A B\unins.exe" /S`,
		`C:\Program Files\A\uninstall.EXE`:  `"C:\Program Files\A\uninstall.EXE"`,
		`"C:\Program Files\A\unins.exe" /S`: `"C:\Program Files\A\unins.exe" /S`,
		`C:\Tools\unins.exe /D=C:\My Files`: `C:\Tools\unins.exe /D=C:\My Files`,
		`MsiExec.exe /X{1234}`:              `MsiExec.exe /X{1234}`,
	} {
		if got := quoteProgram(in); got != want {
			t.Errorf("quoteProgram(%s) = %s, want %s", in, got, want)
		}
	}
}
