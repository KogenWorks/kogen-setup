package setup

import "testing"

func TestInitCredentialLiteralCurlUser(t *testing.T) {
	cases := []struct {
		name, command, output string
		found                 bool
	}{
		{"basic separate", "curl -u alice:s3cr3t", "curl -u alice:***", true},
		{"basic attached", "curl -ualice:s3cr3t", "curl -ualice:***", true},
		{"basic equals", "curl --user=alice:s3cr3t", "curl --user=alice:***", true},
		{"proxy separate short", "curl -U alice:s3cr3t", "curl -U alice:***", true},
		{"proxy separate long", "curl --proxy-user alice:s3cr3t", "curl --proxy-user alice:***", true},
		{"basic separate long", "curl --user alice:pass", "curl --user alice:***", true},
		{"proxy attached", "curl -Ualice:pass", "curl -Ualice:***", true},
		{"proxy equals", "curl --proxy-user=alice:pass", "curl --proxy-user=alice:***", true},
		{"path basic separate", "/usr/bin/curl -u alice:s3cr3t https://example.com", "/usr/bin/curl -u alice:*** https://example.com", true},
		{"path proxy separate long", "/usr/bin/curl --proxy-user bob:p4ss https://example.com", "/usr/bin/curl --proxy-user bob:*** https://example.com", true},
		{"path proxy separate short", "/opt/bin/curl -U alice:s3cr3t", "/opt/bin/curl -U alice:***", true},
		{"path basic separate long", "/opt/bin/curl --user alice:pass", "/opt/bin/curl --user alice:***", true},
		{"path basic attached", "/opt/bin/curl -ualice:s3cr3t", "/opt/bin/curl -ualice:***", true},
		{"path proxy attached", "/opt/bin/curl -Ualice:pass", "/opt/bin/curl -Ualice:***", true},
		{"path basic equals", "/opt/bin/curl --user=alice:s3cr3t", "/opt/bin/curl --user=alice:***", true},
		{"path proxy equals", "/opt/bin/curl --proxy-user=alice:pass", "/opt/bin/curl --proxy-user=alice:***", true},
		{"bare lookalike", "mycurl -u alice:s3cr3t", "mycurl -u alice:s3cr3t", false},
		{"path lookalike", "/usr/bin/mycurl -u alice:s3cr3t", "/usr/bin/mycurl -u alice:s3cr3t", false},
		{"case sensitive", "/usr/bin/Curl -u alice:s3cr3t", "/usr/bin/Curl -u alice:s3cr3t", false},
		{"quoted", `curl --user='token:password:part' localhost`, `curl --user='token:***' localhost`, true},
		{"environment", `curl -u alice:$PASS`, `curl -u alice:$PASS`, false},
		{"braced", `curl -Ualice:${PASS}`, `curl -Ualice:${PASS}`, false},
		{"quoted braced", `curl --user="alice:${PASS}"`, `curl --user="alice:${PASS}"`, false},
		{"proxy environment", `curl --proxy-user=alice:$PASS`, `curl --proxy-user=alice:$PASS`, false},
		{"passwordless", `curl --user alice`, `curl --user alice`, false},
		{"passwordless proxy", `curl --proxy-user=alice`, `curl --proxy-user=alice`, false},
		{"empty", `curl -ualice:`, `curl -ualice:`, false},
		{"other program", `tool -u alice:pass`, `tool -u alice:pass`, false},
		{"multiple commands", `tool -u alice:pass; curl -u bob:secret | tool -U bob:pass`, `tool -u alice:pass; curl -u bob:*** | tool -U bob:pass`, true},
		{"assignment prefix", `MODE=test curl -u alice:secret`, `MODE=test curl -u alice:***`, true},
		{"quoted flag", `curl "-ualice:secret"`, `curl "-ualice:***"`, true},
		{"quoted long flag", `curl "--user=alice:secret"`, `curl "--user=alice:***"`, true},
		{"end of options", `curl -- -ualice:pass`, `curl -- -ualice:pass`, false},
		{"other credential following user", `curl -u --password=secret`, `curl -u --password=***`, true},
		{"environment and literal", `curl -u alice:$PASS --password=secret`, `curl -u alice:$PASS --password=***`, true},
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
