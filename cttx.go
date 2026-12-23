package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/faustobranco/cttx/utils"

	"github.com/manifoldco/promptui"
	"github.com/pterm/pterm"
	"golang.org/x/term"
)

var version = "1.1.0"

func main() {
	home, _ := os.UserHomeDir()
	defaultConfig := filepath.Join(home, ".kube", "config")
	outputDir := filepath.Join(home, ".kube", "cttx")

	connectFlag := flag.String("connect", "", "Name of the context to select directly")
	configFlag := flag.String("config", defaultConfig, "Path to the kubeconfig file")
	listFlag := flag.Bool("list", false, "List contexts in the kubeconfig file")
	initFlag := flag.Bool("init", false, "Print the shell function to add to ~/.zshrc")
	helpFlag := flag.Bool("help", false, "Show help for cttx")
	versionFlag := flag.Bool("version", false, "Show version")

	flag.Usage = func() {
		fmt.Printf("cttx - Kubernetes Context Manager\n\nUsage: cttx [flags]\n\nFlags:\n")
		fmt.Printf("  --connect string  Direct selection by context name\n")
		fmt.Printf("  --config string   Path to kubeconfig (default: %s)\n", defaultConfig)
		fmt.Printf("  --list            List all contexts\n")
		fmt.Printf("  --init            Print shell function (add: eval \"$(command cttx --init)\" to ~/.zshrc)\n")
		fmt.Printf("  --help            Show this help\n")
		fmt.Printf("  --version         Show current version\n")
	}

	utils.ValidateStrictFlags()
	flag.Parse()

	// stdout é reservado para o "export KUBECONFIG=..." consumido pelo eval.
	pterm.SetDefaultOutput(os.Stderr)

	if *helpFlag {
		flag.Usage()
		return
	}
	if *versionFlag {
		fmt.Println("cttx version", version)
		return
	}
	if *initFlag {
		fmt.Print(utils.ShellInit())
		return
	}

	cfg, err := utils.LoadKubeConfig(*configFlag)
	if err != nil {
		pterm.Error.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if os.Getenv("CTTX_COMPLETION_MODE") == "true" {
		for _, c := range cfg.Contexts {
			fmt.Println(c.Name)
		}
		return
	}

	rows := cfg.Rows(activeContext(cfg))
	widths := utils.ColumnWidths(rows)

	if *listFlag {
		for _, r := range rows {
			fmt.Printf("%s %s | %s | %s | %s\n", r.Col(r.Current, 1), r.Col(r.Name, widths.Name), r.Col(r.Cluster, widths.Cluster), r.Col(r.User, widths.User), r.Namespace)
		}
		return
	}

	selected := *connectFlag
	if selected == "" {
		selected, err = selectContext(rows, widths)
		if err != nil {
			if err != promptui.ErrInterrupt && err != promptui.ErrEOF {
				pterm.Error.Printf("Selection failed: %v\n", err)
			}
			os.Exit(1)
		}
	}

	if _, ok := cfg.FindContext(selected); !ok {
		pterm.Error.Printf("Error: context '%s' not found\n", selected)
		os.Exit(1)
	}

	configPath, err := filepath.Abs(*configFlag)
	if err != nil {
		pterm.Error.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	pointer, err := utils.WritePointer(outputDir, selected)
	if err != nil {
		pterm.Error.Printf("Error writing kubeconfig: %v\n", err)
		os.Exit(1)
	}

	pterm.Success.Printf("Context: %s\n", selected)

	path := pointer + string(os.PathListSeparator) + configPath

	// stdout no terminal = rodou sem o wrapper; o export não chegaria ao shell.
	if term.IsTerminal(int(os.Stdout.Fd())) {
		pterm.Warning.Println("Shell integration not loaded: KUBECONFIG was NOT changed in this shell.")
		pterm.Info.Println("Add to ~/.zshrc and reload:  eval \"$(command cttx --init)\"")
		pterm.Info.Printf("Or run now:  export KUBECONFIG=%s\n", utils.ShellQuote(path))
		return
	}
	fmt.Printf("export KUBECONFIG=%s\n", utils.ShellQuote(path))
}

func selectContext(rows []utils.Struct_Row, w utils.Struct_Widths) (string, error) {
	line := func(color string) string {
		return fmt.Sprintf("{{ .Col .Current 1 | %[1]s }} {{ .Col .Name %[2]d | %[1]s }} | {{ .Col .Cluster %[3]d | %[1]s }} | {{ .Col .User %[4]d | %[1]s }} | {{ .Col .Namespace %[5]d | %[1]s }}",
			color, w.Name, w.Cluster, w.User, w.Namespace)
	}
	templates := &promptui.SelectTemplates{
		Label:    "{{ . }}",
		Active:   "-> " + line("cyan"),
		Inactive: "   " + line("white"),
		Selected: `{{ "✔" | green }} Context: {{ .Name | cyan }}`,
	}

	prompt := promptui.Select{
		Label: "Select Context", Items: rows, Templates: templates, Size: 20,
		Stdout: os.Stderr,
		Searcher: func(input string, index int) bool {
			r := rows[index]
			return strings.Contains(strings.ToLower(r.Name+" "+r.Cluster+" "+r.Namespace), strings.ToLower(input))
		},
	}

	fmt.Fprint(os.Stderr, "\033[H\033[2J")
	i, _, err := prompt.Run()
	if err != nil {
		return "", err
	}
	return rows[i].Name, nil
}

// activeContext retorna o contexto em uso no shell atual (KUBECONFIG ou current-context do config).
func activeContext(cfg *utils.Struct_KubeConfig) string {
	if current := utils.CurrentContextFromList(os.Getenv("KUBECONFIG")); current != "" {
		return current
	}
	return cfg.CurrentContext
}
