// card: C3-2, A47

// Package context renders the available context for a free request.
package context

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	pagescheck "factory/tools/pages_check"
)

func readAssignment(root string) (string, error) {
	assignmentsPath := filepath.Join(root, "data", "assignments.yaml")
	data, err := os.ReadFile(assignmentsPath)
	if err != nil {
		return "", fmt.Errorf("read assignments %s: %w", assignmentsPath, err)
	}
	if !utf8.Valid(data) {
		return "", fmt.Errorf("assignments %s is not UTF-8", assignmentsPath)
	}
	var assignments struct {
		Schema string `json:"schema"`
		Rows   []struct {
			Kind  string          `json:"kind"`
			Stage json.RawMessage `json:"stage"`
			Text  string          `json:"text"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(data, &assignments); err != nil {
		return "", fmt.Errorf("parse assignments %s: %w", assignmentsPath, err)
	}
	if assignments.Schema != "assignments/1" {
		return "", fmt.Errorf("invalid assignments schema in %s", assignmentsPath)
	}
	assignment := ""
	count := 0
	for _, row := range assignments.Rows {
		if row.Kind == "free" && bytes.Equal(bytes.TrimSpace(row.Stage), []byte("null")) {
			count++
			assignment = row.Text
		}
	}
	if count != 1 || strings.TrimSpace(assignment) == "" {
		return "", fmt.Errorf("assignments %s must have exactly one nonempty free row with null stage", assignmentsPath)
	}
	return assignment, nil
}

// Free prints the free assignment and craft pointer without writing project data.
func Free(root string, out io.Writer) error {
	if _, present := os.LookupEnv("FACTORY_KIND"); present {
		return fmt.Errorf("free context is unavailable inside a launch: use the assignment the factory gave you")
	}
	assignment, err := readAssignment(root)
	if err != nil {
		return err
	}
	index, err := pagescheck.ReadIndex(root)
	if err != nil {
		return fmt.Errorf("read craft index: %w", err)
	}
	if index.Schema != "craft-pages/1" || len(index.Actions) == 0 || len(index.Pages) == 0 {
		return fmt.Errorf("craft index is incomplete")
	}
	c := index.Common
	for _, line := range []string{c.Rule, c.ManifestoGoal, c.ReadWhenHead, c.PathLine, c.PilotPathSuffix} {
		if strings.TrimSpace(line) == "" {
			return fmt.Errorf("craft index lacks required instructions")
		}
	}
	var b bytes.Buffer
	fmt.Fprintln(&b, assignment)
	fmt.Fprintln(&b, c.Rule)
	fmt.Fprintln(&b, "manifesto goal:", c.ManifestoGoal)
	fmt.Fprintln(&b, "Pilot limitation: the project knowledge reader and ticket persistence are not yet built. No flows are available. Consult authorized project sources for applicable knowledge and the shared task. Use the team's permitted record if available. Otherwise report unsaved work and who cannot see it. Do not invent project facts or permissions.")
	if err := pointer(&b, root, index); err != nil {
		return err
	}
	_, err = b.WriteTo(out)
	return err
}

func pointer(b *bytes.Buffer, root string, index pagescheck.Index) error {
	root, cwd, err := pointerLocations(root)
	if err != nil {
		return err
	}
	actions, err := indexActions(index.Actions)
	if err != nil {
		return err
	}
	pathsByAction, err := indexPagePaths(root, cwd, index.Pages, actions)
	if err != nil {
		return err
	}
	return renderPointer(b, index, pathsByAction)
}

func pointerLocations(root string) (string, string, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return "", "", fmt.Errorf("factory root: %w", err)
	}
	cwd, err := os.Getwd()
	if err == nil {
		cwd, err = filepath.EvalSymlinks(cwd)
	}
	if err != nil {
		return "", "", fmt.Errorf("working directory: %w", err)
	}
	return root, cwd, nil
}

func indexActions(rows []pagescheck.Action) (map[string]bool, error) {
	actions := make(map[string]bool)
	for _, action := range rows {
		if strings.TrimSpace(action.ID) == "" || strings.TrimSpace(action.Text) == "" || actions[action.ID] {
			return nil, fmt.Errorf("invalid craft action %q", action.ID)
		}
		actions[action.ID] = true
	}
	return actions, nil
}

func indexPagePaths(root, cwd string, pages []pagescheck.Page, actions map[string]bool) (map[string][]string, error) {
	pathsByAction := make(map[string][]string)
	for _, page := range pages {
		name, ok := pagescheck.PagePath(page.File)
		if !ok {
			return nil, fmt.Errorf("invalid craft page path %q", page.File)
		}
		if len(page.ReadWhen) == 0 {
			return nil, fmt.Errorf("craft page %q has no actions", page.File)
		}
		printed := filepath.Join(root, filepath.FromSlash(name))
		// Different Windows volumes cannot be addressed by a relative path.
		if relative, err := filepath.Rel(cwd, printed); err == nil {
			printed = relative
		}
		for _, id := range page.ReadWhen {
			if !actions[id] {
				return nil, fmt.Errorf("craft page %q names unknown action %q", page.File, id)
			}
			pathsByAction[id] = append(pathsByAction[id], filepath.ToSlash(printed))
		}
	}
	return pathsByAction, nil
}

func renderPointer(b *bytes.Buffer, index pagescheck.Index, pathsByAction map[string][]string) error {
	fmt.Fprintln(b, index.Common.ReadWhenHead)
	for _, action := range index.Actions {
		if len(pathsByAction[action.ID]) == 0 {
			return fmt.Errorf("craft action %q has no pages", action.ID)
		}
		fmt.Fprintf(b, "before you %s, read: %s\n", action.Text, strings.Join(pathsByAction[action.ID], ", "))
	}
	fmt.Fprintln(b, index.Common.PathLine+" "+index.Common.PilotPathSuffix)
	return nil
}
