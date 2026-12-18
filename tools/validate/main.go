package main

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	root    string
	errors_ []string
)

type permission struct {
	Action   string `yaml:"action"`
	Resource string `yaml:"resource"`
	Effect   string `yaml:"effect"`
}

type frontmatter struct {
	Description string       `yaml:"description"`
	Mode        string       `yaml:"mode"`
	Permissions []permission `yaml:"permissions"`
	Agent       string       `yaml:"agent"`
	Subagent    *bool        `yaml:"subagent"`
}

type permKey struct {
	action   string
	resource string
	effect   string
}

var agentFiles = []string{"analyst", "architect", "dev", "devops", "qa", "reviewer", "scrum", "ux"}
var commandFiles = []string{"requerimiento", "revision", "revision-pr", "tarea"}
var readOnlyAgents = []string{"analyst", "architect", "ux", "devops"}
var mcpWrites = []string{
	"default_github_add_comment_to_pending_review",
	"default_github_add_issue_comment",
	"default_github_add_reply_to_pull_request_comment",
	"default_github_create_pull_request",
	"default_github_create_repository",
	"default_github_create_branch",
	"default_github_create_or_update_file",
	"default_github_delete_file",
	"default_github_fork_repository",
	"default_github_issue_write",
	"default_github_merge_pull_request",
	"default_github_pull_request_review_write",
	"default_github_push_files",
	"default_github_request_copilot_review",
	"default_github_run_secret_scanning",
	"default_github_sub_issue_write",
	"default_github_update_issue_comment",
	"default_github_update_issue_status",
	"default_github_update_pull_request",
	"default_github_update_pull_request_branch",
}
var reviewerAllowedMCP = map[string]bool{
	"default_github_pull_request_review_write":     true,
	"default_github_add_issue_comment":             true,
	"default_github_add_comment_to_pending_review": true,
}
var expectedModes = map[string]string{
	"scrum": "primary", "analyst": "subagent", "architect": "subagent", "ux": "subagent",
	"devops": "subagent", "dev": "all", "qa": "all", "reviewer": "all",
}
var devDeniedEdit = []string{
	".team/*", ".opencode/**", ".github/**", "scripts/**", "prompts/**",
	"AGENTS.md", "docs/AGENTS-team-snippet.md", "docs/bpmn/**",
}
var ghWritePatterns = []string{
	"gh api*",
	"gh issue*",
	"gh release*",
	"gh workflow*",
	"gh secret*",
	"gh variable*",
	"gh repo*",
	"gh label*",
	"gh run*",
	"gh gist*",
	"gh project*",
}

func addErr(format string, args ...any) {
	errors_ = append(errors_, fmt.Sprintf(format, args...))
}

func readText(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		addErr("%s: no se pudo leer: %v", rel(path), err)
		return ""
	}
	return string(data)
}

func rel(path string) string {
	r, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(r)
}

func requireFile(relPath string) {
	if info, err := os.Stat(filepath.Join(root, relPath)); err != nil || info.IsDir() {
		addErr("falta archivo obligatorio: %s", relPath)
	}
}

func parseFrontmatter(path string) (*frontmatter, map[string]any, bool) {
	text := readText(path)
	re := regexp.MustCompile(`(?s)^---\r?\n(.*?)\r?\n---[ \t]*(?:\r?\n|$)`)
	match := re.FindStringSubmatch(text)
	if match == nil {
		addErr("%s: falta frontmatter YAML delimitado por ---", rel(path))
		return nil, nil, false
	}
	var data frontmatter
	if err := yaml.Unmarshal([]byte(match[1]), &data); err != nil {
		addErr("%s: YAML inválido: %v", rel(path), err)
		return nil, nil, false
	}
	var raw map[string]any
	if err := yaml.Unmarshal([]byte(match[1]), &raw); err != nil {
		addErr("%s: YAML inválido: %v", rel(path), err)
		return nil, nil, false
	}
	return &data, raw, true
}

func permSet(perms []permission) map[permKey]bool {
	set := make(map[permKey]bool, len(perms))
	for _, p := range perms {
		set[permKey{p.Action, p.Resource, p.Effect}] = true
	}
	return set
}

func requirePerm(agent string, set map[permKey]bool, action, resource, effect string) {
	if !set[permKey{action, resource, effect}] {
		addErr("agente %s: falta permiso %s %s %q", agent, effect, action, resource)
	}
	if effect == "deny" && set[permKey{action, resource, "allow"}] {
		addErr("agente %s: permiso allow conflictivo con deny %s %q", agent, action, resource)
	}
}

func forbidPerm(agent string, set map[permKey]bool, action, resource, effect string) {
	if set[permKey{action, resource, effect}] {
		addErr("agente %s: permiso no permitido %s %s %q", agent, effect, action, resource)
	}
}

func validatePermissions(agentPerms map[string]map[permKey]bool) {
	for _, name := range []string{"analyst", "architect", "dev", "devops", "qa", "reviewer", "scrum", "ux"} {
		set, ok := agentPerms[name]
		if !ok {
			continue
		}
		requirePerm(name, set, "question", "*", "deny")
		if name == "dev" || name == "scrum" {
			continue
		}
		for key := range set {
			if key.effect != "allow" {
				continue
			}
			gitRead := name == "architect" || name == "devops"
			if gitRead && key.action == "shell" && (key.resource == "git status*" || key.resource == "git log*" || key.resource == "git diff*" || key.resource == "git show*") {
				continue
			}
			if name == "qa" || name == "reviewer" {
				if key.action == "shell" && (strings.HasPrefix(key.resource, "git ") || strings.HasPrefix(key.resource, "gh pr ") && key.resource != "gh pr create*") {
					continue
				}
			}
			addErr("agente %s: regla allow explícita no permitida (%s %q)", name, key.action, key.resource)
		}
	}
	for _, name := range readOnlyAgents {
		set, ok := agentPerms[name]
		if !ok {
			continue
		}
		requirePerm(name, set, "edit", "*", "deny")
		requirePerm(name, set, "shell", "*", "deny")
		if name == "architect" || name == "devops" {
			for _, pattern := range []string{"git diff*--output*", "git log*--output*", "git show*--output*"} {
				requirePerm(name, set, "shell", pattern, "deny")
			}
		}
		for _, tool := range mcpWrites {
			requirePerm(name, set, tool, "*", "deny")
			forbidPerm(name, set, tool, "*", "allow")
		}
		for _, dir := range []string{".team/*", "src/*", "tests/*"} {
			forbidPerm(name, set, "edit", dir, "allow")
		}
	}
	if set, ok := agentPerms["dev"]; ok {
		for _, dir := range devDeniedEdit {
			requirePerm("dev", set, "edit", dir, "deny")
		}
		requirePerm("dev", set, "shell", "git push*", "deny")
		for _, pattern := range []string{"git diff*--output*", "git log*--output*", "git show*--output*"} {
			requirePerm("dev", set, "shell", pattern, "deny")
		}
		for _, tool := range mcpWrites {
			requirePerm("dev", set, tool, "*", "deny")
			forbidPerm("dev", set, tool, "*", "allow")
		}
		for _, pattern := range ghWritePatterns {
			requirePerm("dev", set, "shell", pattern, "deny")
		}
	}
	if set, ok := agentPerms["qa"]; ok {
		requirePerm("qa", set, "edit", "*", "deny")
		requirePerm("qa", set, "shell", "*", "deny")
		requirePerm("qa", set, "shell", "git push*", "deny")
		requirePerm("qa", set, "shell", "git commit*", "deny")
		for _, pattern := range []string{"git diff*--output*", "git log*--output*", "git show*--output*"} {
			requirePerm("qa", set, "shell", pattern, "deny")
		}
		for _, tool := range mcpWrites {
			requirePerm("qa", set, tool, "*", "deny")
			forbidPerm("qa", set, tool, "*", "allow")
		}
		for _, pattern := range ghWritePatterns {
			requirePerm("qa", set, "shell", pattern, "deny")
		}
	}
	if set, ok := agentPerms["reviewer"]; ok {
		requirePerm("reviewer", set, "edit", "*", "deny")
		requirePerm("reviewer", set, "shell", "*", "deny")
		requirePerm("reviewer", set, "shell", "git push*", "deny")
		requirePerm("reviewer", set, "shell", "git commit*", "deny")
		requirePerm("reviewer", set, "shell", "git merge*", "deny")
		requirePerm("reviewer", set, "shell", "gh pr merge*", "deny")
		for _, pattern := range []string{"git diff*--output*", "git log*--output*", "git show*--output*"} {
			requirePerm("reviewer", set, "shell", pattern, "deny")
		}
		for _, tool := range mcpWrites {
			if reviewerAllowedMCP[tool] {
				if tool == "default_github_pull_request_review_write" || tool == "default_github_add_issue_comment" {
					forbidPerm("reviewer", set, tool, "*", "deny")
				}
				continue
			}
			requirePerm("reviewer", set, tool, "*", "deny")
			forbidPerm("reviewer", set, tool, "*", "allow")
		}
		for _, pattern := range ghWritePatterns {
			requirePerm("reviewer", set, "shell", pattern, "deny")
		}
	}
	if set, ok := agentPerms["scrum"]; ok {
		requirePerm("scrum", set, "edit", "*", "deny")
		requirePerm("scrum", set, "edit", ".team/*", "allow")
		requirePerm("scrum", set, "shell", "*", "deny")
		requirePerm("scrum", set, "shell", "git push*main*", "deny")
		requirePerm("scrum", set, "shell", "git push*--force*", "deny")
		requirePerm("scrum", set, "shell", "git push*-f*", "deny")
		requirePerm("scrum", set, "shell", "gh pr merge*--admin*", "deny")
		requirePerm("scrum", set, "shell", "gh pr comment*", "deny")
		requirePerm("scrum", set, "shell", "pwd", "allow")
		for _, pattern := range []string{"git diff*--output*", "git log*--output*", "git show*--output*"} {
			requirePerm("scrum", set, "shell", pattern, "deny")
		}
		forbidPerm("scrum", set, "shell", "gh pr comment*", "allow")
		forbidPerm("scrum", set, "shell", "git branch*", "allow")
		requirePerm("scrum", set, "subagent", "*", "deny")
		for _, role := range []string{"analyst", "architect", "ux", "dev", "qa", "reviewer", "devops"} {
			requirePerm("scrum", set, "subagent", role, "allow")
		}
		for _, tool := range mcpWrites {
			if tool == "default_github_create_pull_request" || tool == "default_github_merge_pull_request" {
				forbidPerm("scrum", set, tool, "*", "deny")
				continue
			}
			requirePerm("scrum", set, tool, "*", "deny")
			forbidPerm("scrum", set, tool, "*", "allow")
		}
	}
}

func validateFrontmatter() {
	agentsDir := filepath.Join(root, ".opencode", "agents")
	commandsDir := filepath.Join(root, ".opencode", "commands")
	for _, name := range agentFiles {
		requireFile(filepath.ToSlash(filepath.Join(".opencode", "agents", name+".md")))
	}
	for _, name := range commandFiles {
		requireFile(filepath.ToSlash(filepath.Join(".opencode", "commands", name+".md")))
	}
	agentNames := map[string]bool{}
	entries, _ := os.ReadDir(agentsDir)
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	agentPerms := map[string]map[permKey]bool{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		path := filepath.Join(agentsDir, entry.Name())
		name := strings.TrimSuffix(entry.Name(), ".md")
		agentNames[name] = true
		data, _, ok := parseFrontmatter(path)
		if !ok {
			continue
		}
		if strings.TrimSpace(data.Description) == "" {
			addErr("%s: falta description no vacía", rel(path))
		}
		if data.Mode != "primary" && data.Mode != "subagent" && data.Mode != "all" {
			addErr("%s: mode debe ser primary, subagent o all", rel(path))
		}
		if expected, ok := expectedModes[name]; ok && data.Mode != expected {
			addErr("%s: mode inesperado %q para %s (se esperaba %q)", rel(path), data.Mode, name, expected)
		}
		if len(data.Permissions) == 0 {
			addErr("%s: permissions debe ser una lista no vacía", rel(path))
		}
		for i, perm := range data.Permissions {
			if perm.Action == "" {
				addErr("%s: permissions[%d].action inválido", rel(path), i)
			}
			if perm.Resource == "" {
				addErr("%s: permissions[%d].resource inválido", rel(path), i)
			}
			if perm.Effect != "allow" && perm.Effect != "deny" {
				addErr("%s: permissions[%d].effect debe ser allow o deny", rel(path), i)
			}
		}
		if !strings.Contains(readText(path), "[PROYECTO]") {
			addErr("%s: falta el marcador de plantilla [PROYECTO]", rel(path))
		}
		agentPerms[name] = permSet(data.Permissions)
	}
	cmdEntries, _ := os.ReadDir(commandsDir)
	sort.Slice(cmdEntries, func(i, j int) bool { return cmdEntries[i].Name() < cmdEntries[j].Name() })
	for _, entry := range cmdEntries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		path := filepath.Join(commandsDir, entry.Name())
		data, raw, ok := parseFrontmatter(path)
		if !ok {
			continue
		}
		if strings.TrimSpace(data.Description) == "" {
			addErr("%s: falta description no vacía", rel(path))
		}
		if data.Agent == "" || !agentNames[data.Agent] {
			addErr("%s: agent inválido o inexistente: %q", rel(path), data.Agent)
		}
		if value, present := raw["subagent"]; present {
			if _, isBool := value.(bool); !isBool {
				addErr("%s: subagent debe ser booleano", rel(path))
			}
		}
	}
	validatePermissions(agentPerms)
}

func validateFallbackDocs() {
	required := []string{
		"README.md",
		".team/README.md",
		".team/project.md",
		".opencode/agents/scrum.md",
		".opencode/agents/reviewer.md",
		".opencode/commands/revision-pr.md",
	}
	markers := []string{
		"VEREDICTO: APPROVE (misma-cuenta-fallback)",
		"VEREDICTO: REQUEST_CHANGES (misma-cuenta-fallback)",
		"HEAD: <sha-completo>",
	}
	for _, relPath := range required {
		path := filepath.Join(root, relPath)
		if _, err := os.Stat(path); err != nil {
			continue
		}
		text := readText(path)
		for _, marker := range markers {
			if !strings.Contains(text, marker) {
				addErr("%s: falta el marcador de política %q", relPath, marker)
			}
		}
	}
}

var (
	reComment   = regexp.MustCompile(`(?s)<!--.*?-->`)
	reRefUse    = regexp.MustCompile(`\[[^\]]+\]\[([^\]]*)\]`)
	reCollapsed = regexp.MustCompile(`\[([^\]]+)\]\[\]`)
	reRefDef    = regexp.MustCompile(`(?m)^[ ]{0,3}\[([^\]]+)\]:\s*(\S+)`)
)

func stripFencedBlocks(text string) string {
	var out []string
	var fenceChar byte
	fenceLen := 0
	for _, line := range strings.Split(text, "\n") {
		stripped := strings.TrimLeft(line, " \t")
		if fenceChar == 0 {
			if strings.HasPrefix(stripped, "```") || strings.HasPrefix(stripped, "~~~") {
				ch := stripped[0]
				n := 0
				for n < len(stripped) && stripped[n] == ch {
					n++
				}
				if n >= 3 {
					fenceChar = ch
					fenceLen = n
					out = append(out, "")
					continue
				}
			}
			out = append(out, line)
		} else {
			n := 0
			for n < len(stripped) && stripped[n] == fenceChar {
				n++
			}
			if n >= fenceLen && strings.TrimSpace(stripped[n:]) == "" {
				fenceChar = 0
				fenceLen = 0
			}
			out = append(out, "")
		}
	}
	return strings.Join(out, "\n")
}

func stripInlineCode(text string) string {
	var out strings.Builder
	for i := 0; i < len(text); {
		if text[i] != '`' {
			out.WriteByte(text[i])
			i++
			continue
		}
		start := i
		for i < len(text) && text[i] == '`' {
			i++
		}
		n := i - start
		search := i
		found := -1
		for search < len(text) {
			if text[search] != '`' {
				search++
				continue
			}
			runStart := search
			for search < len(text) && text[search] == '`' {
				search++
			}
			if search-runStart == n {
				found = search
				break
			}
		}
		if found == -1 {
			out.WriteString(text[start:i])
		} else {
			i = found
		}
	}
	return out.String()
}

func stripCode(text string) string {
	text = reComment.ReplaceAllString(text, "")
	text = stripFencedBlocks(text)
	return stripInlineCode(text)
}

func extractInlineLinks(text string) []string {
	var links []string
	for i := 0; i+1 < len(text); i++ {
		if text[i] != ']' || text[i+1] != '(' {
			continue
		}
		j := i + 2
		for j < len(text) && (text[j] == ' ' || text[j] == '\t') {
			j++
		}
		if j >= len(text) {
			continue
		}
		if text[j] == '<' {
			end := strings.IndexByte(text[j+1:], '>')
			if end == -1 {
				continue
			}
			links = append(links, text[j+1:j+1+end])
			continue
		}
		start := j
		depth := 1
		for j < len(text) {
			ch := text[j]
			if ch == '\\' && j+1 < len(text) {
				j += 2
				continue
			}
			if ch == '(' {
				depth++
			} else if ch == ')' {
				depth--
				if depth == 0 {
					break
				}
			} else if (ch == ' ' || ch == '\t') && depth == 1 {
				break
			}
			j++
		}
		if j > start {
			links = append(links, text[start:j])
		}
	}
	return links
}

func checkMarkdownTarget(path, target string) {
	if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") ||
		strings.HasPrefix(target, "mailto:") || strings.HasPrefix(target, "#") {
		return
	}
	clean := strings.SplitN(target, "#", 2)[0]
	clean = strings.SplitN(clean, "?", 2)[0]
	if clean == "" {
		return
	}
	resolved := filepath.Join(filepath.Dir(path), clean)
	if realRoot, err := filepath.EvalSymlinks(root); err == nil {
		if real, err := filepath.EvalSymlinks(resolved); err == nil {
			if r, err := filepath.Rel(realRoot, real); err != nil || strings.HasPrefix(r, "..") {
				addErr("%s: enlace fuera del repo: %s", rel(path), target)
				return
			}
		}
	}
	resolved = filepath.Clean(resolved)
	r, err := filepath.Rel(root, resolved)
	if err != nil || strings.HasPrefix(r, "..") {
		addErr("%s: enlace fuera del repo: %s", rel(path), target)
		return
	}
	if _, err := os.Stat(resolved); err != nil {
		addErr("%s: enlace roto: %s", rel(path), target)
	}
}

func validateMarkdownLinks() {
	var mdFiles []string
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), ".md") {
			mdFiles = append(mdFiles, path)
		}
		return nil
	})
	sort.Strings(mdFiles)
	for _, path := range mdFiles {
		raw := readText(path)
		text := stripCode(raw)
		defs := map[string]string{}
		for _, m := range reRefDef.FindAllStringSubmatch(text, -1) {
			defs[strings.ToLower(strings.TrimSpace(m[1]))] = strings.TrimSpace(m[2])
		}
		for _, target := range defs {
			checkMarkdownTarget(path, target)
		}
		for _, rawTarget := range extractInlineLinks(text) {
			checkMarkdownTarget(path, strings.TrimSpace(rawTarget))
		}
		for _, m := range reRefUse.FindAllStringSubmatch(text, -1) {
			name := strings.ToLower(strings.TrimSpace(m[1]))
			if name == "" {
				continue
			}
			if _, ok := defs[name]; !ok {
				addErr("%s: referencia de enlace rota: [%s]", rel(path), name)
			}
		}
		for _, m := range reCollapsed.FindAllStringSubmatch(text, -1) {
			name := strings.ToLower(strings.TrimSpace(m[1]))
			if _, ok := defs[name]; !ok {
				addErr("%s: referencia de enlace rota: [%s]", rel(path), name)
			}
		}
	}
}

func collectXMLTokens(path string, onStart func(xml.StartElement, int) error) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	depth := 0
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		switch token := tok.(type) {
		case xml.StartElement:
			if onStart != nil {
				if err := onStart(token, depth); err != nil {
					return err
				}
			}
			depth++
		case xml.EndElement:
			if depth > 0 {
				depth--
			}
		}
	}
}

func validateBPMN() {
	bpmn := filepath.Join(root, "docs", "bpmn", "equipo-desarrollo-it.bpmn")
	svg := filepath.Join(root, "docs", "bpmn", "equipo-desarrollo-it.svg")
	png := filepath.Join(root, "docs", "bpmn", "equipo-desarrollo-it.png")
	requireFile("docs/bpmn/equipo-desarrollo-it.bpmn")
	requireFile("docs/bpmn/equipo-desarrollo-it.svg")
	requireFile("docs/bpmn/equipo-desarrollo-it.png")
	requireFile("docs/bpmn/gen/main.go")
	if dims, ok := validatePNG(png); ok && (dims[0] != 3220 || dims[1] != 1080) {
		addErr("docs/bpmn/equipo-desarrollo-it.png: dimensiones %dx%d, se esperaban 3220x1080", dims[0], dims[1])
	}
	if err := collectXMLTokens(svg, nil); err != nil {
		addErr("docs/bpmn/equipo-desarrollo-it.svg: XML inválido: %v", err)
	}
	if _, err := os.Stat(bpmn); err != nil {
		return
	}
	counts := map[string]int{}
	ids := map[string]int{}
	var refs [][2]string
	targetNS := ""
	const bpmnNS = "http://www.omg.org/spec/BPMN/20100524/MODEL"
	const bpmnDINS = "http://www.omg.org/spec/BPMN/20100524/DI"
	err := collectXMLTokens(bpmn, func(start xml.StartElement, depth int) error {
		space, local := start.Name.Space, start.Name.Local
		if depth == 0 && local == "definitions" && space != bpmnNS {
			addErr("BPMN: la raíz definitions no usa el namespace BPMN esperado")
		}
		switch {
		case space == bpmnNS && depth == 1 && (local == "process" || local == "collaboration"):
			counts[local]++
		case space == bpmnNS && local == "lane":
			counts["lane"]++
		case space == bpmnNS && local == "participant":
			counts["participant"]++
		case space == bpmnDINS && local == "BPMNShape":
			counts["BPMNShape"]++
		case space == bpmnDINS && local == "BPMNEdge":
			counts["BPMNEdge"]++
		}
		for _, attr := range start.Attr {
			switch attr.Name.Local {
			case "id":
				ids[attr.Value]++
			case "sourceRef", "targetRef", "processRef", "default", "bpmnElement", "messageRef":
				refs = append(refs, [2]string{attr.Name.Local, attr.Value})
			case "targetNamespace":
				if space == bpmnNS && depth == 0 && local == "definitions" {
					targetNS = attr.Value
				}
			}
		}
		return nil
	})
	if err != nil {
		addErr("docs/bpmn/equipo-desarrollo-it.bpmn: XML inválido: %v", err)
		return
	}
	if counts["process"] != 2 {
		addErr("BPMN: se esperaban 2 procesos")
	}
	if counts["collaboration"] != 1 {
		addErr("BPMN: se esperaba 1 colaboración")
	}
	if counts["lane"] != 4 {
		addErr("BPMN: se esperaban 4 carriles")
	}
	if counts["participant"] != 2 {
		addErr("BPMN: se esperaban 2 participantes (pools)")
	}
	if counts["BPMNShape"] == 0 || counts["BPMNEdge"] == 0 {
		addErr("BPMN: faltan elementos DI (shapes/edges)")
	}
	for id, n := range ids {
		if n > 1 {
			addErr("BPMN: ID duplicado: %s", id)
		}
	}
	for _, ref := range refs {
		if ids[ref[1]] == 0 {
			addErr("BPMN: referencia rota %s=%q", ref[0], ref[1])
		}
	}
	validNS := strings.HasPrefix(targetNS, "urn:") || strings.Contains(targetNS, "://")
	if targetNS == "" || !validNS {
		addErr("BPMN: targetNamespace ausente o no es una URI")
	}
	if regexp.MustCompile(`(?i)\b[a-z0-9-]+\.local\b`).MatchString(targetNS) {
		addErr("BPMN: targetNamespace parece un hostname interno .local")
	}
}

func validatePNG(path string) ([2]int, bool) {
	var dims [2]int
	data, err := os.ReadFile(path)
	if err != nil {
		addErr("%s: no se pudo leer: %v", rel(path), err)
		return dims, false
	}
	signature := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}
	if len(data) < 33 || !bytes.Equal(data[:8], signature) {
		addErr("%s: PNG inválido o vacío", rel(path))
		return dims, false
	}
	pos := 8
	sawIHDR, sawIDAT, sawIEND := false, false, false
	var badChunks []string
	allowed := map[string]bool{
		"IHDR": true, "PLTE": true, "IDAT": true, "IEND": true, "tRNS": true,
		"gAMA": true, "cHRM": true, "sRGB": true, "iCCP": true, "pHYs": true,
	}
	metadataChunks := map[string]bool{"tEXt": true, "iTXt": true, "zTXt": true, "eXIf": true, "tIME": true}
	for pos+12 <= len(data) {
		length := int(binary.BigEndian.Uint32(data[pos : pos+4]))
		if length < 0 || pos+12+length > len(data) || pos+12+length < pos {
			addErr("%s: chunk PNG truncado", rel(path))
			return dims, false
		}
		ctype := string(data[pos+4 : pos+8])
		payload := data[pos+8 : pos+8+length]
		storedCRC := binary.BigEndian.Uint32(data[pos+8+length : pos+12+length])
		crc := crc32.NewIEEE()
		_, _ = crc.Write(data[pos+4 : pos+8])
		_, _ = crc.Write(payload)
		if crc.Sum32() != storedCRC {
			addErr("%s: CRC inválido en chunk %s", rel(path), ctype)
			return dims, false
		}
		switch ctype {
		case "IHDR":
			if sawIHDR || pos != 8 || length != 13 {
				addErr("%s: IHDR inválido o fuera de orden", rel(path))
				return dims, false
			}
			sawIHDR = true
			dims[0] = int(binary.BigEndian.Uint32(payload[0:4]))
			dims[1] = int(binary.BigEndian.Uint32(payload[4:8]))
		case "IDAT":
			sawIDAT = true
		case "IEND":
			if length != 0 {
				addErr("%s: IEND con payload", rel(path))
				return dims, false
			}
			sawIEND = true
			pos += 12 + length
			goto done
		}
		if metadataChunks[ctype] || !allowed[ctype] {
			badChunks = append(badChunks, ctype)
		}
		pos += 12 + length
	}
done:
	if !sawIHDR || !sawIDAT || !sawIEND || dims[0] == 0 || dims[1] == 0 {
		addErr("%s: PNG incompleto (faltan IHDR/IDAT/IEND o dimensiones nulas)", rel(path))
		return dims, false
	}
	if pos != len(data) {
		addErr("%s: PNG con datos después de IEND", rel(path))
	}
	if len(badChunks) > 0 {
		addErr("%s: PNG con chunks no permitidos: %s", rel(path), strings.Join(badChunks, ", "))
	}
	return dims, true
}

type privacyPattern struct {
	re    *regexp.Regexp
	label string
}

var privacyPatterns = []privacyPattern{
	{regexp.MustCompile(`/home/[A-Za-z0-9._-][^/\s"']*`), "ruta home personal"},
	{regexp.MustCompile(`/Users/[A-Za-z0-9._-][^/\\\s"']*`), "ruta personal macOS"},
	{regexp.MustCompile(`C:\\Users\\[A-Za-z0-9._-][^\\\s"']*`), "ruta personal Windows"},
	{regexp.MustCompile(`C:\\\\Users\\\\[A-Za-z0-9._-][^\\\s"']*`), "ruta personal Windows (doble barra)"},
	{regexp.MustCompile(`/root/[A-Za-z0-9._-]`), "ruta root"},
	{regexp.MustCompile(`\b(?:10\.\d{1,3}|192\.168|172\.(?:1[6-9]|2\d|3[01]))\.\d{1,3}\.\d{1,3}\b`), "IP privada"},
	{regexp.MustCompile(`\b100\.(?:6[4-9]|[7-9]\d|1[01]\d|12[0-7])\.\d{1,3}\.\d{1,3}\b`), "IP Tailscale/CGNAT"},
	{regexp.MustCompile(`(?i)\b(?:fd[0-9a-f]{2}|fe80):[0-9a-f:]+`), "IPv6 privada/link-local"},
	{regexp.MustCompile(`\b[a-z0-9-]+\.(?:local|internal|lan|ts\.net)\b`), "hostname interno"},
	{regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{20,}\b`), "token GitHub"},
	{regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}\b`), "token GitHub fine-grained"},
	{regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]{20,}\b`), "token GitLab"},
	{regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}\b`), "token Slack"},
	{regexp.MustCompile(`\bsk-[A-Za-z0-9]{20,}\b`), "clave API estilo OpenAI"},
	{regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`), "access key AWS"},
	{regexp.MustCompile(`eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}`), "JWT"},
	{regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`), "clave privada"},
	{regexp.MustCompile(`(?i)\b(?:password|passwd|secret|api[_-]?key|token)\s*[:=]\s*(?:"[^"\s]{4,}"|'[^'\s]{4,}'|[A-Za-z0-9_./+@-]{8,})`), "posible secreto asignado"},
}

var (
	emailRe      = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	emailFullRe  = regexp.MustCompile(`^([A-Za-z0-9._%+-]+)@([A-Za-z0-9.-]+\.[A-Za-z]{2,})$`)
	allowedEmail = map[string]bool{"users.noreply.github.com": true, "example.com": true, "example.org": true, "example.net": true}
	skipDirs     = map[string]bool{".git": true}
)

func emailAllowed(local, domain string) bool {
	domain = strings.ToLower(domain)
	if strings.EqualFold(local, "git") && (domain == "github.com" || domain == "gitlab.com" || domain == "bitbucket.org") {
		return true
	}
	if strings.EqualFold(local, "noreply") && domain == "github.com" {
		return true
	}
	if allowedEmail[domain] || strings.HasSuffix(domain, ".example") || strings.HasSuffix(domain, ".test") || strings.HasSuffix(domain, ".invalid") {
		return true
	}
	return false
}

func scanLineForPrivacy(prefix string, lineno int, line string) {
	for _, p := range privacyPatterns {
		if p.re.MatchString(line) {
			addErr("%s:%d: posible dato sensible (%s)", prefix, lineno, p.label)
		}
	}
	for _, match := range emailRe.FindAllString(line, -1) {
		m := emailFullRe.FindStringSubmatch(match)
		if m == nil {
			continue
		}
		if !emailAllowed(m[1], m[2]) {
			addErr("%s:%d: correo no permitido", prefix, lineno)
		}
	}
}

func validatePrivacy() {
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(strings.ToLower(d.Name()), ".png") {
			if filepath.ToSlash(rel(path)) != "docs/bpmn/equipo-desarrollo-it.png" {
				validatePNG(path)
			}
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			addErr("%s: no se pudo leer: %v", rel(path), err)
			return nil
		}
		if bytes.IndexByte(data, 0) >= 0 {
			addErr("%s: archivo binario no permitido (solo se admite el PNG validado del BPMN)", rel(path))
			return nil
		}
		for i, line := range strings.Split(string(data), "\n") {
			scanLineForPrivacy(rel(path), i+1, line)
		}
		return nil
	})
}

func validateGitHistory() {
	if _, err := os.Stat(filepath.Join(root, ".git")); err != nil {
		return
	}
	gitBin, err := exec.LookPath("git")
	if err != nil {
		return
	}
	emailCmd := exec.Command(gitBin, "-C", root, "log", "--all", "--format=%ae%n%ce")
	emailOut, err := emailCmd.CombinedOutput()
	if err != nil {
		addErr("historial Git: no se pudo leer la autoría de los commits: %v", err)
		return
	}
	seen := map[string]bool{}
	for _, raw := range strings.Split(string(emailOut), "\n") {
		email := strings.TrimSpace(raw)
		if email == "" || seen[email] {
			continue
		}
		seen[email] = true
		m := emailFullRe.FindStringSubmatch(email)
		if m == nil || !emailAllowed(m[1], m[2]) {
			addErr("historial Git: correo de autor/committer no permitido: %s", email)
		}
	}
	logCmd := exec.Command(gitBin, "-C", root, "log", "--all", "-p", "--no-color")
	logOut, err := logCmd.Output()
	if err != nil {
		addErr("historial Git: no se pudo leer el historial de cambios: %v", err)
		return
	}
	for i, line := range strings.Split(string(logOut), "\n") {
		scanLineForPrivacy("historial Git", i+1, line)
	}
}

func validateWorkflow() {
	path := filepath.Join(root, ".github", "workflows", "ci.yml")
	if _, err := os.Stat(path); err != nil {
		return
	}
	text := readText(path)
	for _, needle := range []string{"contents: read", "persist-credentials: false", "fetch-depth: 0", "go mod verify", "go vet ./..."} {
		if !strings.Contains(text, needle) {
			addErr(".github/workflows/ci.yml: falta configuración esperada %q", needle)
		}
	}
	if regexp.MustCompile(`(?m)^\s*-?\s*uses:\s+\S+@v\d`).MatchString(text) {
		addErr(".github/workflows/ci.yml: las actions deben fijarse por SHA completo, no por tag mayor")
	}
}

func validateRepo() {
	required := []string{
		"README.md",
		"CONTRIBUTING.md",
		"SECURITY.md",
		"LICENSE",
		"go.mod",
		"go.sum",
		".github/workflows/ci.yml",
		"scripts/init-team.sh",
		"tools/validate/main.go",
		"tests/test-install.sh",
		"tests/test-validate.sh",
		"tests/test-bpmn.sh",
		".team/README.md",
		".team/project.md",
		".team/BACKLOG.md",
		".team/requirements/REQ-template.md",
		".team/adr/ADR-template.md",
		".team/qa/T-NNN-qa-template.md",
		"docs/AGENTS-team-snippet.md",
		"docs/bpmn/README.md",
		"docs/bpmn/equipo-desarrollo-it.bpmn",
		"docs/bpmn/equipo-desarrollo-it.svg",
		"docs/bpmn/equipo-desarrollo-it.png",
		"docs/bpmn/gen/main.go",
		"prompts/instalar-equipo.md",
		"prompts/inicializar-equipo.md",
	}
	for _, item := range required {
		requireFile(item)
	}
	initScript := filepath.Join(root, "scripts", "init-team.sh")
	if info, err := os.Stat(initScript); err == nil && info.Mode()&0111 == 0 {
		addErr("scripts/init-team.sh: falta bit ejecutable")
	}
	project := filepath.Join(root, ".team", "project.md")
	if _, err := os.Stat(project); err == nil && !strings.Contains(readText(project), "[COMPLETAR") {
		addErr(".team/project.md: plantilla sin marcadores [COMPLETAR: ...]")
	}
}

func main() {
	rootFlag := flag.String("root", "", "raíz del repositorio a validar (por defecto cwd)")
	flag.Parse()
	if *rootFlag != "" {
		abs, err := filepath.Abs(*rootFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: raíz inválida: %v\n", err)
			os.Exit(1)
		}
		root = abs
	} else {
		cwd, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: no se pudo obtener cwd: %v\n", err)
			os.Exit(1)
		}
		root = cwd
	}
	validateRepo()
	validateWorkflow()
	validateFrontmatter()
	validateFallbackDocs()
	validateMarkdownLinks()
	validateBPMN()
	validatePrivacy()
	validateGitHistory()
	if len(errors_) > 0 {
		fmt.Fprintf(os.Stderr, "FAIL: %d error(es):\n", len(errors_))
		for _, item := range errors_ {
			fmt.Fprintf(os.Stderr, "  - %s\n", item)
		}
		os.Exit(1)
	}
	fmt.Println("OK: validación del repositorio superada")
}
