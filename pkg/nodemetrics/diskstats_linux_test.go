/* Copyright (c) 2018 Rio Advancement Inc */

package nodemetrics

import (
	"os"
	"testing"
)

func TestDiskStats(t *testing.T) {
	file, err := os.Open("fixtures/proc/diskstats")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	diskStats, err := parseDiskStats(file)
	if err != nil {
		t.Fatal(err)
	}

	if want, got := "25353629", diskStats["sda4"][0]; want != got {
		t.Errorf("want diskstats sda4 %s, got %s", want, got)
	}

	if want, got := "68", diskStats["mmcblk0p2"][10]; want != got {
		t.Errorf("want diskstats mmcblk0p2 %s, got %s", want, got)
	}

	if want, got := "513713216512", diskStats["sda"][11]; want != got {
		t.Errorf("want diskstats sda read bytes %s, got %s", want, got)
	}

	if want, got := "258916880384", diskStats["sda"][12]; want != got {
		t.Errorf("want diskstats sda write bytes %s, got %s", want, got)
	}
}
