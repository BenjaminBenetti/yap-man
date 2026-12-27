package pi

import (
	"path/filepath"
	"strings"
)

// Role is what one of the agents is for: what it is told, which tools it has, and
// where its conversations are.
//
//	Hands    talk to the user, and use the desktop and the web
//	Thinker  works with files, commands, the web, skills and MCP servers
type Role struct {
	// name is that of its files in the folder extension: name.js has its tools, and
	// name.md what it is told.
	name string
	// conversations is the folder in the agent directory with what was said.
	conversations string
	// arguments are what else Pi is started with.
	arguments []string
	// told are more files in the folder extension, and texts, that it is told.
	told []string
}

// conversationsFolder is where all conversations are.
const conversationsFolder = "conversations"

// Hands returns the role of the agent that talks to the user and uses the desktop.
// Skills and servers are the names of what the thinker has, for it to know what it
// can hand over.
func Hands(skills, servers []string) Role {
	role := Role{
		name:          "hands",
		conversations: conversationsFolder,
		// Only the tools of the extension are left.
		arguments: []string{"--no-builtin-tools", "--no-mcp"},
	}
	if len(skills) > 0 {
		role.told = append(role.told, "The thinker has these skills: "+strings.Join(skills, ", ")+".")
	}
	if len(servers) > 0 {
		role.told = append(role.told, "The thinker is connected to these MCP servers: "+strings.Join(servers, ", ")+".")
	}
	return role
}

// Thinker returns the role of the agent that does the work. Skills is the folder
// with its skills. For its MCP servers, see ConnectServers.
func Thinker(skills string) Role {
	return Role{
		name:          "thinker",
		conversations: filepath.Join(conversationsFolder, "thinker"),
		// The extension's tools, and read, bash, edit and write, are on by themselves.
		arguments: []string{"--tools", "+grep,+find,+ls,+codemode", "--skill", skills},
		told:      []string{"page.md"},
	}
}

// commandLine returns the arguments for Pi to take on the role, with the files of
// the extension in folder.
func (r Role) commandLine(folder string) []string {
	arguments := append([]string{
		"--mode", "rpc",
		// Only what yap-man brings, not what happens to be in the folder.
		"--no-context-files", "--no-skills", "--no-prompt-templates", "--no-approve",
		"--extension", filepath.Join(folder, r.name+".js"),
		"--system-prompt", filepath.Join(folder, r.name+".md"),
	}, r.arguments...)
	for _, more := range r.told {
		if strings.HasSuffix(more, ".md") {
			more = filepath.Join(folder, more)
		}
		arguments = append(arguments, "--append-system-prompt", more)
	}
	return arguments
}
