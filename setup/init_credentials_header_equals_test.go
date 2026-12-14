package setup

import "testing"

func TestInitCredentialLiteralHeaderEquals(t *testing.T) {
	cases := []struct {
		name, command, output string
		found                 bool
	}{
		{"bearer", `curl --header="Authorization: Bearer s3cret" https://example.com`, `curl --header="Authorization: Bearer ***" https://example.com`, true},
		{"api key", `curl --header='X-API-Key: s3cret' https://example.com`, `curl --header='X-API-Key: ***' https://example.com`, true},
		{"basic", `curl --header="Authorization: Basic s3cret" https://example.com`, `curl --header="Authorization: Basic ***" https://example.com`, true},
		{"token", `curl --flag='Authorization: Token s3cret' https://example.com`, `curl --flag='Authorization: Token ***' https://example.com`, true},
		{"bearer environment", `curl --header="Authorization: Bearer $API_TOKEN" https://example.com`, `curl --header="Authorization: Bearer $API_TOKEN" https://example.com`, false},
		{"api key environment", `curl --header='X-API-Key: ${API_KEY}' https://example.com`, `curl --header='X-API-Key: ${API_KEY}' https://example.com`, false},
		{"non-secret", `curl --header="Accept: application/json" https://example.com`, `curl --header="Accept: application/json" https://example.com`, false},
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
