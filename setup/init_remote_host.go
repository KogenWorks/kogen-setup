package setup

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	initGlobBracketRE  = regexp.MustCompile(`\[[^]]+\]`)
	initURLSchemeRE    = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*://`)
	initSCPTargetRE    = regexp.MustCompile(`^[^/:@\s]+@([^/:\s]+):`)
	initGitSCPSourceRE = regexp.MustCompile(`^(?:[^/:@\s]+@)?(\[[^\]]+\]|[^/:\s]+):`)
)

// initContactsRemoteHost reports whether a part of command runs curl, wget, ping, nc, telnet,
// ssh or literal git network actions against a host that is neither loopback nor a local path. It reads
// only literal command words and literal targets, skipping the transparent literal
// prefixes sudo, env, command and time; anything else names no host.
func initContactsRemoteHost(command string) bool {
	return initContactsRemoteHostWithRemotes(command, nil)
}
func initContactsRemoteHostWithRemotes(command string, remotes map[string]bool) bool {
	outer, _, nested := initScanRemoteSubstitutions(command, false, false, remotes)
	return nested || initPartsContactRemoteHost(initCommandParts(outer), remotes)
}
func initSubstitutionContactsRemoteHost(command string) bool {
	_, _, nested := initScanRemoteSubstitutions(command, false, false, nil)
	return nested
}
func initRemoteCommandName(word string) string {
	if strings.HasPrefix(word, "~") || strings.ContainsAny(word, "'\"\\$`(){}*?") || initGlobBracketRE.MatchString(word) {
		return word
	}
	if i := strings.LastIndexByte(word, '/'); i >= 0 {
		return word[i+1:]
	}
	return word
}
func initPartsContactRemoteHost(parts [][]string, remotes map[string]bool) bool {
	for _, words := range parts {
		env := false
		sudoOptions := false
		for len(words) > 0 {
			word := words[0]
			if env && strings.HasPrefix(word, "-") {
				words = words[1:]
				if word == "--" {
					env = false
				} else if (word == "-u" || word == "--unset" || word == "-C" || word == "--chdir") && len(words) > 0 {
					words = words[1:]
				}
				continue
			}
			if !initAssignmentRE.MatchString(word) {
				word = initRemoteCommandName(word)
			}
			if word == "sudo" || word == "command" || word == "time" {
				env = false
				words = words[1:]
				for len(words) > 0 {
					option := words[0]
					if option == "--" {
						words = words[1:]
						break
					}
					if word == "sudo" && (option == "-u" || option == "-g" || option == "-C" || option == "-h") {
						sudoOptions = true
						words = words[1:]
						if len(words) > 0 {
							words = words[1:]
						}
						continue
					}
					if (word == "sudo" && (option == "-E" || option == "-H" || option == "-n")) || (word != "sudo" && option == "-p") {
						if word == "sudo" {
							sudoOptions = true
						}
						words = words[1:]
						continue
					}
					if strings.HasPrefix(option, "-") {
						env = false
					}
					break
				}
				continue
			}
			if word == "env" {
				env = true
			} else if !initAssignmentRE.MatchString(word) {
				break
			}
			words = words[1:]
		}
		if len(words) == 0 {
			continue
		}
		var args []string
		for _, w := range words[1:] {
			args = append(args, initUnquote(w))
		}
		command := initRemoteCommandName(words[0])
		switch command {
		case "curl", "wget":
			if initAnyRemoteURL(args) {
				return true
			}
		case "git":
			i := 1
			for i < len(words) && strings.HasPrefix(words[i], "-") {
				option := words[i]
				i++
				if (option == "-C" || option == "-c" || option == "--git-dir" || option == "--work-tree") && i < len(words) {
					i++
				}
			}
			if i < len(words) {
				action := words[i]
				if action == "ls-remote" && initAnyRemoteGit(args[i:]) {
					return true
				}
				if action == "fetch" || action == "pull" || action == "clone" {
					source := initGitRepository(action, args[i:])
					if initRemoteGitSource(source) || (sudoOptions && action == "fetch" && source == "origin") || (action == "pull" && !strings.HasPrefix(source, "./") && !strings.HasPrefix(source, "../") && !strings.HasPrefix(source, "/") && !initDynamic(source) && remotes[source]) {
						return true
					}
				}
			}
		case "ping", "nc", "telnet", "ssh":
			if initRemotePositional(command, args) {
				return true
			}
		}
	}
	return false
}

// initScanRemoteSubstitutions discovers literal shell substitutions without expanding
// any word. It masks each completed substitution in the parent so that its text is
// classified only in its own command context. end is the matching close, when wanted.
func initScanRemoteSubstitutions(src string, paren, inSubstitution bool, remotes map[string]bool) (outer string, end int, remote bool) {
	var out strings.Builder
	var quote byte
	var groupDepth int
	wordStart := true
	for i := 0; i < len(src); i++ {
		c := src[i]
		rest := src[i+1:]
		switch {
		case quote == '\'':
			if c == quote {
				quote = 0
			}
		case c == '\\' && len(rest) > 0 && (quote == 0 || strings.ContainsRune("$`\"\\\n", rune(rest[0]))):
			out.WriteString(src[i : i+2])
			if rest[0] != '\n' {
				wordStart = false
			}
			i++
			continue
		case c == '"':
			if quote == '"' {
				quote = 0
			} else {
				quote = '"'
			}
		case quote == 0 && c == '\'':
			quote = c
		case quote == 0 && c == '#' && wordStart:
			n := strings.IndexByte(src[i:], '\n')
			if n < 0 {
				n = len(src) - i
			}
			if !inSubstitution {
				out.WriteString(src[i : i+n])
			}
			i += n - 1
			continue
		case c == '$' && strings.HasPrefix(rest, "$"):
			out.WriteString("$$")
			i++
			wordStart = false
			continue
		case c == '$' && strings.HasPrefix(rest, "("):
			body, n, deeper := initScanRemoteSubstitutions(src[i+2:], true, true, remotes)
			if n < 0 {
				out.WriteString(src[i:])
				return out.String(), -1, remote
			}
			// Arithmetic expansion is not a command, but may contain one.
			remote = remote || deeper || (!strings.HasPrefix(rest, "((") && initPartsContactRemoteHost(initCommandParts(body), remotes))
			out.WriteString("$")
			i += n + 2
			wordStart = false
			continue
		case c == '`':
			if raw, n := initBackquoteBody(rest); n >= 0 {
				body, _, deeper := initScanRemoteSubstitutions(raw, false, true, remotes)
				remote = remote || deeper || initPartsContactRemoteHost(initCommandParts(body), remotes)
				out.WriteString("$")
				i += n + 1
				wordStart = false
				continue
			}
		case quote == 0 && c == '(':
			groupDepth++
		case quote == 0 && c == ')':
			if groupDepth > 0 {
				groupDepth--
			} else if paren {
				return out.String(), i, remote
			}
		}
		out.WriteByte(c)
		wordStart = quote == 0 && strings.ContainsRune(" \t\n;|&()<>", rune(c))
	}
	return out.String(), -1, remote
}
func initBackquoteBody(src string) (string, int) {
	var body strings.Builder
	for i := 0; i < len(src); i++ {
		c := src[i]
		if c == '`' {
			return body.String(), i
		}
		if c == '\\' && i+1 < len(src) && strings.ContainsRune("$`\\\n", rune(src[i+1])) {
			i++
			c = src[i]
			if c == '\n' {
				continue
			}
		}
		body.WriteByte(c)
	}
	return "", -1
}

func initCommandParts(command string) [][]string {
	var parts [][]string
	var words []string
	var word strings.Builder
	var quote rune
	escaped := false
	comment := false
	flushWord := func() {
		if word.Len() > 0 {
			words = append(words, word.String())
			word.Reset()
		}
	}
	flushPart := func() { flushWord(); parts = append(parts, words); words = nil }
	for i, r := range command {
		switch {
		case r == '\n' && comment:
			comment = false
			flushPart()
		case comment:
			word.WriteRune(r)
		case escaped:
			word.WriteRune(r)
			escaped = false
		case r == '\\' && quote != '\'':
			word.WriteRune(r)
			escaped = true
		case quote != 0:
			word.WriteRune(r)
			if r == quote {
				quote = 0
			}
		case r == '\'' || r == '"':
			quote = r
			word.WriteRune(r)
		case r == '#' && word.Len() == 0:
			comment = true
			word.WriteRune(r)
		case r == ';' || r == '&' || r == '|' || r == '\n' || r == '(' || r == ')':
			flushPart()
		case (r == '{' || r == '}') && len(words) == 0 && word.Len() == 0 && (i+1 == len(command) || strings.ContainsRune(" \t\n;|&()", rune(command[i+1]))):
			flushPart()
		case unicode.IsSpace(r):
			flushWord()
		default:
			word.WriteRune(r)
		}
	}
	flushPart()
	return parts
}
func initUnquote(word string) string {
	if len(word) >= 2 && (word[0] == '"' || word[0] == '\'') && word[len(word)-1] == word[0] {
		return word[1 : len(word)-1]
	}
	return word
}
func initLoopbackHost(host string) bool {
	switch strings.ToLower(strings.Trim(host, "[]")) {
	case "localhost", "127.0.0.1", "::1", "0.0.0.0":
		return true
	}
	return false
}

// initDynamic reports text the shell expands, which names no literal host.
func initDynamic(s string) bool { return strings.ContainsAny(s, "$`(){}*?") }

// initRemoteURL reports a URL with a scheme whose host is not loopback and that is not a file URL.
func initRemoteURL(arg string) bool {
	loc := initURLSchemeRE.FindStringIndex(arg)
	if loc == nil || strings.EqualFold(arg[:loc[1]], "file://") {
		return false
	}
	authority := arg[loc[1]:]
	if i := strings.IndexAny(authority, "/?#"); i >= 0 {
		authority = authority[:i]
	}
	if i := strings.LastIndex(authority, "@"); i >= 0 {
		authority = authority[i+1:]
	}
	host := authority
	if strings.HasPrefix(host, "[") {
		if i := strings.Index(host, "]"); i >= 0 {
			host = host[:i+1]
		}
	} else if i := strings.LastIndex(host, ":"); i >= 0 {
		host = host[:i]
	}
	if host == "" || initDynamic(host) {
		return false
	}
	return !initLoopbackHost(host)
}
func initAnyRemoteURL(args []string) bool {
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			_, value, ok := strings.Cut(arg, "=")
			if !ok {
				continue
			}
			arg = initUnquote(value)
		}
		if initRemoteURL(arg) {
			return true
		}
	}
	return false
}
func initAnyRemoteGit(args []string) bool {
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			continue
		}
		if initRemoteURL(arg) {
			return true
		}
		if m := initSCPTargetRE.FindStringSubmatch(arg); m != nil && !initDynamic(m[1]) && !initLoopbackHost(m[1]) {
			return true
		}
	}
	return false
}
func initRemoteGitSource(source string) bool {
	if initURLSchemeRE.MatchString(source) {
		return initRemoteURL(source)
	}
	m := initGitSCPSourceRE.FindStringSubmatch(source)
	return m != nil && !initDynamic(m[1]) && !initLoopbackHost(m[1])
}

// initGitRepository selects the first positional operand, skipping option values.
func initGitRepository(action string, args []string) string {
	longValues := " --depth --deepen --shallow-since --shallow-exclude --upload-pack --server-option --filter --refmap --negotiation-tip "
	var shortValues string
	switch action {
	case "clone":
		longValues += "--jobs --template --reference --reference-if-able --origin --branch --revision --separate-git-dir --ref-format --config --bundle-uri "
		shortValues = "jobuc"
	case "fetch":
		longValues += "--jobs "
		shortValues = "jo"
	case "pull":
		longValues += "--cleanup --strategy --strategy-option "
		shortValues = "sXo"
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			if i+1 < len(args) {
				return args[i+1]
			}
			return ""
		}
		if arg == "-" || !strings.HasPrefix(arg, "-") {
			return arg
		}
		if strings.HasPrefix(arg, "--") {
			if strings.Contains(longValues, " "+arg+" ") {
				i++
			}
			continue
		}
		for j, flag := range arg[1:] {
			if strings.ContainsRune(shortValues, flag) {
				if j+2 == len(arg) {
					i++
				}
				break
			}
		}
	}
	return ""
}

// initRemotePositional checks the first positional argument that is not purely numeric.
func initRemotePositional(command string, args []string) bool {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if command == "ssh" && (strings.HasPrefix(arg, "-J") || strings.HasPrefix(arg, "-o")) {
			jump := ""
			if strings.HasPrefix(arg, "-J") {
				jump = arg[2:]
				if jump == "" && i+1 < len(args) {
					i++
					jump = args[i]
				}
			} else {
				option := initUnquote(arg[2:])
				if option == "" && i+1 < len(args) {
					i++
					option = args[i]
				}
				if j := strings.IndexAny(option, "= \t"); j >= 0 && strings.EqualFold(option[:j], "ProxyJump") {
					jump = strings.TrimLeft(option[j+1:], " \t")
				}
			}
			if strings.EqualFold(jump, "none") {
				continue
			}
			for _, host := range strings.Split(jump, ",") {
				if j := strings.LastIndex(host, "@"); j >= 0 {
					host = host[j+1:]
				}
				if strings.HasPrefix(host, "[") {
					if j := strings.Index(host, "]"); j >= 0 {
						host = host[:j+1]
					}
				} else if j := strings.LastIndex(host, ":"); j >= 0 {
					host = host[:j]
				}
				if host != "" && !strings.Contains(host, "/") && !initDynamic(host) && !initLoopbackHost(host) {
					return true
				}
			}
			continue
		}
		if (command == "ssh" && (arg == "-i" || arg == "-F" || arg == "-l" || arg == "-o" || arg == "-p" || arg == "-b" || arg == "-c" || arg == "-W" || arg == "-L" || arg == "-R" || arg == "-D" || arg == "-S" || arg == "-E")) || (command == "ping" && (arg == "-I" || arg == "-S")) || (command == "nc" && arg == "-s") || (command == "telnet" && arg == "-l") {
			i++
			continue
		}
		if arg == "" || strings.HasPrefix(arg, "-") || strings.Trim(arg, "0123456789") == "" {
			continue
		}
		if i := strings.LastIndex(arg, "@"); i >= 0 {
			arg = arg[i+1:]
		}
		if arg == "" || strings.Contains(arg, "/") || initDynamic(arg) {
			return false
		}
		return !initLoopbackHost(arg)
	}
	return false
}
