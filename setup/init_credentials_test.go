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
