package setup

import (
	"regexp"
	"sort"
	"strings"
)

var credentialName = regexp.MustCompile(`(?i)(^|[^a-z0-9])(token|secret|password|passwd|api[-_]?key|authorization|bearer)([^a-z0-9]|$)`)
var authTokenName = regexp.MustCompile(`(?i)(^|[^a-z0-9])_?authtoken$`)
var credentialURL = regexp.MustCompile(`(?i)[a-z][a-z0-9+.-]*://[^\s/@:]*:([^\s/@]+)@[^\s/]+`)
var environmentValue = regexp.MustCompile(`^\$(?:[a-zA-Z_][a-zA-Z0-9_]*|\{[a-zA-Z_][a-zA-Z0-9_]*\})$`)

type credentialSpan struct{ start, end int }

// initCredentialLiteral finds values while retaining their original shell syntax.
func initCredentialLiteral(command string) (string, bool) {
	var spans []credentialSpan
	add := func(start, end int) {
		for start < end && (command[start] == '\'' || command[start] == '"') {
			start++
		}
		for end > start && (command[end-1] == '\'' || command[end-1] == '"') {
			end--
		}
		if start < end && !environmentValue.MatchString(command[start:end]) {
			spans = append(spans, credentialSpan{start, end})
		}
	}
	for _, m := range credentialURL.FindAllStringSubmatchIndex(command, -1) {
		add(m[2], m[3])
	}
	// Shell words retain their offsets; quotes group spaces but remain in the word.
	var words []credentialSpan
	for i := 0; i < len(command); {
		if strings.ContainsRune(" \t\r\n;|&()", rune(command[i])) {
			i++
			continue
		}
		start := i
		var quote byte
		for i < len(command) {
			c := command[i]
			if c == '\\' && quote != '\'' && i+1 < len(command) {
				i += 2
				continue
			}
			if quote != 0 {
				if c == quote {
					quote = 0
				}
				i++
				continue
			}
			if c == '\'' || c == '"' {
				quote = c
				i++
				continue
			}
			if strings.ContainsRune(" \t\r\n;|&()", rune(c)) {
				break
			}
			i++
		}
		words = append(words, credentialSpan{start, i})
	}
	isName := func(s string) bool { return credentialName.MatchString(s) || authTokenName.MatchString(s) }
	curl, atStart := false, true
	wrapper, operand := "", false
	options := true
	userValue := -1
	for i, w := range words {
		text := command[w.start:w.end]
		trimmed := strings.Trim(text, "\"'")
		if i > 0 && strings.ContainsAny(command[words[i-1].end:w.start], ";|&\n\r()") {
			curl, atStart = false, true
			wrapper, operand, options = "", false, true
		}
		if atStart {
			if operand {
				operand = false
			} else if wrapper != "" && options && trimmed == "--" {
				options = false
			} else if wrapper == "env" && options && trimmed == "-" {
			} else if wrapper != "" && options && strings.HasPrefix(trimmed, "-") && trimmed != "-" {
				if strings.HasPrefix(trimmed, "--") {
					flag, _, attached := strings.Cut(trimmed, "=")
					switch wrapper {
					case "env":
						if flag == "--help" || flag == "--version" {
							atStart = false
						}
						operand = !attached && (flag == "--unset" || flag == "--chdir" || flag == "--split-string" || flag == "--argv0" || flag == "--file")
					case "sudo":
						if flag == "--validate" || flag == "--list" || flag == "--remove-timestamp" || flag == "--help" || flag == "--version" || flag == "--edit" {
							atStart = false
						}
						switch flag {
						case "--user", "--group", "--host", "--prompt", "--close-from", "--command-timeout", "--chroot", "--chdir", "--role", "--type", "--auth-type", "--other-user":
							operand = !attached
						}
					case "command":
						atStart = false
					}
				} else {
					for j := 1; j < len(trimmed); j++ {
						c := trimmed[j]
						if (wrapper == "command" && (c == 'v' || c == 'V')) || (wrapper == "sudo" && strings.ContainsRune("vlKVe", rune(c))) || (wrapper == "env" && strings.ContainsRune("hV", rune(c))) {
							atStart = false
							break
						}
						if (wrapper == "env" && strings.ContainsRune("uCSaf", rune(c))) || (wrapper == "sudo" && strings.ContainsRune("ughpCTRDrtaU", rune(c))) || (wrapper == "exec" && c == 'a') {
							operand = j == len(trimmed)-1
							break
						}
					}
				}
			} else if (wrapper != "" && wrapper != "env" && wrapper != "sudo") || !initAssignmentRE.MatchString(trimmed) {
				name := trimmed[strings.LastIndexByte(trimmed, '/')+1:]
				if name == "env" || name == "command" || name == "sudo" || name == "exec" {
					wrapper, options = name, true
				} else {
					curl, atStart = name == "curl", false
				}
			}
		}
		headerOption := -1
		blockedHeader := false
		if curl {
			start := -1
			if i == userValue {
				start = w.start
			} else if trimmed == "--" {
				curl = false
			} else if trimmed == "--user" || trimmed == "--proxy-user" {
				if i+1 < len(words) && !strings.ContainsAny(command[w.end:words[i+1].start], ";|&\n\r()") {
					userValue = i + 1
				}
				continue
			} else if strings.HasPrefix(trimmed, "--user=") || strings.HasPrefix(trimmed, "--proxy-user=") {
				start = w.start + strings.IndexByte(text, '=') + 1
			} else if strings.HasPrefix(trimmed, "-") && !strings.HasPrefix(trimmed, "--") {
				for j := 1; j < len(trimmed); j++ {
					c := trimmed[j]
					if c == '\'' || c == '"' {
						continue
					}
					if c == 'H' {
						headerOption = strings.Index(text, trimmed) + j
						break
					}
					if c == 'u' || c == 'U' {
						if strings.Trim(trimmed[j+1:], "\"'") == "" {
							if i+1 < len(words) && !strings.ContainsAny(command[w.end:words[i+1].start], ";|&\n\r()") {
								userValue = i + 1
							}
						} else {
							start = w.start + strings.Index(text, trimmed) + j + 1
						}
						break
					}
					if !strings.ContainsRune("aqfGgI0k46jlLMn:NZ#pJORSis231BvV", rune(c)) {
						blockedHeader = strings.Contains(trimmed[j+1:], "H") && strings.Contains(trimmed[j+1:], ":")
						break
					}
				}
			}
			if start >= 0 {
				if colon := strings.IndexByte(command[start:w.end], ':'); colon >= 0 {
					add(start+colon+1, w.end)
				}
			}
		}
		if environmentValue.MatchString(trimmed) {
			continue
		}
		header := trimmed
		headerStart := strings.Index(text, trimmed)
		escapedSpaces := false
		attachedHeader := false
		if headerOption >= 0 && headerOption+1 < len(text) && text[headerOption+1] != '=' && text[headerOption+1] != '\'' && text[headerOption+1] != '"' && strings.Contains(text[headerOption+1:], ":") && !strings.Contains(strings.SplitN(text[headerOption+1:], ":", 2)[0], "=") {
			headerStart = headerOption + 1
			header = text[headerStart:]
			escapedSpaces = true
			attachedHeader = true
		}
		if headerOption >= 0 && headerOption+1 < len(text) && (text[headerOption+1] == '\'' || text[headerOption+1] == '"') && (strings.EqualFold(strings.SplitN(text[headerOption+2:], ":", 2)[0], "Authorization") || strings.EqualFold(strings.SplitN(text[headerOption+2:], ":", 2)[0], "Proxy-Authorization")) {
			headerStart = headerOption + 2
			header = strings.TrimRight(text[headerStart:], "\"'")
		}
		if eq := strings.IndexByte(text, '='); eq >= 0 && eq+1 < len(text) && !attachedHeader {
			quoted := text[eq+1] == '\'' || text[eq+1] == '"'
			proxyUnquoted := text[:eq] == "--proxy-header" && !quoted
			escapedSpaces = proxyUnquoted
			if text[:eq] == "--header" || text[:eq] == "-H" || proxyUnquoted || (strings.HasPrefix(text, "--") && quoted) {
				headerStart = eq + 1
				if quoted {
					headerStart++
				}
				header = strings.TrimRight(text[headerStart:], "\"'")
			}
		}
		// A quoted HTTP header is a single shell word. A name containing "=" is
		// an assignment or flag whose whole value follows the "=".
		if colon := strings.Index(header, ":"); !blockedHeader && colon >= 0 && !strings.Contains(header[:colon], "=") && isName(header[:colon]) {
			if curl && (strings.EqualFold(header[:colon], "Authorization") || strings.EqualFold(header[:colon], "Proxy-Authorization")) && (strings.HasPrefix(text, "--header=") || strings.HasPrefix(text, "-H=")) && headerStart > 0 && text[headerStart-1] == '=' {
				escapedSpaces = true
			}
			offset := headerStart + colon + 1
			for offset < len(text) {
				if escapedSpaces && text[offset] == '\\' && offset+1 < len(text) && (text[offset+1] == ' ' || text[offset+1] == '\t') {
					offset += 2
				} else if text[offset] == ' ' || text[offset] == '\t' {
					offset++
				} else {
					break
				}
			}
			if strings.EqualFold(header[:colon], "Authorization") || strings.EqualFold(header[:colon], "Proxy-Authorization") {
				end := offset
				for end < len(text) && text[end] != ' ' && text[end] != '\t' {
					if escapedSpaces && text[end] == '\\' && end+1 < len(text) && (text[end+1] == ' ' || text[end+1] == '\t') {
						break
					}
					end++
				}
				if end < len(text) && (strings.EqualFold(text[offset:end], "Basic") || strings.EqualFold(text[offset:end], "Token") || strings.EqualFold(text[offset:end], "Bearer")) {
					offset = end
					for offset < len(text) {
						if escapedSpaces && text[offset] == '\\' && offset+1 < len(text) && (text[offset+1] == ' ' || text[offset+1] == '\t') {
							offset += 2
						} else if text[offset] == ' ' || text[offset] == '\t' {
							offset++
						} else {
							break
						}
					}
				}
			} else if strings.HasPrefix(strings.ToLower(text[offset:]), "bearer ") {
				offset += len("bearer ")
			}
			end := len(text)
			for end > offset && (text[end-1] == '\'' || text[end-1] == '"') {
				end--
			}
			for end > offset && (text[end-1] == ' ' || text[end-1] == '\t') {
				end--
				if attachedHeader && end > offset && text[end-1] == '\\' {
					end--
				}
			}
			add(w.start+offset, w.start+end)
			continue
		}
		if attachedHeader {
			continue
		}
		if eq := strings.IndexByte(text, '='); eq >= 0 {
			if isName(strings.Trim(text[:eq], "\"'")) {
				add(w.start+eq+1, w.end)
			}
		} else if !blockedHeader && isName(trimmed) && i+1 < len(words) {
			next := words[i+1]
			// A separator ends a command, not a name/value pair.
			if !strings.ContainsAny(command[w.end:next.start], ";|&\n\r()") {
				add(next.start, next.end)
			}
		}
	}
	if len(spans) == 0 {
		return command, false
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].start < spans[j].start })
	var b strings.Builder
	end := 0
	for _, s := range spans {
		if s.start < end {
			continue
		}
		b.WriteString(command[end:s.start])
		b.WriteString("***")
		end = s.end
	}
	b.WriteString(command[end:])
	return b.String(), true
}
