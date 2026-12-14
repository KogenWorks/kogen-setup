package setup

import "slices"

// initUnsetVariables returns the variables command references that are neither set in env,
// assigned earlier in the command, one of the shell's own, nor given a default, once each in
// the order of their first refused reference. It scans the text without running it.
func initUnsetVariables(command string, env []string) []string {
	set := map[string]bool{}
	for _, entry := range env {
		name := entry
		for i := 0; i < len(entry); i++ {
			if entry[i] == '=' {
				name = entry[:i]
				break
			}
		}
		set[name] = true
	}
	var unset []string
	refuse := func(name string) {
		if name == "" || set[name] || slices.Contains(unset, name) {
			return
		}
		switch name {
		case "HOME", "PWD", "PATH", "USER":
			return
		}
		unset = append(unset, name)
	}
	name := func(at int) string {
		end := at
		for end < len(command) {
			c := command[end]
			if c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || end > at && c >= '0' && c <= '9' {
				end++
				continue
			}
			break
		}
		return command[at:end]
	}
	isSpace := func(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f' }
	boundary := true
	single, double := false, false
	type assignment struct {
		name  string
		depth int
		brace int
	}
	var pending []assignment
	depth := 0
	brace := 0
	var quotes []bool
	for i := 0; i < len(command); i++ {
		c := command[i]
		if single {
			if c == '\'' {
				single = false
			}
			boundary = false
			continue
		}
		atBoundary := boundary
		boundary = isSpace(c) || c == ';' || c == '&' || c == '|' || c == '(' || c == ')'
		if !double && boundary && !(c == '(' && i > 0 && command[i-1] == '$') {
			for len(pending) > 0 && pending[len(pending)-1].depth == depth && pending[len(pending)-1].brace == brace {
				set[pending[len(pending)-1].name] = true
				pending = pending[:len(pending)-1]
			}
		}
		if atBoundary && !double && c == '#' {
			// An unquoted word-initial # starts a comment that runs to the next newline.
			for i+1 < len(command) && command[i+1] != '\n' {
				i++
			}
			continue
		}
		if atBoundary && !double {
			if n := name(i); n != "" && i+len(n) < len(command) && command[i+len(n)] == '=' {
				pending = append(pending, assignment{n, depth, brace})
			} else if n == "for" && i+3 < len(command) && isSpace(command[i+3]) {
				j := i + 3
				for j < len(command) && isSpace(command[j]) {
					j++
				}
				if v := name(j); v != "" {
					set[v] = true
				}
			}
		}
		switch {
		case c == '\\':
			i++
		case c == '\'' && !double:
			single = true
		case c == '"':
			double = !double
		case c == '(' && (!double || i > 0 && command[i-1] == '$'):
			depth++
			quotes = append(quotes, double)
			double = false
		case c == ')' && !double && depth > 0:
			depth--
			double = quotes[len(quotes)-1]
			quotes = quotes[:len(quotes)-1]
		case c == '}' && brace > 0:
			brace--
		case c == '$' && i+1 < len(command):
			if n := name(i + 1); n != "" {
				refuse(n)
			} else if command[i+1] == '{' {
				brace++
				start := i + 2
				if start+1 < len(command) && command[start] == '#' && command[start+1] != '}' {
					start++
				}
				n := name(start)
				rest := command[start+len(n):]
				defaulted := len(rest) > 0 && (rest[0] == '-' || rest[0] == '=' || rest[0] == '+' ||
					len(rest) > 1 && rest[0] == ':' && (rest[1] == '-' || rest[1] == '=' || rest[1] == '+'))
				if !defaulted {
					refuse(n)
				}
			}
		}
	}
	return unset
}
