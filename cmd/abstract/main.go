package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/zachaller/abstract/pkg/engine"
	"github.com/zachaller/abstract/pkg/loader"
	"github.com/zachaller/abstract/pkg/output"
	"github.com/zachaller/abstract/pkg/validate"
)

func main() {
	if err := rootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "abstract",
		Short: "YAML-native Kubernetes templating",
		Long: `Abstract renders Kubernetes resource files that contain $param references
and $if/$loop/$when directives into clean Kubernetes manifests.

Parameters are defined in a kind: AbstractParams YAML file; all other
.yaml files in the directory are rendered resource templates.`,
	}
	root.AddCommand(renderCmd(), validateCmd())
	return root
}

// renderCmd implements: abstract render [dir | -p params.yaml file...] [--set k=v] [-o dir]
func renderCmd() *cobra.Command {
	var (
		paramsFile string
		outputDir  string
		sets       []string
	)

	cmd := &cobra.Command{
		Use:   "render [dir | file ...]",
		Short: "Render resource templates to Kubernetes manifests",
		Example: `  # Render all files in a directory (auto-discovers params.yaml)
  abstract render ./my-app/

  # Explicit params + resource files
  abstract render -p params.yaml deployment.yaml service.yaml

  # Override a param at render time
  abstract render ./my-app/ --set replicas=5 --set tag=2.0

  # Write output to a directory instead of stdout
  abstract render ./my-app/ -o ./rendered/`,
		RunE: func(cmd *cobra.Command, args []string) error {
			pf, resourceFiles, err := resolveInputs(paramsFile, args)
			if err != nil {
				return err
			}

			overrides, err := engine.ParseOverrides(sets)
			if err != nil {
				return err
			}

			nodes, err := engine.Render(pf, resourceFiles, overrides)
			if err != nil {
				return err
			}

			if outputDir != "" {
				return output.WriteToDir(nodes, outputDir)
			}
			return output.WriteToStdout(nodes)
		},
	}

	cmd.Flags().StringVarP(&paramsFile, "params", "p", "", "Path to kind: AbstractParams file")
	cmd.Flags().StringVarP(&outputDir, "output", "o", "", "Write output to directory instead of stdout")
	cmd.Flags().StringArrayVar(&sets, "set", nil, "Override a param: --set key=value (repeatable)")
	return cmd
}

// validateCmd implements: abstract validate [dir | -p params.yaml file...]
func validateCmd() *cobra.Command {
	var (
		paramsFile string
		sets       []string
	)

	cmd := &cobra.Command{
		Use:   "validate [dir | file ...]",
		Short: "Validate that all required params are provided",
		RunE: func(cmd *cobra.Command, args []string) error {
			pf, _, err := resolveInputs(paramsFile, args)
			if err != nil {
				return err
			}

			ap, err := loader.LoadAbstractParams(pf)
			if err != nil {
				return err
			}

			overrides, err := engine.ParseOverrides(sets)
			if err != nil {
				return err
			}

			if _, err := validate.Validate(ap, overrides); err != nil {
				return err
			}

			fmt.Println("valid")
			return nil
		},
	}

	cmd.Flags().StringVarP(&paramsFile, "params", "p", "", "Path to kind: AbstractParams file")
	cmd.Flags().StringArrayVar(&sets, "set", nil, "Override a param: --set key=value (repeatable)")
	return cmd
}

// resolveInputs figures out the params file and resource files from flags + args.
//
//   - If paramsFile is set: resource files = args.
//   - If a single directory is given as arg: use DiscoverFiles.
//   - Otherwise: error.
func resolveInputs(paramsFile string, args []string) (string, []string, error) {
	if paramsFile != "" {
		// Explicit -p flag: remaining args are resource files.
		if len(args) == 0 {
			return "", nil, fmt.Errorf("no resource files specified (use positional args or a directory)")
		}
		return paramsFile, args, nil
	}

	if len(args) == 1 {
		info, err := os.Stat(args[0])
		if err != nil {
			return "", nil, fmt.Errorf("cannot stat %q: %w", args[0], err)
		}
		if info.IsDir() {
			pf, resourceFiles, err := loader.DiscoverFiles(args[0])
			if err != nil {
				return "", nil, err
			}
			return pf, resourceFiles, nil
		}
	}

	return "", nil, fmt.Errorf("specify a directory or use -p <params.yaml> <file1.yaml> [file2.yaml ...]")
}
