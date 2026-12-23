package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"

	"gopkg.in/yaml.v3"
)

func readKubeConfig(path string) (*Struct_KubeConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Struct_KubeConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("invalid kubeconfig %s: %w", path, err)
	}
	return &cfg, nil
}

func LoadKubeConfig(path string) (*Struct_KubeConfig, error) {
	cfg, err := readKubeConfig(path)
	if err != nil {
		return nil, err
	}
	if len(cfg.Contexts) == 0 {
		return nil, fmt.Errorf("no contexts found in %s", path)
	}
	sort.Slice(cfg.Contexts, func(i, j int) bool {
		return cfg.Contexts[i].Name < cfg.Contexts[j].Name
	})
	return cfg, nil
}

// CurrentContextFromList retorna o current-context efetivo de uma lista KUBECONFIG
// (o primeiro arquivo que o define prevalece, como no client-go).
func CurrentContextFromList(list string) string {
	for _, path := range filepath.SplitList(list) {
		if cfg, err := readKubeConfig(path); err == nil && cfg.CurrentContext != "" {
			return cfg.CurrentContext
		}
	}
	return ""
}

// Rows retorna os contextos marcando o que está ativo no shell atual.
func (c *Struct_KubeConfig) Rows(active string) []Struct_Row {
	rows := make([]Struct_Row, 0, len(c.Contexts))
	for _, ctx := range c.Contexts {
		mark := ""
		if ctx.Name == active {
			mark = "*"
		}
		rows = append(rows, Struct_Row{
			Name:      ctx.Name,
			Cluster:   ctx.Context.Cluster,
			User:      ctx.Context.User,
			Namespace: ctx.Context.Namespace,
			Current:   mark,
		})
	}
	return rows
}

func (c *Struct_KubeConfig) FindContext(name string) (*Struct_NamedContext, bool) {
	for i := range c.Contexts {
		if c.Contexts[i].Name == name {
			return &c.Contexts[i], true
		}
	}
	return nil, false
}

var unsafeChars = regexp.MustCompile(`[^A-Za-z0-9._-]`)

// WritePointer grava em dir/<context>.yaml um kubeconfig contendo apenas o
// current-context, usado à frente do kubeconfig original na lista KUBECONFIG.
func WritePointer(dir, context string) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	data, err := yaml.Marshal(&Struct_KubeConfig{APIVersion: "v1", Kind: "Config", CurrentContext: context})
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, unsafeChars.ReplaceAllString(context, "_")+".yaml")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "", err
	}
	return path, nil
}
