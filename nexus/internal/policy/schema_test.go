package policy

import "testing"

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		policy  Policy
		wantErr bool
	}{
		{
			name: "valid policy",
			policy: Policy{
				MaxCPUCores:    2,
				MaxMemoryMB:    512,
				MaxExecTimeS:   30,
				FilesystemRoot: "/workspace",
			},
			wantErr: false,
		},
		{
			name:    "zero cpu cores rejected",
			policy:  Policy{MaxCPUCores: 0, MaxMemoryMB: 512, MaxExecTimeS: 30, FilesystemRoot: "/workspace"},
			wantErr: true,
		},
		{
			name:    "memory exceeding hard ceiling rejected",
			policy:  Policy{MaxCPUCores: 2, MaxMemoryMB: 9999, MaxExecTimeS: 30, FilesystemRoot: "/workspace"},
			wantErr: true,
		},
		{
			name:    "exec time exceeding hard ceiling rejected",
			policy:  Policy{MaxCPUCores: 2, MaxMemoryMB: 512, MaxExecTimeS: 999, FilesystemRoot: "/workspace"},
			wantErr: true,
		},
		{
			name:    "empty filesystem root rejected",
			policy:  Policy{MaxCPUCores: 2, MaxMemoryMB: 512, MaxExecTimeS: 30, FilesystemRoot: ""},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.policy.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateCommand(t *testing.T) {
	p := Policy{
		AllowCommands: []string{"python", "pip"},
		DenyCommands:  []string{"curl", "wget"},
	}

	tests := []struct {
		name    string
		command []string
		wantErr bool
	}{
		{"allowed command passes", []string{"python", "-c", "print(1)"}, false},
		{"denied command rejected", []string{"curl", "http://evil.com"}, true},
		{"unlisted command rejected (default deny)", []string{"bash"}, true},
		{"empty command rejected", []string{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCommand(p, tt.command)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateCommand() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}