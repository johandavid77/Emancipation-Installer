package steps

import (
	"testing"

	"github.com/johandavid77/Emancipation-Installer/internal/config"
)

func TestManualLayoutGPTUEFI(t *testing.T) {
	swap := 0
	c := &config.Config{
		Disk: config.Disk{Device: "/dev/sda", Mode: "manual", Table: "gpt", Partitions: []config.Partition{
			{SizeMiB: 512, Filesystem: "fat32", Mount: "/boot/efi", Label: "EFI"},
			{SizeMiB: 2048, Filesystem: "swap"},
			{SizeMiB: 0, Filesystem: "btrfs", Mount: "/", Label: "root"},
		}, SwapMiB: &swap},
	}
	parts, err := ManualLayout(c, "uefi")
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 3 {
		t.Fatalf("parts=%d", len(parts))
	}
	if parts[0].Mount != "/boot/efi" || parts[0].FS != "fat32" {
		t.Fatalf("esp: %+v", parts[0])
	}
	if parts[2].Mount != "/" || parts[2].FS != "btrfs" {
		t.Fatalf("root: %+v", parts[2])
	}
}

func TestManualLayoutMBRBios(t *testing.T) {
	c := &config.Config{Disk: config.Disk{Device: "/dev/vda", Mode: "manual", Table: "mbr", Partitions: []config.Partition{
		{SizeMiB: 0, Filesystem: "ext4", Mount: "/", Label: "root"},
	}}}
	parts, err := ManualLayout(c, "bios")
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 1 || parts[0].Dev != "/dev/vda1" {
		t.Fatalf("%+v", parts)
	}
}
