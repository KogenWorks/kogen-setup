package setup

import "testing"

func TestInitCredentialLiteralExecCurl(t *testing.T) {
	cases := []struct {
		name, command, output string
		found                 bool
	}{
		{"plain", "exec curl -u alice:myvalue123 https://example.com", "exec curl -u alice:*** https://example.com", true},
		{"boundary", "exec -- curl -u alice:myvalue123 https://example.com", "exec -- curl -u alice:*** https://example.com", true},
		{"alternate name", "exec -a mycurl curl -u alice:myvalue123 https://example.com", "exec -a mycurl curl -u alice:*** https://example.com", true},
		{"bundle", "exec -cl curl --proxy-user bob:pw456 https://example.com", "exec -cl curl --proxy-user bob:*** https://example.com", true},
		{"clear", "exec -c curl -U bob:pw456", "exec -c curl -U bob:***", true},
		{"login", "exec -l curl --user alice:myvalue123", "exec -l curl --user alice:***", true},
		{"bundle name", "exec -ca mycurl curl --user=alice:myvalue123", "exec -ca mycurl curl --user=alice:***", true},
		{"attached short", "exec curl -ualice:one:two", "exec curl -ualice:***", true},
		{"attached proxy", "exec curl -Ubob:pw", "exec curl -Ubob:***", true},
		{"equals proxy", "exec curl --proxy-user=bob:pw", "exec curl --proxy-user=bob:***", true},
		{"name is curl", "exec -a curl tool -u alice:myvalue123", "exec -a curl tool -u alice:myvalue123", false},
		{"environment", "exec curl -u alice:$PASS", "exec curl -u alice:$PASS", false},
		{"curl boundary", "exec curl -- -ualice:myvalue123", "exec curl -- -ualice:myvalue123", false},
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
