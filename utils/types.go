package utils

type Struct_KubeConfig struct {
	APIVersion     string                `yaml:"apiVersion"`
	Kind           string                `yaml:"kind"`
	Preferences    map[string]any        `yaml:"preferences,omitempty"`
	Clusters       []Struct_NamedCluster `yaml:"clusters"`
	Users          []Struct_NamedUser    `yaml:"users"`
	Contexts       []Struct_NamedContext `yaml:"contexts"`
	CurrentContext string                `yaml:"current-context"`
}

type Struct_NamedCluster struct {
	Name    string         `yaml:"name"`
	Cluster map[string]any `yaml:"cluster"`
}

type Struct_NamedUser struct {
	Name string         `yaml:"name"`
	User map[string]any `yaml:"user"`
}

type Struct_NamedContext struct {
	Name    string         `yaml:"name"`
	Context Struct_Context `yaml:"context"`
}

type Struct_Context struct {
	Cluster   string         `yaml:"cluster"`
	User      string         `yaml:"user"`
	Namespace string         `yaml:"namespace,omitempty"`
	Extra     map[string]any `yaml:",inline"`
}

// Row usada na listagem/TUI.
type Struct_Row struct {
	Name      string
	Cluster   string
	User      string
	Namespace string
	Current   string
}

type Struct_Widths struct {
	Name      int
	Cluster   int
	User      int
	Namespace int
}

func (r Struct_Row) Col(text string, width int) string {
	return formatColumn(text, width)
}
