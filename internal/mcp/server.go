package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/example/project-hub-mcp/internal/projecthub"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Server wraps the MCP server with project hub functionality
type Server struct {
	mcpServer *mcp.Server
	hub       *projecthub.Hub
}

// NewServer creates a new MCP server with project hub tools
func NewServer(hub *projecthub.Hub) *Server {
	mcpServer := mcp.NewServer(&mcp.Implementation{
		Name:    "project-hub-mcp",
		Version: "1.0.0",
	}, nil)

	s := &Server{
		mcpServer: mcpServer,
		hub:       hub,
	}

	s.registerTools()

	return s
}

// registerTools registers all MCP tools
func (s *Server) registerTools() {
	// list_projects - List all available projects
	type listProjectsArgs struct{}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "list_projects",
		Description: "List all available projects with their basic information (ID, name, type, description)",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args listProjectsArgs) (*mcp.CallToolResult, any, error) {
		projects := s.hub.ListProjects()
		data, err := json.MarshalIndent(projects, "", "  ")
		if err != nil {
			return nil, nil, fmt.Errorf("failed to marshal projects: %w", err)
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: string(data)},
			},
		}, nil, nil
	})

	// get_project - Get detailed information about a specific project
	type getProjectArgs struct {
		ID string `json:"id" jsonschema:"The project ID to retrieve"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "get_project",
		Description: "Get detailed information about a specific project by its ID",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args getProjectArgs) (*mcp.CallToolResult, any, error) {
		project, ok := s.hub.GetProject(args.ID)
		if !ok {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: fmt.Sprintf("Project not found: %s", args.ID)},
				},
				IsError: true,
			}, nil, nil
		}
		data, err := json.MarshalIndent(project, "", "  ")
		if err != nil {
			return nil, nil, fmt.Errorf("failed to marshal project: %w", err)
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: string(data)},
			},
		}, nil, nil
	})

	// search_projects - Search projects by keyword
	type searchProjectsArgs struct {
		Keyword string `json:"keyword" jsonschema:"Keyword to search for in project name or description or tech stack"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "search_projects",
		Description: "Search projects by keyword in name, description, or tech stack",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args searchProjectsArgs) (*mcp.CallToolResult, any, error) {
		results := s.hub.SearchProjects(args.Keyword)
		if len(results) == 0 {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: fmt.Sprintf("No projects found matching: %s", args.Keyword)},
				},
			}, nil, nil
		}
		data, err := json.MarshalIndent(results, "", "  ")
		if err != nil {
			return nil, nil, fmt.Errorf("failed to marshal results: %w", err)
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: string(data)},
			},
		}, nil, nil
	})

	// get_tech_stack - Get the tech stack for a specific project
	type getTechStackArgs struct {
		ID string `json:"id" jsonschema:"The project ID to get tech stack for"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "get_tech_stack",
		Description: "Get the technology stack for a specific project",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args getTechStackArgs) (*mcp.CallToolResult, any, error) {
		project, ok := s.hub.GetProject(args.ID)
		if !ok {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: fmt.Sprintf("Project not found: %s", args.ID)},
				},
				IsError: true,
			}, nil, nil
		}
		data, err := json.MarshalIndent(project.TechStack, "", "  ")
		if err != nil {
			return nil, nil, fmt.Errorf("failed to marshal tech stack: %w", err)
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: string(data)},
			},
		}, nil, nil
	})

	// get_coding_guidelines - Get coding guidelines for a specific project
	type getCodingGuidelinesArgs struct {
		ID string `json:"id" jsonschema:"The project ID to get coding guidelines for"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "get_coding_guidelines",
		Description: "Get the coding guidelines for a specific project",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args getCodingGuidelinesArgs) (*mcp.CallToolResult, any, error) {
		project, ok := s.hub.GetProject(args.ID)
		if !ok {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: fmt.Sprintf("Project not found: %s", args.ID)},
				},
				IsError: true,
			}, nil, nil
		}
		data, err := json.MarshalIndent(project.CodingGuidelines, "", "  ")
		if err != nil {
			return nil, nil, fmt.Errorf("failed to marshal coding guidelines: %w", err)
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: string(data)},
			},
		}, nil, nil
	})

	// get_repos - Get repository information for a specific project
	type getReposArgs struct {
		ID string `json:"id" jsonschema:"The project ID to get repositories for"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "get_repos",
		Description: "Get the repository information for a specific project",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args getReposArgs) (*mcp.CallToolResult, any, error) {
		project, ok := s.hub.GetProject(args.ID)
		if !ok {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: fmt.Sprintf("Project not found: %s", args.ID)},
				},
				IsError: true,
			}, nil, nil
		}
		data, err := json.MarshalIndent(project.Repos, "", "  ")
		if err != nil {
			return nil, nil, fmt.Errorf("failed to marshal repos: %w", err)
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: string(data)},
			},
		}, nil, nil
	})

	// get_docs - Get important documentation links for a specific project
	type getDocsArgs struct {
		ID string `json:"id" jsonschema:"The project ID to get documentation for"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "get_docs",
		Description: "Get the important documentation links for a specific project",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args getDocsArgs) (*mcp.CallToolResult, any, error) {
		project, ok := s.hub.GetProject(args.ID)
		if !ok {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: fmt.Sprintf("Project not found: %s", args.ID)},
				},
				IsError: true,
			}, nil, nil
		}
		data, err := json.MarshalIndent(project.ImportantDocs, "", "  ")
		if err != nil {
			return nil, nil, fmt.Errorf("failed to marshal docs: %w", err)
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: string(data)},
			},
		}, nil, nil
	})

	// get_principles - Get design principles for a specific project
	type getPrinciplesArgs struct {
		ID string `json:"id" jsonschema:"The project ID to get principles for"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "get_principles",
		Description: "Get the design principles for a specific project",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args getPrinciplesArgs) (*mcp.CallToolResult, any, error) {
		project, ok := s.hub.GetProject(args.ID)
		if !ok {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: fmt.Sprintf("Project not found: %s", args.ID)},
				},
				IsError: true,
			}, nil, nil
		}
		data, err := json.MarshalIndent(project.Principles, "", "  ")
		if err != nil {
			return nil, nil, fmt.Errorf("failed to marshal principles: %w", err)
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: string(data)},
			},
		}, nil, nil
	})

	// read_project_file - Read a file from a project
	type readProjectFileArgs struct {
		ProjectID string `json:"project_id" jsonschema:"The project ID to read file from"`
		FilePath  string `json:"file_path" jsonschema:"Relative path to the file within the project"`
		MaxLines  int    `json:"max_lines" jsonschema:"Maximum number of lines to read (default 500)"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "read_project_file",
		Description: "Read a file from the specified project. Use this to view source code, config files, or documentation from any loaded project.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args readProjectFileArgs) (*mcp.CallToolResult, any, error) {
		content, err := s.hub.ReadProjectFile(args.ProjectID, args.FilePath, args.MaxLines)
		if err != nil {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: fmt.Sprintf("Error: %v", err)},
				},
				IsError: true,
			}, nil, nil
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: content},
			},
		}, nil, nil
	})

	// list_project_files - List files in a project directory
	type listProjectFilesArgs struct {
		ProjectID string `json:"project_id" jsonschema:"The project ID to list files from"`
		SubPath   string `json:"sub_path" jsonschema:"Optional subdirectory path within the project"`
		MaxDepth  int    `json:"max_depth" jsonschema:"Maximum directory depth to traverse (default 3)"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "list_project_files",
		Description: "List files and directories in a project. Useful for exploring project structure before reading specific files.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args listProjectFilesArgs) (*mcp.CallToolResult, any, error) {
		files, err := s.hub.ListProjectFiles(args.ProjectID, args.SubPath, args.MaxDepth)
		if err != nil {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: fmt.Sprintf("Error: %v", err)},
				},
				IsError: true,
			}, nil, nil
		}
		data, err := json.MarshalIndent(files, "", "  ")
		if err != nil {
			return nil, nil, fmt.Errorf("failed to marshal files: %w", err)
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: string(data)},
			},
		}, nil, nil
	})

	// search_project_code - Search for patterns in project code
	type searchProjectCodeArgs struct {
		ProjectID  string `json:"project_id" jsonschema:"The project ID to search in"`
		Pattern    string `json:"pattern" jsonschema:"Regular expression pattern to search for"`
		MaxResults int    `json:"max_results" jsonschema:"Maximum number of results to return (default 50)"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "search_project_code",
		Description: "Search for a regex pattern in a project's source code. Returns matching lines with file paths and line numbers.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args searchProjectCodeArgs) (*mcp.CallToolResult, any, error) {
		matches, err := s.hub.SearchProjectCode(args.ProjectID, args.Pattern, args.MaxResults)
		if err != nil {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: fmt.Sprintf("Error: %v", err)},
				},
				IsError: true,
			}, nil, nil
		}
		if len(matches) == 0 {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: "No matches found"},
				},
			}, nil, nil
		}
		data, err := json.MarshalIndent(matches, "", "  ")
		if err != nil {
			return nil, nil, fmt.Errorf("failed to marshal matches: %w", err)
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: string(data)},
			},
		}, nil, nil
	})
}

// Run starts the MCP server with stdio transport
func (s *Server) Run(ctx context.Context) error {
	return s.mcpServer.Run(ctx, &mcp.StdioTransport{})
}
