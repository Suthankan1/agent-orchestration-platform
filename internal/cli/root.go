package cli

import "github.com/spf13/cobra"

func NewRootCommand() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "aop",
		Short: "Orchestrate AI coding agents and repository workflows",
		Long: `A local-first, agent-neutral platform for coordinating
AI coding agents and software delivery workflows.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	rootCmd.AddCommand(newVersionCommand())

	return rootCmd
}

func Execute() error {
	return NewRootCommand().Execute()
}
