package setup

import "testing"

func TestInitCredentialLiteralUnquotedAttachedHeader(t *testing.T) {
	cases := []struct {
		name, command, output string
		found                 bool
	}{
		{"empty", `curl -HAuthorization: https://example.com`, `curl -HAuthorization: https://example.com`, false},
		{"empty scheme", `curl -HAuthorization:\ Bearer\  https://example.com`, `curl -HAuthorization:\ Bearer\  https://example.com`, false},
		{"trailing spacing", `curl -HAuthorization:\ Bearer\ secret\  https://example.com`, `curl -HAuthorization:\ Bearer\ ***\  https://example.com`, true},
		{"trailing environment", `curl -HAuthorization:\ $TOKEN\  https://example.com`, `curl -HAuthorization:\ $TOKEN\  https://example.com`, false},
		{"other literal", `curl -HAuthorization:$TOKEN --password=secret`, `curl -HAuthorization:$TOKEN --password=***`, true},
		{"other syntax", `curl ""TOKEN=secret`, `curl ""TOKEN=***`, true},
		{"plain", `curl -HAuthorization:secret123 https://example.com`, `curl -HAuthorization:*** https://example.com`, true},
		{"bearer", `curl -HAuthorization:\ Bearer\ secret123 https://example.com`, `curl -HAuthorization:\ Bearer\ *** https://example.com`, true},
		{"bundled bearer", `curl -sHAuthorization:\ Bearer\ topsecret123 https://example.com`, `curl -sHAuthorization:\ Bearer\ *** https://example.com`, true},
		{"basic", `curl -HAuthorization:\ Basic\ secret123 https://example.com`, `curl -HAuthorization:\ Basic\ *** https://example.com`, true},
		{"token", `curl -HAuthorization:\ Token\ secret123 https://example.com`, `curl -HAuthorization:\ Token\ *** https://example.com`, true},
		{"proxy", `curl -HProxy-Authorization:\ Basic\ secret123 https://example.com`, `curl -HProxy-Authorization:\ Basic\ *** https://example.com`, true},
		{"api key", `curl -HX-Api-Key:secret123 https://example.com`, `curl -HX-Api-Key:*** https://example.com`, true},
		{"non-secret", `curl -HAccept:application/json https://example.com`, `curl -HAccept:application/json https://example.com`, false},
		{"environment", `curl -HAuthorization:$TOKEN https://example.com`, `curl -HAuthorization:$TOKEN https://example.com`, false},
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

func TestInitCredentialLiteralBundledAttachedHeader(t *testing.T) {
	cases := []struct {
		name, command, output string
		found                 bool
	}{
		{"basic", `curl -sH'Authorization: Basic dXNlcjpwYXNz' https://example.com`, `curl -sH'Authorization: Basic ***' https://example.com`, true},
		{"token", `curl -fH'Authorization: Token tok123' https://example.com`, `curl -fH'Authorization: Token ***' https://example.com`, true},
		{"multiple switches", `curl -sfH"Authorization: Token tok123" https://example.com`, `curl -sfH"Authorization: Token ***" https://example.com`, true},
		{"value unquoted", `curl -sXHAuthorization:\ Bearer\ topsecret123 https://example.com`, `curl -sXHAuthorization:\ Bearer\ topsecret123 https://example.com`, false},
		{"value quoted", `curl -sXH'Authorization: Basic dXNlcjpwYXNz' https://example.com`, `curl -sXH'Authorization: Basic dXNlcjpwYXNz' https://example.com`, false},
		{"value assignment credential", `curl -sXH:--TOKEN=secret https://example.com`, `curl -sXH:--TOKEN=*** https://example.com`, true},
		{"bundled empty", `curl -sHAuthorization:\ Bearer\  https://example.com`, `curl -sHAuthorization:\ Bearer\  https://example.com`, false},
		{"bundled environment", `curl -sHAuthorization:$TOKEN https://example.com`, `curl -sHAuthorization:$TOKEN https://example.com`, false},
		{"value and other credential", `curl -sXH'Authorization: Basic dXNlcjpwYXNz' --password=secret`, `curl -sXH'Authorization: Basic dXNlcjpwYXNz' --password=***`, true},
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
