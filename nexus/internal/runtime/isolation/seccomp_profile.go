package isolation

import "encoding/json"

type Profile struct {
	SeccompJSON     []byte
	NoNewPrivileges bool
	ReadOnlyRootFS  bool
	CapDrop         []string
	NetworkMode     string
}

type seccompProfile struct {
	DefaultAction string        `json:"defaultAction"`
	Syscalls      []syscallRule `json:"syscalls"`
}

type syscallRule struct {
	Names  []string `json:"names"`
	Action string   `json:"action"`
}

var deniedSyscalls = []string{
	"ptrace",
	"mount", "umount2",
	"unshare",
	"keyctl",
	"add_key",
	"request_key",
	"init_module", "delete_module", "finit_module",
	"kexec_load", "kexec_file_load",
	"pivot_root",
	"process_vm_readv", "process_vm_writev",
	"personality",
}

func DefaultProfile() Profile {
	sp := seccompProfile{
		DefaultAction: "SCMP_ACT_ALLOW",
		Syscalls: []syscallRule{
			{Names: deniedSyscalls, Action: "SCMP_ACT_ERRNO"},
		},
	}
	raw, _ := json.Marshal(sp)

	return Profile{
		SeccompJSON:     raw,
		NoNewPrivileges: true,
		ReadOnlyRootFS:  true,
		CapDrop:         []string{"ALL"},
		NetworkMode:     "none",
	}
}