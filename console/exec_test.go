package main

import "testing"

func TestPrepareScript(t *testing.T) {
	cases := []struct {
		in      string
		wantErr bool
	}{
		{"#!/bin/bash\necho ok\n", false},
		{"#!/bin/bash\r\necho ok\r\n", false},
		{"echo no shebang\n", true},
		{"", true},
		{"#!/bin/bash\nrm -rf /\n", true},
		{"#!/bin/bash\nrm -rf / --no-preserve-root\n", true},
		{"#!/bin/bash\nrm -rf $HOME/quip-node\n", false},
		{"#!/bin/bash\nsudo rm -rf /var/lib/docker\n", false},
		{"#!/bin/bash\nmkfs.ext4 /dev/sda1\n", true},
		{"#!/bin/bash\ndd if=/dev/zero of=/dev/sda bs=1M\n", true},
		{"#!/bin/bash\n:(){ :|:& };:\n", true},
	}
	for _, c := range cases {
		out, err := prepareScript([]byte(c.in))
		if (err != nil) != c.wantErr {
			t.Errorf("%q: err=%v, wantErr=%v", c.in, err, c.wantErr)
		}
		if err == nil {
			for _, b := range out {
				if b == '\r' {
					t.Errorf("%q: CR left in output", c.in)
				}
			}
		}
	}
}

func TestNeed(t *testing.T) {
	for in, want := range map[string]float64{"16 CPU": 16, "32 GB RAM": 32, "500 GB+ Storage": 500, "1 TB NVMe": 1000} {
		if got, _ := need(in); got != want {
			t.Errorf("need(%q)=%v want %v", in, got, want)
		}
	}
}
