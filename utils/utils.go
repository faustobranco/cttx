package utils

import (
	"fmt"
	"os"
	"strings"
)

func formatColumn(text string, width int) string {
	runes := []rune(text)
	if len(runes) > width {
		return string(runes[:width-3]) + "..."
	}
	return fmt.Sprintf("%-*s", width, text)
}

const maxSecondaryWidth = 50

// ColumnWidths calcula a largura de cada coluna pelo maior valor; Name nunca é truncado.
func ColumnWidths(rows []Struct_Row) Struct_Widths {
	w := Struct_Widths{Name: 1, Cluster: 1, User: 1, Namespace: 1}
	for _, r := range rows {
		w.Name = max(w.Name, len([]rune(r.Name)))
		w.Cluster = max(w.Cluster, len([]rune(r.Cluster)))
		w.User = max(w.User, len([]rune(r.User)))
		w.Namespace = max(w.Namespace, len([]rune(r.Namespace)))
	}
	w.Cluster = min(w.Cluster, maxSecondaryWidth)
	w.User = min(w.User, maxSecondaryWidth)
	w.Namespace = min(w.Namespace, maxSecondaryWidth)
	return w
}

func ValidateStrictFlags() {
	for _, arg := range os.Args[1:] {
		if strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--") && len(arg) > 2 {
			fmt.Fprintf(os.Stderr, "Error: Use the prefix '--' for flag. '%s' (ex: --%s)\n", arg, strings.TrimPrefix(arg, "-"))
			os.Exit(1)
		}
	}
}

// ShellQuote envolve o valor em aspas simples, seguro para eval.
func ShellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// ShellInit retorna a função wrapper que aplica o export no shell atual.
func ShellInit() string {
	return `cttx() {
  local out
  out="$(command cttx "$@")" || return $?
  case "$out" in
    export\ KUBECONFIG=*) eval "$out" ;;
    *) [ -n "$out" ] && printf '%s\n' "$out" ;;
  esac
}
`
}
