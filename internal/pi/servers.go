package pi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

// serverList is a file with MCP servers, as most programs that use them have it.
type serverList struct {
	Servers map[string]json.RawMessage `json:"mcpServers"`
}

// ConnectServers has the thinker use the MCP servers in the files dir/*.json from
// its next Start, and returns their names. A file that cannot be used is an error,
// which does not keep the others from being used.
//
//	yap/mcp/tickets.json ─┐
//	yap/mcp/calendar.json ┴─► mcp.json, which is where Pi looks
//
// They could also be passed on by the extension, but then Pi could not sign in to
// them: "pi mcp login" only knows the ones in its own file.
func (h Home) ConnectServers(dir string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	all := serverList{Servers: map[string]json.RawMessage{}}
	var errs []error
	for _, file := range files {
		if err := all.add(file); err != nil {
			errs = append(errs, err)
		}
	}
	if err := h.writeServers(all); err != nil {
		errs = append(errs, err)
	}
	return slices.Sorted(maps.Keys(all.Servers)), errors.Join(errs...)
}

// add adds the servers in a file.
func (l serverList) add(file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var found serverList
	if err := json.Unmarshal(data, &found); err != nil {
		return fmt.Errorf("the MCP servers in %s cannot be used: %w", file, err)
	}
	if len(found.Servers) == 0 {
		return fmt.Errorf("there are no MCP servers in %s: they belong in \"mcpServers\"", file)
	}
	for name, server := range found.Servers {
		if _, ok := l.Servers[name]; ok {
			return fmt.Errorf("the MCP server %s in %s is in another file too", name, file)
		}
		l.Servers[name] = server
	}
	return nil
}

// writeServers puts the servers where Pi looks for them.
func (h Home) writeServers(servers serverList) error {
	path := filepath.Join(h.agentDir(), "mcp.json")
	if len(servers.Servers) == 0 {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	data, err := json.MarshalIndent(servers, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(h.agentDir(), 0o700); err != nil {
		return err
	}
	// Only for this user, as there can be keys in it. Replaced as a whole, so that
	// Pi never reads half of it.
	next := path + ".new"
	if err := os.WriteFile(next, data, 0o600); err != nil {
		return err
	}
	return os.Rename(next, path)
}
