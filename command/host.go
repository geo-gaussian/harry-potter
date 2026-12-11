package command

import (
	"fmt"
	"os"

	"github.com/geo-gaussian/harry-potter/internal/config"
	"github.com/geo-gaussian/harry-potter/internal/host"
	"github.com/geo-gaussian/harry-potter/internal/network"
	"github.com/geo-gaussian/harry-potter/internal/runner"
	"github.com/geo-gaussian/harry-potter/internal/zfs"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// DefaultPFAnchor is the anchor host-setup verifies in the active ruleset.
const DefaultPFAnchor = "harry-potter"

// hostSetupFactory is a seam so the command tests never touch the host.
var hostSetupFactory = func() (host.SetupService, host.SetupOptions, error) {
	cfg, err := config.Load(viper.GetViper())
	if err != nil {
		return nil, host.SetupOptions{}, err
	}

	hostRunner := runner.New()
	service := host.NewSetup(
		host.NewProber(hostRunner),
		zfs.New(hostRunner),
		network.NewLoopback(hostRunner),
		network.NewPF(hostRunner),
		runningAsRoot,
	)
	return service, host.SetupOptions{
		DatasetRoot:    cfg.ZFS.Dataset,
		Loopback:       cfg.Network.LoopbackInterface,
		Subnet:         cfg.Network.LoopbackSubnet,
		DataDir:        cfg.DataDir,
		Anchor:         DefaultPFAnchor,
		DevfsRulesPath: host.DevfsRulesPath,
	}, nil
}

// runningAsRoot is the privilege check the setup service receives.
func runningAsRoot() bool {
	return os.Geteuid() == 0
}

var hostSetupCommand = &cobra.Command{
	Use:   "host-setup",
	Short: "Prepare the host: datasets, loopback, pf anchor and version check",
	Long: `Validate the host and create only what is missing.

The command checks the FreeBSD release, the dataset hierarchy, the data
directory, the pf anchor and the devfs ruleset, then creates the datasets, the
loopback address and its rc.conf.d block when they are absent. It never edits
/etc/pf.conf or /etc/devfs.rules; a missing entry is reported with the exact
lines to add.`,
	Args: cobra.NoArgs,
	RunE: runHostSetup,
}

func runHostSetup(invoked *cobra.Command, _ []string) error {
	dryRun, _ := invoked.Flags().GetBool("dry-run")
	force, _ := invoked.Flags().GetBool("force")

	service, options, err := hostSetupFactory()
	if err != nil {
		return err
	}
	options.DryRun = dryRun
	options.Force = force

	report, err := service.Setup(invoked.Context(), options)
	if err != nil {
		return err
	}

	output := invoked.OutOrStdout()
	for _, check := range report.Checks {
		fmt.Fprintf(output, "check: %s\n", check)
	}
	for _, warning := range report.Warnings {
		fmt.Fprintf(output, "warning: %s\n", warning)
	}
	for _, change := range report.Changes {
		if dryRun {
			fmt.Fprintf(output, "would change: %s\n", change)
		} else {
			fmt.Fprintf(output, "change: %s\n", change)
		}
	}
	return nil
}

func init() {
	hostSetupCommand.Flags().Bool("dry-run", false, "Report every intended change without applying it")
	hostSetupCommand.Flags().Bool("force", false, "Use a dataset root shared with a pool root or unrelated datasets")
	rootCommand.AddCommand(hostSetupCommand)
}
