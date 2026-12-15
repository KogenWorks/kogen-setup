package setup

import "testing"

func TestInitCredentialLiteralHeaderEquals(t *testing.T) {
	cases := []struct {
		name, command, output string
		found                 bool
	}{
		{"proxy empty", `curl --proxy-header=Authorization:`, `curl --proxy-header=Authorization:`, false},
		{"proxy spaced scheme", `curl --proxy-header=Authorization:\ Bearer\ secret next`, `curl --proxy-header=Authorization:\ Bearer\ *** next`, true},
		{"proxy spaced environment", `curl --proxy-header=Authorization:\ $TOKEN`, `curl --proxy-header=Authorization:\ $TOKEN`, false},
		{"proxy spaced scheme environment", `curl --proxy-header=Authorization:\ Bearer\ ${TOKEN}`, `curl --proxy-header=Authorization:\ Bearer\ ${TOKEN}`, false},
		{"proxy environment and literal", `curl --proxy-header=Authorization:$TOKEN --password=secret`, `curl --proxy-header=Authorization:$TOKEN --password=***`, true},
		{"proxy literal", `curl --proxy-header=Proxy-Authorization:secret https://example.com`, `curl --proxy-header=Proxy-Authorization:*** https://example.com`, true},
		{"proxy bearer", `curl --proxy-header=Authorization:Bearer\ secret https://example.com`, `curl --proxy-header=Authorization:Bearer\ *** https://example.com`, true},
		{"proxy basic", `curl --proxy-header=Proxy-Authorization:Basic\ secret https://example.com`, `curl --proxy-header=Proxy-Authorization:Basic\ *** https://example.com`, true},
		{"proxy token", `curl --proxy-header=Proxy-Authorization:Token\ secret https://example.com`, `curl --proxy-header=Proxy-Authorization:Token\ *** https://example.com`, true},
		{"proxy environment", `curl --proxy-header=Proxy-Authorization:$TOKEN https://example.com`, `curl --proxy-header=Proxy-Authorization:$TOKEN https://example.com`, false},
		{"proxy scheme environment", `curl --proxy-header=Authorization:Bearer\ ${TOKEN} https://example.com`, `curl --proxy-header=Authorization:Bearer\ ${TOKEN} https://example.com`, false},
		{"proxy mixed case", `curl --proxy-header=pRoXy-AuThOrIzAtIoN:bEaReR\ secret`, `curl --proxy-header=pRoXy-AuThOrIzAtIoN:bEaReR\ ***`, true},
		{"proxy api key", `curl --proxy-header=X-Api-Key:secret`, `curl --proxy-header=X-Api-Key:***`, true},
		{"bearer", `curl --header="Authorization: Bearer s3cret" https://example.com`, `curl --header="Authorization: Bearer ***" https://example.com`, true},
		{"api key", `curl --header='X-API-Key: s3cret' https://example.com`, `curl --header='X-API-Key: ***' https://example.com`, true},
		{"basic", `curl --header="Authorization: Basic s3cret" https://example.com`, `curl --header="Authorization: Basic ***" https://example.com`, true},
		{"token", `curl --flag='Authorization: Token s3cret' https://example.com`, `curl --flag='Authorization: Token ***' https://example.com`, true},
		{"bearer environment", `curl --header="Authorization: Bearer $API_TOKEN" https://example.com`, `curl --header="Authorization: Bearer $API_TOKEN" https://example.com`, false},
		{"api key environment", `curl --header='X-API-Key: ${API_KEY}' https://example.com`, `curl --header='X-API-Key: ${API_KEY}' https://example.com`, false},
		{"non-secret", `curl --header="Accept: application/json" https://example.com`, `curl --header="Accept: application/json" https://example.com`, false},
		{"unquoted long authorization", `curl --header=Authorization:secret`, `curl --header=Authorization:***`, true},
		{"unquoted long escaped bearer", `curl --header=Authorization:\ Bearer\ s3cr3t https://example.com`, `curl --header=Authorization:\ Bearer\ *** https://example.com`, true},
		{"unquoted short escaped basic", `curl -H=Authorization:\ Basic\ dXNlcjpwYXNz https://example.com`, `curl -H=Authorization:\ Basic\ *** https://example.com`, true},
		{"unquoted escaped api key", `curl --header=X-Api-Key:\ secret`, `curl --header=X-Api-Key:***`, true},
		{"unquoted empty scheme", `curl --header=Authorization:\ Bearer\ `, `curl --header=Authorization:\ Bearer\ `, false},
		{"unquoted mixed environment", `curl --header=pRoXy-AuThOrIzAtIoN:\ bEaReR\ ${TOKEN}`, `curl --header=pRoXy-AuThOrIzAtIoN:\ bEaReR\ ${TOKEN}`, false},
		{"unquoted long api key", `curl --header=X-Api-Key:secret123`, `curl --header=X-Api-Key:***`, true},
		{"short bearer", `curl -H="Authorization: Bearer secret"`, `curl -H="Authorization: Bearer ***"`, true},
		{"unquoted short api key", `curl -H=X-Api-Key:secret123`, `curl -H=X-Api-Key:***`, true},
		{"short basic", `curl -H="Authorization: Basic s3cret" https://example.com`, `curl -H="Authorization: Basic ***" https://example.com`, true},
		{"short token", `curl -H='Authorization: Token s3cret' https://example.com`, `curl -H='Authorization: Token ***' https://example.com`, true},
		{"password colon", `tool --password=Authorization:secret`, `tool --password=***`, true},
		{"unquoted long environment", `curl --header=Authorization:$TOKEN`, `curl --header=Authorization:$TOKEN`, false},
		{"short trailing spacing", `curl -H="Authorization: Bearer secret  " next`, `curl -H="Authorization: Bearer ***  " next`, true},
		{"long trailing spacing", "curl --header=\"X-Api-Key: secret\t \" next", "curl --header=\"X-Api-Key: ***\t \" next", true},
		{"scheme environment with spacing", `curl -H="Authorization: Basic $TOKEN  "`, `curl -H="Authorization: Basic $TOKEN  "`, false},
		{"empty header credential", `curl --header=Authorization:`, `curl --header=Authorization:`, false},
		{"multiple credentials", `curl --header=Authorization:$TOKEN -H=X-Api-Key:secret`, `curl --header=Authorization:$TOKEN -H=X-Api-Key:***`, true},
		{"short environment", `curl -H="X-Api-Key: ${API_KEY}"`, `curl -H="X-Api-Key: ${API_KEY}"`, false},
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
