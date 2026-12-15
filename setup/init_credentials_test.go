package setup

import (
	"reflect"
	"testing"
)

func TestValidateCredentials(t *testing.T) {
	cases := []struct{ command, redacted string }{
		{"npm config set //registry.invalid/:_authToken=abc123def", "npm config set //registry.invalid/:_authToken=***"},
		{`curl -H "Authorization: Bearer abc123" https://api.invalid/health`, `curl -H "Authorization: Bearer ***" https://api.invalid/health`},
		{"git clone https://bot:hunter2@git.invalid/x.git deps/x", "git clone https://bot:***@git.invalid/x.git deps/x"},
		{"NAME_TOKEN=abc tool --password 'hunter2'", "NAME_TOKEN=*** tool --password '***'"},
		{"tool --token=abc\ntool --secret def", "tool --token=***\ntool --secret ***"},
		{"tool;tool --api-key abc", "tool;tool --api-key ***"},
		{`tool --password "abc\" def"`, `tool --password "***"`},
		{"tool --password=abc:def", "tool --password=***"},
		{"NAME_TOKEN=user:pass", "NAME_TOKEN=***"},
		{"NAME_TOKEN=user:pass tool", "NAME_TOKEN=*** tool"},
		{"tool --password='abc:def'", "tool --password='***'"},
		{"API_KEY=a:b:c make test", "API_KEY=*** make test"},
		{`curl -H "Authorization: Bearer abc:def" https://api.invalid/health`, `curl -H "Authorization: Bearer ***" https://api.invalid/health`},
		{`curl -H "Authorization: Bearer a=b" https://api.invalid/health`, `curl -H "Authorization: Bearer ***" https://api.invalid/health`},
		{"tool --token abc:def", "tool --token ***"},
	}
	for _, role := range []string{"setup", "fix", "checks"} {
		for _, tc := range cases {
			args := map[string]any{role: []any{tc.command}}
			label := role
			if role == "checks" {
				args[role] = initCheckList("test", tc.command)
				label = "check"
			}
			proposal, problems := Validate(args, InitContext{})
			want := []string{label + " command " + tc.redacted + " contains a credential literal; read it from the environment instead"}
			if !reflect.DeepEqual(problems, want) || !reflect.DeepEqual(proposal, InitProposal{}) {
				t.Errorf("%s %q: %#v %#v", role, tc.command, problems, proposal)
			}
		}
	}
	for _, cmd := range []string{"npm config set //registry.invalid/:_authToken=$NPM_TOKEN", "API_KEY= make build", "npm run build", "tool --token=${API_KEY}", `tool --password "$NPM_TOKEN"`, "tool abc123def"} {
		if _, p := Validate(map[string]any{"fix": []any{cmd}}, InitContext{}); len(p) != 0 {
			t.Errorf("%q: %v", cmd, p)
		}
	}
}

func TestInitCredentialLiteralEmptyUsernameURL(t *testing.T) {
	cases := []struct {
		name, command, output string
		found                 bool
	}{
		{"redis literal", "redis-cli -u redis://:s3cr3tPass@localhost:6379 PING", "redis-cli -u redis://:***@localhost:6379 PING", true},
		{"https literal", "curl https://:tok123@example.com/api", "curl https://:***@example.com/api", true},
		{"redis environment", "redis-cli -u redis://:$REDIS_PASS@localhost:6379 PING", "redis-cli -u redis://:$REDIS_PASS@localhost:6379 PING", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output, found := initCredentialLiteral(tc.command)
			if output != tc.output || found != tc.found {
				t.Errorf("got (%q, %t), want (%q, %t)", output, found, tc.output, tc.found)
			}
		})
	}
}

func TestInitCredentialLiteralAuthorization(t *testing.T) {
	cases := []struct {
		name, command, output string
		found                 bool
	}{
		{"attached mixed equals", `curl -H"aUtHoRiZaTiOn: bEaReR abc=def" next`, `curl -H"aUtHoRiZaTiOn: bEaReR ***" next`, true},
		{"attached environment", `curl -H"Authorization: Bearer $TOKEN"`, `curl -H"Authorization: Bearer $TOKEN"`, false},
		{"attached empty", `curl -H"Authorization: Bearer "`, `curl -H"Authorization: Bearer "`, false},
		{"attached basic", `curl -H"Authorization: Basic dXNlcjpwYXNz" https://example.com`, `curl -H"Authorization: Basic ***" https://example.com`, true},
		{"attached token", `curl -H'Authorization: Token s3cr3t' https://example.com`, `curl -H'Authorization: Token ***' https://example.com`, true},
		{"attached proxy basic", `curl -H'Proxy-Authorization: Basic dXNlcjpwYXNz' https://example.com`, `curl -H'Proxy-Authorization: Basic ***' https://example.com`, true},
		{"basic env", `curl -H "Authorization: Basic $BASIC_TOKEN" https://example.com`, `curl -H "Authorization: Basic $BASIC_TOKEN" https://example.com`, false},
		{"token env", `curl -H "Authorization: Token $API_TOKEN" https://example.com`, `curl -H "Authorization: Token $API_TOKEN" https://example.com`, false},
		{"bearer env", `curl -H "Authorization: Bearer   $API_TOKEN" https://example.com`, `curl -H "Authorization: Bearer   $API_TOKEN" https://example.com`, false},
		{"basic braced", "curl -H \"Authorization: bAsIc\t${BASIC_TOKEN}\" https://example.com", "curl -H \"Authorization: bAsIc\t${BASIC_TOKEN}\" https://example.com", false},
		{"token braced", "curl -H \"Authorization: tOkEn \t ${API_TOKEN}\" https://example.com", "curl -H \"Authorization: tOkEn \t ${API_TOKEN}\" https://example.com", false},
		{"bearer braced", "curl -H \"Authorization: bEaReR\t${API_TOKEN}\" https://example.com", "curl -H \"Authorization: bEaReR\t${API_TOKEN}\" https://example.com", false},
		{"basic literal", `curl -H "Authorization: Basic abc123" https://example.com`, `curl -H "Authorization: Basic ***" https://example.com`, true},
		{"token literal", "curl -H \"Authorization: tOkEn\t abc123\" https://example.com", "curl -H \"Authorization: tOkEn\t ***\" https://example.com", true},
		{"bearer literal", "curl -H \"Authorization: bEaReR\t abc123\" https://example.com", "curl -H \"Authorization: bEaReR\t ***\" https://example.com", true},
		{"proxy basic env", `curl -H "Proxy-Authorization: Basic $PROXY_CREDS" https://example.com`, `curl -H "Proxy-Authorization: Basic $PROXY_CREDS" https://example.com`, false},
		{"proxy token env", `curl -H "Proxy-Authorization: Token $PROXY_CREDS" https://example.com`, `curl -H "Proxy-Authorization: Token $PROXY_CREDS" https://example.com`, false},
		{"proxy bearer env", `curl -H "Proxy-Authorization: Bearer $PROXY_CREDS" https://example.com`, `curl -H "Proxy-Authorization: Bearer $PROXY_CREDS" https://example.com`, false},
		{"proxy mixed braced", "curl -H \"pRoXy-AuThOrIzAtIoN: bEaReR\t ${PROXY_CREDS}\" https://example.com", "curl -H \"pRoXy-AuThOrIzAtIoN: bEaReR\t ${PROXY_CREDS}\" https://example.com", false},
		{"proxy basic literal", `curl -H "Proxy-Authorization: Basic dXNlcjpwYXNz" https://example.com`, `curl -H "Proxy-Authorization: Basic ***" https://example.com`, true},
		{"proxy bearer literal", `curl -H "Proxy-Authorization: Bearer dXNlcjpwYXNz" https://example.com`, `curl -H "Proxy-Authorization: Bearer ***" https://example.com`, true},
		{"proxy token literal", "curl -H \"pRoXy-AuThOrIzAtIoN: tOkEn\t dXNlcjpwYXNz\" https://example.com", "curl -H \"pRoXy-AuThOrIzAtIoN: tOkEn\t ***\" https://example.com", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output, found := initCredentialLiteral(tc.command)
			if output != tc.output || found != tc.found {
				t.Errorf("got (%q, %t), want (%q, %t)", output, found, tc.output, tc.found)
			}
		})
	}
}

func TestInitCredentialLiteralParens(t *testing.T) {
	cases := []struct {
		name, command, output string
		found                 bool
	}{
		{"empty", "", "", false},
		{"parentheses separate name and following word", "echo $(echo token) harmless", "echo $(echo token) harmless", false},
		{"opening parenthesis separates name and word", "echo token(foo)", "echo token(foo)", false},
		{"escaped parentheses stay in value", `TOKEN=sec\(ret\)`, `TOKEN=***`, true},
		{"separate literal within subshell", "(tool --token secret)", "(tool --token ***)", true},
		{"subshell environment", "(export TOKEN=$API_TOKEN)", "(export TOKEN=$API_TOKEN)", false},
		{"substitution environment", "echo $(API_KEY=$MY_KEY)", "echo $(API_KEY=$MY_KEY)", false},
		{"subshell literal", "(TOKEN=secret123)", "(TOKEN=***)", true},
		{"substitution literal", "echo $(API_KEY=secret123)", "echo $(API_KEY=***)", true},
		{"attached substitution literal", "result=$(API_KEY=secret123)", "result=$(API_KEY=***)", true},
		{"double quoted literal", `TOKEN="sec(ret)"`, `TOKEN="***"`, true},
		{"single quoted literal", `TOKEN='sec(ret)'`, `TOKEN='***'`, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output, found := initCredentialLiteral(tc.command)
			if output != tc.output || found != tc.found {
				t.Errorf("got (%q, %t), want (%q, %t)", output, found, tc.output, tc.found)
			}
		})
	}
}

func TestInitCredentialLiteralWrappedCurl(t *testing.T) {
	cases := []struct {
		name, command, output string
		found                 bool
	}{
		{"env", "env curl -u alice:secret123 https://example.com", "env curl -u alice:*** https://example.com", true},
		{"env assignment", "env FOO=bar /usr/bin/curl --user alice:secret123", "env FOO=bar /usr/bin/curl --user alice:***", true},
		{"command", "command curl -U proxy:proxypass", "command curl -U proxy:***", true},
		{"sudo", "sudo curl --proxy-user proxy:proxypass", "sudo curl --proxy-user proxy:***", true},
		{"env flags", "/usr/bin/env -i -u FOO -- FOO=bar /usr/bin/curl -ualice:secret123", "/usr/bin/env -i -u FOO -- FOO=bar /usr/bin/curl -ualice:***", true},
		{"command flags", "command -p -- /usr/bin/curl -Uproxy:proxypass", "command -p -- /usr/bin/curl -Uproxy:***", true},
		{"sudo flags", `/usr/bin/sudo -n -u alice -- curl --user="alice:secret123"`, `/usr/bin/sudo -n -u alice -- curl --user="alice:***"`, true},
		{"sudo equals", "sudo --user=alice /usr/bin/curl --proxy-user=proxy:proxypass", "sudo --user=alice /usr/bin/curl --proxy-user=proxy:***", true},
		{"env variable", "env curl -u alice:$PASS", "env curl -u alice:$PASS", false},
		{"env braced", `env FOO=bar /usr/bin/curl --user "alice:${PASS}"`, `env FOO=bar /usr/bin/curl --user "alice:${PASS}"`, false},
		{"command variable", "command -p curl -Uproxy:$PASS", "command -p curl -Uproxy:$PASS", false},
		{"sudo variable", "sudo -n curl --proxy-user=proxy:${PASS}", "sudo -n curl --proxy-user=proxy:${PASS}", false},
		{"curl boundary", "env curl -- -ualice:secret123", "env curl -- -ualice:secret123", false},
		{"env operand", "env -u curl tool -U proxy:proxypass", "env -u curl tool -U proxy:proxypass", false},
		{"non curl", "command echo curl -u alice:secret123", "command echo curl -u alice:secret123", false},
		{"sudo operand", "sudo -u curl tool -u alice:secret123", "sudo -u curl tool -u alice:secret123", false},
		{"lookup", "command -v curl -u alice:secret123", "command -v curl -u alice:secret123", false},
		{"sudo host operand", "sudo -h curl tool -u alice:secret", "sudo -h curl tool -u alice:secret", false},
		{"combined operand", "sudo -nu curl tool -u alice:secret", "sudo -nu curl tool -u alice:secret", false},
		{"combined invoking", "sudo -nu alice curl -u bob:secret", "sudo -nu alice curl -u bob:***", true},
		{"env argv operand", "env -a curl tool -u alice:secret", "env -a curl tool -u alice:secret", false},
		{"env file operand", "env --file curl tool -u alice:secret", "env --file curl tool -u alice:secret", false},
		{"env dash", "env - curl -u alice:secret", "env - curl -u alice:***", true},
		{"sudo reset timestamp", "sudo -k curl -u alice:secret", "sudo -k curl -u alice:***", true},
		{"sudo combined lookup", "sudo -nl curl -u alice:secret", "sudo -nl curl -u alice:secret", false},
		{"command assignment argument", "command FOO=bar curl -u alice:secret", "command FOO=bar curl -u alice:secret", false},
		{"case wrapper", "Env curl -u alice:secret", "Env curl -u alice:secret", false},
		{"wrapped empty password", "env curl -u alice:", "env curl -u alice:", false},
		{"wrapped multiple colons", "env curl -u alice:one:two", "env curl -u alice:***", true},
		{"boundary", "env curl -u alice:secret123; tool -u alice:secret123", "env curl -u alice:***; tool -u alice:secret123", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output, found := initCredentialLiteral(tc.command)
			if output != tc.output || found != tc.found {
				t.Errorf("got (%q, %t), want (%q, %t)", output, found, tc.output, tc.found)
			}
		})
	}
}

func TestInitCredentialLiteralBundledCurl(t *testing.T) {
	cases := []struct {
		name, command, output string
		found                 bool
	}{
		{"basic separate", "curl -su alice:topsecret https://example.com", "curl -su alice:*** https://example.com", true},
		{"multiple switches", "curl -fsSLu alice:topsecret https://example.com", "curl -fsSLu alice:*** https://example.com", true},
		{"proxy separate", "curl -sU proxyuser:proxypass https://example.com", "curl -sU proxyuser:*** https://example.com", true},
		{"basic attached", "curl -sualice:topsecret https://example.com", "curl -sualice:*** https://example.com", true},
		{"proxy attached", "curl -sUproxy:pass", "curl -sUproxy:***", true},
		{"end options", "curl -- -su alice:topsecret -sUproxy:pass", "curl -- -su alice:topsecret -sUproxy:pass", false},
		{"quoted switch attached", `curl -s'u'alice:secret`, `curl -s'u'alice:***`, true},
		{"quoted switch separate", `curl -s'u' alice:secret`, `curl -s'u' alice:***`, true},
		{"quoted value", `curl -su"alice:one:two"`, `curl -su"alice:***"`, true},
		{"empty password", `curl -sualice:`, `curl -sualice:`, false},
		{"separator", `curl -su; echo alice:secret`, `curl -su; echo alice:secret`, false},
		{"other rule after boundary", `curl -- -sualice:pass https://bob:pass@example.com`, `curl -- -sualice:pass https://bob:***@example.com`, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output, found := initCredentialLiteral(tc.command)
			if output != tc.output || found != tc.found {
				t.Errorf("got (%q, %t), want (%q, %t)", output, found, tc.output, tc.found)
			}
		})
	}
}
