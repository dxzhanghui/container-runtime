package main

import "testing"

func Test_parseLegacyVersion(t *testing.T) {
	type args struct {
		cudaVersion string
	}
	tests := []struct {
		name  string
		args  args
		wantV string
	}{
		// TODO: Add test cases.
		{
			name:  "case1",
			args:  args{cudaVersion: "11.2.1.007"},
			wantV: "11.2",
		},
		{
			name:  "case1",
			args:  args{cudaVersion: "11.4.0.020"},
			wantV: "11.4",
		},
		{
			name:  "case1",
			args:  args{cudaVersion: "11.8.89-1"},
			wantV: "11.8",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotV, err := parseLegacyVersion(tt.args.cudaVersion)
			if err != nil {
				t.Errorf("failed parse, err: %s", err)
			}
			if gotV != tt.wantV {
				t.Errorf("parseLegacyVersion() got = %v, want %v", gotV, tt.wantV)
			}
		})
	}
}
