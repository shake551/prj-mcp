package projecthub

// ProjectConfig represents a project's .project-hub.yaml file
type ProjectConfig struct {
	// Project's own information
	Project Project `yaml:"project" json:"project"`

	// Paths to referenced projects (each should contain .project-hub.yaml)
	References []string `yaml:"references" json:"references"`
}

// Project represents project information
type Project struct {
	ID               string   `yaml:"id" json:"id"`
	Name             string   `yaml:"name" json:"name"`
	Description      string   `yaml:"description" json:"description"`
	Type             string   `yaml:"type" json:"type"`
	TechStack        []string `yaml:"tech_stack" json:"tech_stack"`
	Repos            []Repo   `yaml:"repos" json:"repos"`
	ImportantDocs    []Doc    `yaml:"important_docs" json:"important_docs"`
	Principles       []string `yaml:"principles" json:"principles"`
	CodingGuidelines []string `yaml:"coding_guidelines" json:"coding_guidelines"`
	Dependencies     []string `yaml:"dependencies" json:"dependencies"`
	Notes            []string `yaml:"notes" json:"notes"`
}

// Repo represents a repository reference
type Repo struct {
	Name string `yaml:"name" json:"name"`
	URL  string `yaml:"url" json:"url"`
	Path string `yaml:"path" json:"path"`
}

// Doc represents a documentation link
type Doc struct {
	Title string `yaml:"title" json:"title"`
	URL   string `yaml:"url" json:"url"`
}
