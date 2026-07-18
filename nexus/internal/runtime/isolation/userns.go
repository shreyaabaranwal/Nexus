package isolation

import (
	"context"
	"encoding/json"
	"fmt"

	dockerclient "github.com/docker/docker/client"
)

type DaemonConfig struct {
	UserNSRemap string `json:"userns-remap"`
}

func GenerateDaemonConfig() ([]byte, error) {
	cfg := DaemonConfig{UserNSRemap: "default"}
	return json.MarshalIndent(cfg, "", "  ")
}

func VerifyUserNSRemapActive(ctx context.Context, cli *dockerclient.Client) error {
	info, err := cli.Info(ctx)
	if err != nil {
		return fmt.Errorf("could not query docker daemon info: %w", err)
	}

	for _, opt := range info.SecurityOptions {
		if opt == "name=userns" {
			return nil
		}
	}
	return fmt.Errorf("userns-remap is NOT active on this docker daemon — " +
		"refusing to start runtime-worker; root in a container is root on this host")
}