package extension

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
)

type tmplData struct {
	Name      string
	TypeName  string
	Category  string
	Author    string
	ModPath   string
	HasUI     bool
	Framework string
}

func initCmd() *cobra.Command {
	var (
		category  string
		hasUI     bool
		framework string
		dir       string
	)

	cmd := &cobra.Command{
		Use:   "init [name]",
		Short: "Scaffold a new Tabibu extension",
		Long: `Scaffold a new extension directory: manifest.toml, a Go main package
implementing the SDK's Extension interface, and (with --ui) a UI
skeleton. Purely local — no server call.

Interactive by default: if name is omitted, or none of --category/--ui/
--framework were explicitly set, prompts for the missing pieces instead
of guessing. Pass name and flags together to skip the prompts entirely
(e.g. for scripting).`,
		Example: `  tabibu extension init                       # interactive prompts
  tabibu extension init billing-adapter --category billing
  tabibu extension init patient-portal --ui --framework react`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := ""
			if len(args) > 0 {
				name = args[0]
			}

			flagsProvided := cmd.Flags().Changed("category") || cmd.Flags().Changed("ui") || cmd.Flags().Changed("framework")

			if !flagsProvided || name == "" {
				if err := runPrompts(cmd, &name, &category, &hasUI, &framework); err != nil {
					return err
				}
			}

			if name == "" {
				return fmt.Errorf("extension name is required")
			}
			if category == "" {
				category = "other"
			}

			author := resolveAuthor()
			data := tmplData{
				Name:      name,
				TypeName:  toPascalCase(name),
				Category:  category,
				Author:    author,
				ModPath:   fmt.Sprintf("github.com/%s/%s", sanitize(author), name),
				HasUI:     hasUI,
				Framework: framework,
			}

			outDir := filepath.Join(dir, name)
			return scaffold(cmd, data, outDir)
		},
	}

	cmd.Flags().StringVar(&category, "category", "", "Extension category (payment, document, lab, imaging, etc.)")
	cmd.Flags().BoolVar(&hasUI, "ui", false, "Include a user-facing UI")
	cmd.Flags().StringVar(&framework, "framework", "react", "UI framework: react, vue, svelte")
	cmd.Flags().StringVar(&dir, "dir", ".", "Parent directory where the extension folder will be created")

	return cmd
}

func runPrompts(cmd *cobra.Command, name, category *string, hasUI *bool, framework *string) error {
	categories := []huh.Option[string]{
		huh.NewOption("Payment", "payment"),
		huh.NewOption("Document", "document"),
		huh.NewOption("Notification", "notification"),
		huh.NewOption("Lab", "lab"),
		huh.NewOption("Imaging", "imaging"),
		huh.NewOption("Biometric", "biometric"),
		huh.NewOption("Insurance", "insurance"),
		huh.NewOption("Reporting", "reporting"),
		huh.NewOption("Other", "other"),
	}

	fields := []huh.Field{}

	if *name == "" {
		fields = append(fields, huh.NewInput().
			Title("Extension name").
			Description("Kebab-case identifier (e.g. mpesa-payments)").
			Value(name))
	}

	if !cmd.Flags().Changed("category") {
		fields = append(fields, huh.NewSelect[string]().
			Title("Category").
			Options(categories...).
			Value(category))
	}

	if !cmd.Flags().Changed("ui") {
		fields = append(fields, huh.NewConfirm().
			Title("Include a user-facing UI?").
			Value(hasUI))
	}

	form := huh.NewForm(huh.NewGroup(fields...))
	if err := form.Run(); err != nil {
		return err
	}

	if *hasUI && !cmd.Flags().Changed("framework") {
		fwForm := huh.NewForm(huh.NewGroup(
			huh.NewSelect[string]().
				Title("UI framework").
				Options(
					huh.NewOption("React", "react"),
					huh.NewOption("Vue", "vue"),
					huh.NewOption("Svelte", "svelte"),
				).
				Value(framework),
		))
		if err := fwForm.Run(); err != nil {
			return err
		}
	}

	return nil
}

func scaffold(cmd *cobra.Command, data tmplData, outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("create directory %s: %w", outDir, err)
	}
	if err := os.MkdirAll(filepath.Join(outDir, "logs"), 0o755); err != nil {
		return fmt.Errorf("create logs directory: %w", err)
	}

	err := fs.WalkDir(FS, "templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// Skip UI subdirectories if no UI requested.
			if !data.HasUI && strings.HasPrefix(path, "templates/ui") {
				return fs.SkipDir
			}
			// Skip other framework directories.
			if data.HasUI && strings.HasPrefix(path, "templates/ui/") {
				parts := strings.SplitN(path, "/", 4)
				if len(parts) >= 3 && parts[2] != data.Framework {
					return fs.SkipDir
				}
			}
			return nil
		}

		rel, _ := filepath.Rel("templates", path)
		// Remap ui/<framework>/... → ui/...
		if data.HasUI && strings.HasPrefix(rel, "ui/"+data.Framework+"/") {
			rel = "ui/" + strings.TrimPrefix(rel, "ui/"+data.Framework+"/")
		}
		// Strip .tmpl suffix from output filename.
		outPath := filepath.Join(outDir, strings.TrimSuffix(rel, ".tmpl"))

		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			return err
		}

		raw, err := FS.ReadFile(path)
		if err != nil {
			return err
		}

		tmpl, err := template.New(d.Name()).Parse(string(raw))
		if err != nil {
			return fmt.Errorf("parse template %s: %w", path, err)
		}

		f, err := os.Create(outPath)
		if err != nil {
			return fmt.Errorf("create %s: %w", outPath, err)
		}
		defer f.Close()

		if err := tmpl.Execute(f, data); err != nil {
			return fmt.Errorf("render %s: %w", path, err)
		}

		fmt.Fprintf(cmd.OutOrStdout(), "  created %s\n", strings.TrimPrefix(outPath, outDir+"/"))
		return nil
	})
	if err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "\nDone! New extension created in %s\n", outDir)
	fmt.Fprintf(cmd.OutOrStdout(), "Next: cd %s && go mod tidy\n", outDir)
	return nil
}

func resolveAuthor() string {
	if out, err := exec.Command("git", "config", "user.name").Output(); err == nil {
		if name := strings.TrimSpace(string(out)); name != "" {
			return sanitize(name)
		}
	}
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	return "author"
}

func toPascalCase(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '-' || r == '_' || r == ' '
	})
	var b strings.Builder
	for _, p := range parts {
		if len(p) > 0 {
			b.WriteString(strings.ToUpper(p[:1]) + p[1:])
		}
	}
	return b.String()
}

func sanitize(s string) string {
	return strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, strings.ToLower(s))
}
