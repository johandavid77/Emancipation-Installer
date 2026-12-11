package steps

import "testing"

func TestParseLabel(t *testing.T) {
	out := `/dev/sr0: LABEL="EMANCIPATION_LIVE" TYPE="iso9660"
/dev/sda1: LABEL="boot" UUID="A11B-642D" TYPE="vfat"
/dev/sda2: LABEL="EMANCIPATION_LIVE_BACKUP" TYPE="ext4"
`
	if got := parseLabel(out, "EMANCIPATION_LIVE"); got != "/dev/sr0" {
		t.Errorf("parseLabel = %q, quiero /dev/sr0", got)
	}
	if got := parseLabel(out, "boot"); got != "/dev/sda1" {
		t.Errorf("parseLabel(boot) = %q, quiero /dev/sda1", got)
	}
	if got := parseLabel(out, "no-existe"); got != "" {
		t.Errorf("parseLabel(no-existe) = %q, quiero vacío", got)
	}
	if got := parseLabel("", "EMANCIPATION_LIVE"); got != "" {
		t.Errorf("parseLabel vacío = %q, quiero vacío", got)
	}
}
