package setup

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestInitContactsRemoteHost(t *testing.T) {
	cases := []struct {
		command string
		remote  bool
	}{
		{"ssh -o ProxyJump=bastion.example.com localhost", true},
		{"ssh -o ProxyJump=user@bastion.example.com:2222 localhost", true},
		{"ssh -o ProxyJump=127.0.0.1,bastion.example.com localhost", true},
		{"ssh -oProxyJump=bastion.example.com localhost", true},
		{"ssh -o pRoXyJuMp=bastion.example.com localhost", true},
		{`ssh -o "ProxyJump bastion.example.com" localhost`, true},
		{`ssh -o"ProxyJump bastion.example.com" localhost`, true},
		{`ssh -o"ProxyJump=localhost" example.com`, true},
		{`ssh -o"ProxyJump=none" localhost`, false},
		{"ssh -o ProxyJump=none localhost", false},
		{"ssh -oProxyJump=NoNe localhost", false},
		{"ssh -o ProxyJump=127.0.0.1,user@[::1]:2222 localhost", false},
		{"ssh -o ProxyJump=localhost example.com", true},
		{"ssh -o ProxyJump=none example.com", true},
		{"ssh -S /tmp/ctl example.com", true},
		{"ssh -E /tmp/ssh.log example.com", true},
		{"ping -S 127.0.0.1 example.com", true},
		{"ssh -S /tmp/ctl localhost", false},
		{"ssh -E /tmp/ssh.log 127.0.0.1", false},
		{"ping -S 127.0.0.1 localhost", false},
		{"ssh -o ControlPath=/tmp/sock example.com", true},
		{"ssh -o BatchMode=yes localhost", false},
		{"ssh -p 2222 example.com", true},
		{"ssh -p port localhost", false},
		{"ssh -J localhost example.com", true},
		{"ssh -J jump.example.com localhost", true},
		{"ssh -J jump.example.com 127.0.0.1 true", true},
		{"ssh -J 127.0.0.1,jump.example.com 127.0.0.1 true", true},
		{"ssh -J user@jump.example.com:2222 127.0.0.1 true", true},
		{"ssh -Jjump.example.com 127.0.0.1 true", true},
		{"ssh -J 127.0.0.1 localhost true", false},
		{"ssh -J 127.0.0.1,user@localhost:2222 localhost true", false},
		{"ssh -J127.0.0.1 localhost true", false},
		{"ssh -J none localhost", false},
		{"ssh -J none example.com", true},
		{"ssh -J user@[::1]:2222 localhost", false},
		{"ssh -J user@[2001:db8::1]:2222 localhost", true},
		{"ssh -b 127.0.0.1 example.com", true},
		{"ssh -b 192.0.2.1 localhost", false},
		{"ssh -c aes128-ctr example.com", true},
		{"ssh -c aes128-ctr localhost", false},
		{"ssh -W localhost:80 example.com", true},
		{"ssh -W localhost:80 localhost", false},
		{"ssh -L 8080:localhost:80 example.com", true},
		{"ssh -L 8080:localhost:80 localhost", false},
		{"ssh -R 8080:localhost:80 example.com", true},
		{"ssh -R 8080:localhost:80 localhost", false},
		{"ssh -D 127.0.0.1:1080 example.com", true},
		{"ssh -D 127.0.0.1:1080 localhost", false},
		{"ssh -l user localhost", false},
		{"ssh -i /path/to/key user@example.com", true},
		{"ssh -F /tmp/ssh_config example.com", true},
		{"ssh -l localhost example.com", true},
		{"ping -I localhost example.com", true},
		{"ssh -i keyfile localhost", false},
		{"ssh -F /tmp/ssh_config localhost", false},
		{"ping -I eth0 127.0.0.1", false},
		{"nc -s 127.0.0.1 example.invalid 443", true},
		{"nc -s 192.0.2.1 localhost 80", false},
		{"telnet -l localhost example.invalid 23", true},
		{"telnet -l user localhost 23", false},
		{"ssh -v user@example.invalid", true},
		{"telnet localhost 23", false},
		{"GIT_TERMINAL_PROMPT=0 git fetch https://example.com/repo.git", true},
		{"FOO=bar wget https://example.com/file", true},
		{`A=1 B_2="a b" curl https://example.com/health`, true},
		{"env -C /tmp curl https://example.com", true},
		{"env --chdir /tmp curl https://example.com", true},
		{"env -C/tmp curl https://example.com", true},
		{"env --chdir=/tmp curl https://example.com", true},
		{"env -C /tmp curl http://127.0.0.1:8080/health", false},
		{"env --chdir /tmp curl http://127.0.0.1:8080/health", false},
		{"env -C/tmp curl http://127.0.0.1:8080/health", false},
		{"env --chdir=/tmp curl http://127.0.0.1:8080/health", false},
		{"env -C /tmp -- curl https://example.com", true},
		{"env -C /tmp -- -i curl https://example.com", false},
		{"env FOO=1 curl https://example.com/health", true},
		{"env -u FOO curl https://example.com/health", true},
		{"env --unset FOO curl https://example.com/health", true},
		{"env --unset=FOO curl https://example.com/health", true},
		{"env -i -0 -u FOO BAR=2 curl https://example.com/health", true},
		{"FOO=1 env BAR=2 command time wget https://example.com/file", true},
		{"echo $(FOO=1 curl https://example.com/health)", true},
		{"FOO=1 curl http://127.0.0.1:4000/health", false},
		{"env -u FOO curl http://localhost:4000/health", false},
		{"GIT_TERMINAL_PROMPT=0 git fetch ./local", false},
		{"GIT_TERMINAL_PROMPT=0 git fetch origin", false},
		{"1FOO=bar curl https://example.com/health", false},
		{"'FOO=1' curl https://example.com/health", false},
		{"FOO=1 BAR=2", false},
		{"curl -fsS https://api.example.invalid/health", true},
		{"curl -fsS \"https://api.example.invalid/health\"", true},
		{"wget https://example.invalid/x -O x", true},
		{"curl --url=https://api.example.invalid/health", true},
		{"wget --url=https://example.invalid/x", true},
		{"curl --url=http://localhost:8080/health", false},
		{"wget --url=http://localhost:8080/health", false},
		{"curl --url=file:///tmp/x", false},
		{"wget --url=file:///tmp/x", false},
		{"ping -c1 example.invalid", true},
		{"ping -c 1 example.invalid", true},
		{"nc example.invalid 443", true},
		{"telnet example.invalid 23", true},
		{"ssh user@example.invalid true", true},
		{"git -C sub fetch https://example.com/repo.git", true},
		{"git -c core.sshCommand=ssh ls-remote https://example.com/repo.git", true},
		{"git --git-dir .git clone https://example.com/repo.git copy", true},
		{"git --git-dir=.git pull https://example.com/repo.git", true},
		{"git --work-tree wt fetch git@example.com:o/r.git", true},
		{"git --work-tree=wt pull https://example.com/repo.git", true},
		{"git --no-pager --bare clone https://example.com/repo.git copy", true},
		{"git -C sub -c core.sshCommand=ssh --no-pager fetch git@example.com:o/r.git", true},
		{"git -C sub status", false},
		{"git -C sub fetch ./local", false},
		{"git -c core.sshCommand=ssh ls-remote ./repo", false},
		{"git -C fetch status https://example.com/repo.git", false},
		{"git --git-dir=.git pull origin", false},
		{"echo $(sudo git -C sub fetch https://example.com/repo.git)", true},
		{"git fetch https://example.invalid/r.git main", true},
		{"git fetch -u https://example.invalid/r.git", true},
		{"git pull --strategy recursive https://example.invalid/r.git", true},
		{"git clone --bundle-uri https://example.invalid/bundle ./repo", false},
		{"git fetch -vo https://example.invalid/option ./repo", false},
		{"git clone '[::1]:repo' copy", false},
		{"git clone '[2001:db8::1]:repo' copy", true},
		{"git pull https://example.invalid/r.git main", true},
		{"git clone --depth 1 -- 'ssh://git@example.invalid/r.git' copy", true},
		{"git fetch git@example.invalid:o/r.git", true},
		{"git clone example.invalid:repo copy", true},
		{"git fetch --upload-pack https://example.invalid/tool ./repo main", false},
		{"git fetch ./repo https://example.invalid/ref", false},
		{"git clone ./repo git@example.invalid:copy", false},
		{"git pull file:///tmp/repo main", false},
		{"git fetch http://localhost:8080/repo", false},
		{"git ls-remote https://example.invalid/r.git", true},
		{"git ls-remote git@example.invalid:o/r.git", true},
		{"go test ./... && wget https://example.invalid/x", true},
		{"go test ./... && sudo curl https://example.invalid/x", true},
		{"curl -fsS http://localhost:8080/health", false},
		{"curl -fsS http://127.0.0.1:3000", false},
		{"curl -fsS http://[::1]:3000/", false},
		{"curl http://0.0.0.0:1", false},
		{"curl file:///tmp/x", false},
		{"nc localhost 80", false},
		{"ping -c 1 127.0.0.1", false},
		{"ssh user@localhost true", false},
		{"git ls-remote ./repo", false},
		{"git ls-remote /tmp/repo", false},
		{"git ls-remote origin", false},
		{"curl example.invalid", false},
		{"echo \"curl https://example.invalid\"", false},
		{"echo curl https://example.invalid", false},
		{"nc $HOST 80", false},
		{"curl https://$HOST/x", false},
		{"git ls-remote git@localhost:o/r.git", false},
		{"'curl' https://example.invalid/x", false},
		{"$COMMAND https://example.invalid/x", false},
		{"'sudo' curl https://example.invalid/x", false},
		{"sudo", false},
		{"go test ./...", false},
		{"echo $(curl https://example.invalid/x)", true},
		{`echo "$$ (curl https://example.invalid/x)"`, false},
		{`echo "\q$(curl https://example.invalid/x)"`, true},
		{"echo ok # $(curl https://example.invalid/x)", false},
		{`echo $(echo hi # $(curl https://example.invalid/x)
 echo ok)`, false},
		{`echo $(echo $(echo ok); curl https://example.invalid/x)`, true},
		{`echo $(curl https://$(echo example.invalid)/x)`, false},
		{"echo `curl https://example.invalid/x`", true},
		{"echo `echo \\$(curl https://example.invalid/x)`", true},
		{`echo $((1 + $(curl https://example.invalid/x)))`, true},
		{"echo $(curl http://localhost:8080/x)", false},
		{`echo "$(printf '%s' "$(curl https://example.invalid/x)")"`, true},
		{`echo "$(curl 'https://example.invalid/x')"`, true},
		{`echo '$(curl https://example.invalid/x)'`, false},
		{`echo "\$(curl https://example.invalid/x)"`, false},
		{"echo \\`curl https://example.invalid/x\\`", false},
		{"", false},
		{"sudo -u", false},
		{"sudo -u -- curl https://example.com", true},
		{"env command -- -v curl https://example.com", false},
		{"env sudo -- -E curl https://example.com", false},
		{"env time -- -p curl https://example.com", false},
		{"sudo git fetch origin", false},
		{"sudo -u deploy curl https://example.com/health", true},
		{"sudo -g deploy -C 3 -h example.com -E -H -n curl https://example.com/health", true},
		{"sudo -u curl echo https://example.com/health", false},
		{"sudo -h example.com curl http://127.0.0.1:8080/health", false},
		{"sudo -u deploy curl http://127.0.0.1:8080/health", false},
		{"sudo -E git fetch origin", true},
		{"sudo -E git fetch ./local", false},
		{"sudo -E git fetch upstream", false},
		{"git fetch origin", false},
		{"command -p curl https://example.com/health", true},
		{"command -p git fetch ./local", false},
		{"command -v curl https://example.com/health", false},
		{"time -p curl https://example.com/health", true},
		{"time -p curl http://127.0.0.1:8080/health", false},
		{"time -- command -- sudo -- curl https://example.com/health", true},
		{"time -p command -p sudo -u deploy -- curl https://example.com/health", true},
	}
	for _, prefix := range []string{"", "sudo ", "env ", "command ", "time ", "env command time ", "sudo sudo "} {
		for _, tc := range cases {
			command := prefix + tc.command
			t.Run(command, func(t *testing.T) {
				if got := initContactsRemoteHost(command); got != tc.remote {
					t.Fatalf("initContactsRemoteHost(%q) = %v, want %v", command, got, tc.remote)
				}
			})
		}
	}
}

func TestInitValidatePullRemoteNames(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"origin", "repo.git"} {
		if err := os.Mkdir(filepath.Join(root, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", root}, {"-C", root, "remote", "add", "origin", "./repo.git"}, {"-C", root, "remote", "add", "team/origin", "./repo.git"}} {
		if output, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, output)
		}
	}
	for _, tc := range []struct {
		command  string
		problems []string
	}{
		{"GIT_TERMINAL_PROMPT=0 git pull origin", []string{"check probe (GIT_TERMINAL_PROMPT=0 git pull origin) contacts a remote host; checks must not depend on the network"}},
		{"GIT_TERMINAL_PROMPT=0 git pull ./origin", nil},
		{"git fetch https://example.invalid/repo.git", []string{"check probe (git fetch https://example.invalid/repo.git) contacts a remote host; checks must not depend on the network"}},
		{"git clone https://example.invalid/repo.git copy", []string{"check probe (git clone https://example.invalid/repo.git copy) contacts a remote host; checks must not depend on the network"}},
		{"git push https://example.invalid/repo.git", []string{"check probe (git push https://example.invalid/repo.git) publishes or deploys"}},
		{"git pull team/origin main", []string{"check probe (git pull team/origin main) contacts a remote host; checks must not depend on the network"}},
		{"git pull origin main", []string{"check probe (git pull origin main) contacts a remote host; checks must not depend on the network"}},
		{"git --git-dir=.git pull origin", []string{"check probe (git --git-dir=.git pull origin) contacts a remote host; checks must not depend on the network"}},
		{"git -C sub pull ./origin", nil},
		{"git pull repo.git main", nil},
		{"git pull ./origin main", nil},
	} {
		t.Run(tc.command, func(t *testing.T) {
			_, got := Validate(map[string]any{"checks": []any{map[string]any{"name": "probe", "run": tc.command}}}, InitContext{Root: root})
			if !reflect.DeepEqual(got, tc.problems) {
				t.Fatalf("problems = %v, want %v", got, tc.problems)
			}
		})
	}
}

func TestInitContactsRemoteHostGroups(t *testing.T) {
	cases := []struct {
		command string
		remote  bool
	}{
		{"(curl https://example.com)", true},
		{"(git clone https://github.com/org/repo.git)", true},
		{"{ curl https://example.com; }", true},
		{"(ssh user@example.com id)", true},
		{"(curl http://127.0.0.1:4000)", false},
		{"{ curl http://localhost:4000; }", false},
		{`echo "(curl https://example.com)"`, false},
		{`echo \(curl https://example.com\)`, false},
		{"echo x{ curl https://example.com; }", false},
		{"echo { curl https://example.com", false},
		{"echo $(echo hi)curl https://example.com", false},
		{"echo `echo hi`curl https://example.com", false},
		{"(curl https://example.com/$(echo hi))", true},
		{"(curl http://localhost/$(echo hi))", false},
		{"echo ok # (curl https://example.com)", false},
	}
	for _, tc := range cases {
		t.Run(tc.command, func(t *testing.T) {
			if got := initContactsRemoteHost(tc.command); got != tc.remote {
				t.Fatalf("initContactsRemoteHost(%q) = %v, want %v", tc.command, got, tc.remote)
			}
		})
	}
}

func TestInitContactsRemoteHostDoesNotExecute(t *testing.T) {
	path := filepath.Join(t.TempDir(), "marker")
	if !initContactsRemoteHost("(curl https://example.com; touch " + path + ")") {
		t.Fatal("remote command was not recognized")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("marker stat error = %v; expected file not to exist", err)
	}
}

func TestInitContactsRemoteHostPathQualified(t *testing.T) {
	cases := []struct {
		command string
		remote  bool
	}{
		{"/usr/bin/curl https://example.com", true},
		{"/usr/bin/wget https://example.com", true},
		{"/usr/bin/git clone https://example.com/repo.git", true},
		{"/bin/ping example.com", true},
		{"/usr/bin/nc example.com 443", true},
		{"/usr/bin/telnet example.com 23", true},
		{"/usr/bin/ssh example.com", true},
		{"./curl https://example.com", true},
		{"./wget https://example.com", true},
		{"./git clone https://example.com/repo.git", true},
		{"./ping example.com", true},
		{"./nc example.com 443", true},
		{"./telnet example.com 23", true},
		{"./ssh example.com", true},
		{"/usr/bin/env curl https://example.com", true},
		{"/usr/bin/sudo ssh example.com", true},
		{"/usr/bin/command /usr/bin/time /usr/bin/curl https://example.com", true},
		{"/usr/bin/env -u FOO ./curl https://example.com", true},
		{"/usr/bin/sudo -u deploy ./ssh -p 2222 example.com", true},
		{"/usr/bin/curl http://localhost:8080/health", false},
		{"/usr/bin/env /usr/bin/wget http://127.0.0.1:8080/health", false},
		{"/usr/bin/sudo /usr/bin/ssh ::1", false},
		{"/usr/bin/command /usr/bin/time /bin/ping 0.0.0.0", false},
		{"/usr/bin/git clone ./repo", false},
		{"/usr/bin/curl file:///tmp/x", false},
		{"'/usr/bin/curl' https://example.com", false},
		{"'/usr/bin'/env curl https://example.com", false},
		{"FOO=/usr/bin/curl echo https://example.com", false},
		{"/usr/[bin]/curl https://example.com", false},
		{"~/curl https://example.com", false},
		{"/usr/[bin]/env curl https://example.com", false},
		{"./dir~name/curl https://example.com", true},
		{"./dir[/curl https://example.com", true},
	}
	for _, tc := range cases {
		t.Run(tc.command, func(t *testing.T) {
			if got := initContactsRemoteHost(tc.command); got != tc.remote {
				t.Fatalf("initContactsRemoteHost(%q) = %v, want %v", tc.command, got, tc.remote)
			}
		})
	}
}
