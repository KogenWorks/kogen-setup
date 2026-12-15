package setup

import (
	"maps"
	"slices"
)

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
	commandPosition := true
	declaration := false
	single, double := false, false
	type assignment struct {
		name  string
		depth int
		brace int
	}
	var pending []assignment
	var defaultAssignments []assignment
	var unsetAssignments []assignment
	depth := 0
	brace := 0
	var quotes []bool
	var positions []bool
	var declarations []bool
	var sets []map[string]bool
	commandBrace := 0
	var commandBraces []int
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
		if !double && brace == commandBrace && (c == ';' || c == '&' || c == '|' || c == '\n' || c == ')') {
			for len(unsetAssignments) > 0 && unsetAssignments[len(unsetAssignments)-1].depth == depth && unsetAssignments[len(unsetAssignments)-1].brace == brace {
				delete(set, unsetAssignments[len(unsetAssignments)-1].name)
				unsetAssignments = unsetAssignments[:len(unsetAssignments)-1]
			}
		}
		if !double && brace == commandBrace && (c == ';' || c == '&' || c == '|' || c == '\n') {
			commandPosition = true
			declaration = false
		}
		if atBoundary && !double {
			if commandPosition && brace == commandBrace && len(command)-i >= 6 && command[i:i+5] == "unset" && isSpace(command[i+5]) {
				j := i + 5
				for j < len(command) && isSpace(command[j]) && command[j] != '\n' {
					j++
				}
				functionMode := j+2 <= len(command) && command[j:j+2] == "-f" && (j+2 == len(command) || isSpace(command[j+2]) || command[j+2] == ';')
				if j+2 <= len(command) && command[j:j+2] == "-v" && (j+2 == len(command) || isSpace(command[j+2]) || command[j+2] == ';') {
					j += 2
				}
				if !functionMode {
					for j < len(command) && isSpace(command[j]) && command[j] != '\n' {
						j++
					}
					if j+2 <= len(command) && command[j:j+2] == "--" && (j+2 == len(command) || isSpace(command[j+2]) || command[j+2] == ';' || command[j+2] == '&' || command[j+2] == '|' || command[j+2] == ')' || command[j+2] == '<' || command[j+2] == '>') {
						j += 2
					}
					for j < len(command) {
						for j < len(command) && isSpace(command[j]) && command[j] != '\n' {
							j++
						}
						var quote byte
						if j < len(command) && (command[j] == '\'' || command[j] == '"') {
							quote = command[j]
							j++
						}
						n := name(j)
						j += len(n)
						if quote != 0 && j < len(command) && command[j] == quote {
							j++
						} else if quote != 0 {
							break
						}
						if n == "" || j < len(command) && !isSpace(command[j]) && command[j] != ';' && command[j] != '&' && command[j] != '|' && command[j] != ')' && command[j] != '<' && command[j] != '>' {
							break
						}
						unsetAssignments = append(unsetAssignments, assignment{n, depth, brace})
					}
				}
			}
			if n := name(i); n != "" && i+len(n) < len(command) && command[i+len(n)] == '=' {
				if brace == commandBrace && (commandPosition || declaration) {
					pending = append(pending, assignment{n, depth, brace})
				}
			} else if n == "for" && commandPosition && brace == commandBrace && i+3 < len(command) && isSpace(command[i+3]) {
				j := i + 3
				for j < len(command) && isSpace(command[j]) {
					j++
				}
				if v := name(j); v != "" {
					set[v] = true
				}
			}
			if !boundary && brace == commandBrace {
				n := name(i)
				if n == "" || i+len(n) >= len(command) || command[i+len(n)] != '=' {
					keyword := commandPosition && i+len(n) < len(command) && isSpace(command[i+len(n)])
					switch n {
					case "if", "then", "elif", "else", "while", "until", "do":
					default:
						keyword = false
					}
					if commandPosition && i+len(n) < len(command) && (isSpace(command[i+len(n)]) || command[i+len(n)] == ';' || command[i+len(n)] == '&' || command[i+len(n)] == '|' || command[i+len(n)] == ')') {
						switch n {
						case "export", "readonly", "local", "typeset", "declare":
							declaration = true
						}
					}
					commandPosition = keyword || commandPosition && (c == '{' || c == '!') && i+1 < len(command) && isSpace(command[i+1])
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
			sets = append(sets, set)
			set = maps.Clone(set)
			positions = append(positions, commandPosition)
			declarations = append(declarations, declaration)
			declaration = false
			commandBraces = append(commandBraces, commandBrace)
			commandBrace = brace
			commandPosition = true
			depth++
			quotes = append(quotes, double)
			double = false
		case c == ')' && !double && depth > 0:
			set = sets[len(sets)-1]
			sets = sets[:len(sets)-1]
			commandPosition = positions[len(positions)-1]
			positions = positions[:len(positions)-1]
			declaration = declarations[len(declarations)-1]
			declarations = declarations[:len(declarations)-1]
			commandBrace = commandBraces[len(commandBraces)-1]
			commandBraces = commandBraces[:len(commandBraces)-1]
			depth--
			double = quotes[len(quotes)-1]
			quotes = quotes[:len(quotes)-1]
		case c == '}' && brace > commandBrace:
			if len(defaultAssignments) > 0 && defaultAssignments[len(defaultAssignments)-1].brace == brace && defaultAssignments[len(defaultAssignments)-1].depth == depth {
				set[defaultAssignments[len(defaultAssignments)-1].name] = true
				defaultAssignments = defaultAssignments[:len(defaultAssignments)-1]
			}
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
				} else if n != "" && (rest[0] == '=' || len(rest) > 1 && rest[0] == ':' && rest[1] == '=') {
					defaultAssignments = append(defaultAssignments, assignment{n, depth, brace})
				}
			}
		}
	}
	return unset
}
