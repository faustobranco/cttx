package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"

	"gopkg.in/yaml.v3"
)

func LoadKubeConfig(path string) (*Struct_KubeConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Struct_KubeConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("invalid kubeconfig %s: %w", path, err)
	}
	if len(cfg.Contexts) == 0 {
		return nil, fmt.Errorf("no contexts found in %s", path)
	}
	sort.Slice(cfg.Contexts, func(i, j int) bool {
		return cfg.Contexts[i].Name < cfg.Contexts[j].Name
	})
	return &cfg, nil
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

// Extract gera um kubeconfig mínimo contendo apenas o contexto informado.
func (c *Struct_KubeConfig) Extract(name string) (*Struct_KubeConfig, error) {
	ctx, ok := c.FindContext(name)
	if !ok {
		return nil, fmt.Errorf("context '%s' not found", name)
	}

	out := &Struct_KubeConfig{
		APIVersion:     c.APIVersion,
		Kind:           c.Kind,
		Preferences:    c.Preferences,
		Contexts:       []Struct_NamedContext{*ctx},
		CurrentContext: ctx.Name,
	}
	if out.APIVersion == "" {
		out.APIVersion = "v1"
	}
	if out.Kind == "" {
		out.Kind = "Config"
	}

	for _, cl := range c.Clusters {
		if cl.Name == ctx.Context.Cluster {
			out.Clusters = append(out.Clusters, cl)
			break
		}
	}
	if len(out.Clusters) == 0 {
		return nil, fmt.Errorf("cluster '%s' referenced by context '%s' not found", ctx.Context.Cluster, name)
	}

	for _, u := range c.Users {
		if u.Name == ctx.Context.User {
			out.Users = append(out.Users, u)
			break
		}
	}
	if len(out.Users) == 0 {
		return nil, fmt.Errorf("user '%s' referenced by context '%s' not found", ctx.Context.User, name)
	}

	return out, nil
}

var unsafeChars = regexp.MustCompile(`[^A-Za-z0-9._-]`)

// Write grava o kubeconfig em dir/<context>.yaml com permissão 0600.
func (c *Struct_KubeConfig) Write(dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	data, err := yaml.Marshal(c)
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, unsafeChars.ReplaceAllString(c.CurrentContext, "_")+".yaml")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "", err
	}
	return path, nil
}
