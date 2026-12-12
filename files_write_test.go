package mxj

import (
	"errors"
	"os"
	"syscall"
	"testing"
)

func TestMapsFileWritersReturnWriteErrors(t *testing.T) {
	const full = "/dev/full"
	info, err := os.Stat(full)
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		t.Skip("no /dev/full character device")
	}
	// Probe the fixture before opening it through the file-writing helpers.
	f, err := os.OpenFile(full, os.O_WRONLY, 0)
	if err != nil {
		t.Skipf("cannot open %s: %v", full, err)
	}
	_, err = f.WriteString("probe")
	f.Close()
	if !errors.Is(err, syscall.ENOSPC) {
		t.Skipf("%s does not return ENOSPC: %v", full, err)
	}

	maps := Maps{{"item": "value"}}
	for _, tc := range []struct {
		name  string
		write func() error
	}{
		{"JSON", func() error { return maps.JsonFile(full) }},
		{"indented JSON", func() error { return maps.JsonFileIndent(full, "", "  ") }},
		{"XML", func() error { return maps.XmlFile(full) }},
		{"indented XML", func() error { return maps.XmlFileIndent(full, "", "  ") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.write(); !errors.Is(err, syscall.ENOSPC) {
				t.Errorf("write error = %v, want ENOSPC", err)
			}
		})
	}
}
